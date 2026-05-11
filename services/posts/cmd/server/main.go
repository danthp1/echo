// Package main is the two-listener entrypoint for the posts service.
// It starts a gRPC server on :50052 and an HTTP/JSON grpc-gateway on :8080.
// On startup, SQL migrations are applied automatically via golang-migrate.
//
// Six gRPC services are registered:
//   - CommunitiesService: community CRUD + membership (COMM-01 to COMM-05)
//   - PostsService: post CRUD with membership gate + feed listing (POST-01 to POST-07)
//   - VotesService: atomic vote upsert with hot_score recalculation (VOTE-01 to VOTE-06)
//   - CommentsService: threaded comment CRUD with depth enforcement (COMM-C-01 to COMM-C-04)
//   - CommentVotesService: comment vote casting with Wilson+controversial score (VOTE-02)
//   - ProfilesService: user profile with karma aggregation and auth enrichment (PROF-01 to PROF-03)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"
	communitiesv1 "github.com/dthoesen/reddit-clone/gen/go/communities/v1"
	postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
	"github.com/dthoesen/reddit-clone/services/posts/internal/config"
	"github.com/dthoesen/reddit-clone/services/posts/internal/events"
	"github.com/dthoesen/reddit-clone/services/posts/internal/migrate"
	"github.com/dthoesen/reddit-clone/services/posts/internal/ogp"
	"github.com/dthoesen/reddit-clone/services/posts/internal/repository"
	"github.com/dthoesen/reddit-clone/services/posts/internal/service"
)

