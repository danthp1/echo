// Package main is the three-component entrypoint for the messaging service.
// It starts a gRPC server on :50054, an HTTP/JSON grpc-gateway on :8080, and
// a Kafka consumer goroutine for routing comment.created events to notifications.
// On startup, SQL migrations are applied automatically via golang-migrate.
//
// Two gRPC services are registered:
//   - MessagingService: DM CRUD — SendMessage, ListInbox, GetConversation, etc. (MSG-01 to MSG-05)
//   - NotificationsService: notification list + mark-read + unread count (NOTF-01 to NOTF-05)
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/config"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/consumer"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/migrate"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
	"github.com/dthoesen/reddit-clone/services/messaging/internal/service"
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

	// ── Repositories ─────────────────────────────────────────────────────────────
	msgRepo := repository.NewPostgresMessagesRepository(pool)
	notifRepo := repository.NewPostgresNotificationsRepository(pool)

	// ── Services ──────────────────────────────────────────────────────────────────
	msgSvc := service.NewMessagingServer(msgRepo, notifRepo, rdb, logger)
	notifSvc := service.NewNotificationsServer(notifRepo, rdb, logger)

	// ── Kafka consumer goroutine (NOTF-05: launched non-blocking) ─────────────────
	// The go keyword is critical — Run() blocks until ctx is cancelled.
	// Using inline form per plan requirement.
	cancelCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go consumer.NewConsumer(strings.Split(cfg.KafkaBrokers, ","), notifRepo, rdb, logger).Run(cancelCtx)

	// ── gRPC server ──────────────────────────────────────────────────────────────
	grpcAddr := ":" + cfg.GRPCPort
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("failed to listen on gRPC port", zap.String("addr", grpcAddr), zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	messagingv1.RegisterMessagingServiceServer(grpcServer, msgSvc)
	messagingv1.RegisterNotificationsServiceServer(grpcServer, notifSvc)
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
	gwAddr := "0.0.0.0:" + cfg.GRPCPort
	conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("failed to dial gRPC for gateway", zap.String("addr", gwAddr), zap.Error(err))
	}
	defer conn.Close() //nolint:errcheck

	// WithIncomingHeaderMatcher forwards X-User-ID from HTTP headers to gRPC metadata.
	// The service layer reads this via extractUserID(ctx) — T-06-01 accepted risk,
	// locked down in Phase 8 with Traefik JWT middleware.
	gwmux := runtime.NewServeMux(
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			if strings.ToLower(key) == "x-user-id" {
				return key, true
			}
			return runtime.DefaultHeaderMatcher(key)
		}),
	)

	if err := messagingv1.RegisterMessagingServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register messaging gateway handler", zap.Error(err))
	}
	if err := messagingv1.RegisterNotificationsServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register notifications gateway handler", zap.Error(err))
	}

	// ── /healthz endpoint ─────────────────────────────────────────────────────────
	if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	}); err != nil {
		logger.Fatal("failed to register /healthz handler", zap.Error(err))
	}

	// ── HTTP server ───────────────────────────────────────────────────────────────
	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: gwmux,
	}

	logger.Info("messaging service ready",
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