func main() {
	// ── Config ──────────────────────────────────────────────────────────────────
	cfg := config.Load()

	// ── Logger ──────────────────────────────────────────────────────────────────
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	// ── Migrations ──────────────────────────────────────────────────────────────
	logger.Info("running database migrations", zap.String("db_url", redactURL(cfg.DBUrl)))
	if err := migrate.RunMigrations(cfg.DBUrl); err != nil {
		logger.Fatal("migration failed", zap.Error(err))
	}
	logger.Info("migrations applied successfully")

	// ── PostgreSQL connection pool ───────────────────────────────────────────────
	// pgxpool.New expects postgres:// (not pgx5://). Convert at runtime.
	poolDSN := strings.Replace(cfg.DBUrl, "pgx5://", "postgres://", 1)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, poolDSN)
	if err != nil {
		logger.Fatal("failed to create pgxpool", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
	}
	logger.Info("database connection established")

	// ── Redis client ─────────────────────────────────────────────────────────────
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close() //nolint:errcheck

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Fatal("failed to connect to Redis", zap.String("addr", cfg.RedisAddr), zap.Error(err))
	}
	logger.Info("Redis connection established", zap.String("addr", cfg.RedisAddr))

	// ── Kafka producer ────────────────────────────────────────────────────────────
	producer := events.NewEventProducer(strings.Split(cfg.KafkaBrokers, ","), logger)
	defer producer.Close() //nolint:errcheck

	// ── MinIO client ─────────────────────────────────────────────────────────────
	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: false, // HTTP in Docker Compose dev environment
	})
	if err != nil {
		logger.Fatal("failed to create MinIO client", zap.String("endpoint", cfg.MinioEndpoint), zap.Error(err))
	}
	logger.Info("MinIO client created", zap.String("endpoint", cfg.MinioEndpoint))

	// Ensure bucket exists with public-read policy for image serving
	bucketExists, err := minioClient.BucketExists(ctx, cfg.MinioBucket)
	if err != nil {
		logger.Fatal("MinIO bucket check failed", zap.Error(err))
	}
	if !bucketExists {
		if err := minioClient.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{}); err != nil {
			logger.Fatal("MinIO bucket creation failed", zap.String("bucket", cfg.MinioBucket), zap.Error(err))
		}
		// Public-read policy so image URLs are directly accessible
		policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + cfg.MinioBucket + `/*"]}]}`
		if err := minioClient.SetBucketPolicy(ctx, cfg.MinioBucket, policy); err != nil {
			logger.Fatal("MinIO bucket policy set failed", zap.Error(err))
		}
		logger.Info("MinIO bucket created with public-read policy", zap.String("bucket", cfg.MinioBucket))
	}

	// ── Repositories ─────────────────────────────────────────────────────────────
	communityRepo := repository.NewPostgresCommunityRepository(pool)
	postRepo := repository.NewPostgresPostRepository(pool)
	voteRepo := repository.NewPostgresVoteRepository(pool)
	commentRepo := repository.NewPostgresCommentRepository(pool)
	commentVoteRepo := repository.NewPostgresCommentVoteRepository(pool)

	// ── Services ──────────────────────────────────────────────────────────────────
	communitySvc := service.NewCommunitiesServer(communityRepo, producer, logger)
	postsSvc := service.NewPostsServer(postRepo, communityRepo, producer, logger)
	votesSvc := service.NewVotesServer(voteRepo, postRepo, producer, logger)
	commentsSvc := service.NewCommentsServer(commentRepo, communityRepo, postRepo, producer, logger)
	commentVotesSvc := service.NewCommentVotesServer(commentVoteRepo, commentRepo, producer, logger)

	// ── Auth service gRPC client (for ProfilesService user metadata lookup) ──────
	authConn, err := grpc.NewClient(cfg.AuthGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("failed to dial auth service", zap.String("addr", cfg.AuthGRPCAddr), zap.Error(err))
	}
	defer authConn.Close() //nolint:errcheck
	authClient := authv1.NewAuthServiceClient(authConn)

	profilesSvc := service.NewProfilesServer(postRepo, commentRepo, authClient, logger)

	// ── OGP Consumer ──────────────────────────────────────────────────────────────
	ogpConsumer := ogp.NewConsumer(
		strings.Split(cfg.KafkaBrokers, ","),
		postRepo,
		logger.Named("ogp"),
	)
	go ogpConsumer.Run(ctx)

	// ── gRPC server ──────────────────────────────────────────────────────────────
	// WR-05: bind gRPC to loopback so the raw gRPC port is not reachable externally,
	// preventing callers from bypassing Traefik JWT middleware.
	grpcAddr := "127.0.0.1:" + cfg.GRPCPort
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("failed to listen on gRPC port", zap.String("addr", grpcAddr), zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	communitiesv1.RegisterCommunitiesServiceServer(grpcServer, communitySvc)
	postsv1.RegisterPostsServiceServer(grpcServer, postsSvc)
	postsv1.RegisterVotesServiceServer(grpcServer, votesSvc)
	commentsv1.RegisterCommentsServiceServer(grpcServer, commentsSvc)
	commentsv1.RegisterCommentVotesServiceServer(grpcServer, commentVotesSvc)
	commentsv1.RegisterProfilesServiceServer(grpcServer, profilesSvc)
	reflection.Register(grpcServer) // enable grpcurl introspection

	go func() {
		logger.Info("gRPC server starting", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Pitfall mitigation: give the gRPC server a moment to bind before
	// the gateway dials it (avoids "connection refused" on first request).
	time.Sleep(100 * time.Millisecond)

	// ── grpc-gateway HTTP/JSON proxy ─────────────────────────────────────────────
	gwAddr := "127.0.0.1:" + cfg.GRPCPort
	conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("failed to dial gRPC for gateway", zap.String("addr", gwAddr), zap.Error(err))
	}
	defer conn.Close() //nolint:errcheck

	// WithIncomingHeaderMatcher forwards X-User-ID from HTTP headers to gRPC metadata.
	// The service layer reads this via extractUserID(ctx) — T-03-01 accepted risk,
	// locked down in Phase 8 with Traefik JWT middleware.
	gwmux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			if strings.ToLower(key) == "x-user-id" {
				return key, true
			}
			return runtime.DefaultHeaderMatcher(key)
		}),
	)

	if err := communitiesv1.RegisterCommunitiesServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register communities gateway handler", zap.Error(err))
	}
	if err := postsv1.RegisterPostsServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register posts gateway handler", zap.Error(err))
	}
	if err := postsv1.RegisterVotesServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register votes gateway handler", zap.Error(err))
	}
	if err := commentsv1.RegisterCommentsServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register comments gateway handler", zap.Error(err))
	}
	if err := commentsv1.RegisterCommentVotesServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register comment votes gateway handler", zap.Error(err))
	}
	if err := commentsv1.RegisterProfilesServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register profiles gateway handler", zap.Error(err))
	}

	// ── /healthz endpoint ─────────────────────────────────────────────────────────
	if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	}); err != nil {
		logger.Fatal("failed to register /healthz handler", zap.Error(err))
	}

	// ── GET /api/communities — list all communities (no proto equivalent) ─────────
	if err := gwmux.HandlePath("GET", "/api/communities", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		type communityItem struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			Slug        string `json:"slug"`
			Description string `json:"description"`
			MemberCount int    `json:"memberCount"`
		}
		rows, err := pool.Query(r.Context(),
			`SELECT id, name, slug, description, member_count FROM communities ORDER BY member_count DESC, name ASC`)
		if err != nil {
			http.Error(w, "query failed", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		communities := make([]communityItem, 0)
		for rows.Next() {
			var c communityItem
			if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.MemberCount); err != nil {
				continue
			}
			communities = append(communities, c)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(communities) //nolint:errcheck
	}); err != nil {
		logger.Fatal("failed to register GET /api/communities handler", zap.Error(err))
	}

	// ── HTTP mux: wraps grpc-gateway + raw upload handler ────────────────────────
	httpAddr := ":" + cfg.HTTPPort
	httpMux := http.NewServeMux()
	httpMux.Handle("/api/posts/upload", service.ImageUploadHandler(
		minioClient, postRepo, communityRepo, cfg.MinioBucket, cfg.MinioEndpoint, logger,
	))
	httpMux.Handle("/", gwmux) // All other routes pass through to grpc-gateway

	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: httpMux,
	}

	logger.Info("posts service ready",
		zap.String("grpc_addr", grpcAddr),
		zap.String("http_addr", httpAddr),
	)

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}

// redactURL removes the password from a DSN for safe logging.
func redactURL(dsn string) string {
	if idx := strings.Index(dsn, "@"); idx != -1 {
		scheme := strings.SplitN(dsn, "://", 2)
		if len(scheme) == 2 {
			return scheme[0] + "://*****@" + dsn[idx+1:]
		}
	}
	return "[redacted]"
}
