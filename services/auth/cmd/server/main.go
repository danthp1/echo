// Package main is the two-listener entrypoint for the auth service.
// It starts a gRPC server on :50051 and an HTTP/JSON grpc-gateway on :8080.
// On startup, SQL migrations are applied automatically via golang-migrate.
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

	authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
	"github.com/dthoesen/reddit-clone/services/auth/internal/config"
	"github.com/dthoesen/reddit-clone/services/auth/internal/migrate"
	"github.com/dthoesen/reddit-clone/services/auth/internal/repository"
	"github.com/dthoesen/reddit-clone/services/auth/internal/service"
	"github.com/dthoesen/reddit-clone/services/auth/internal/token"
)

func main() {
	// ── Config ──────────────────────────────────────────────────────────────────
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET env var is required")
	}

	// ── Logger ──────────────────────────────────────────────────────────────────
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	// ── Migrations ──────────────────────────────────────────────────────────────
	// DBUrl is pgx5:// for golang-migrate. RunMigrations expects pgx5:// DSN.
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

	// ── Auth service ─────────────────────────────────────────────────────────────
	tokenStore := service.NewRedisTokenStore(rdb)
	repo := repository.NewPostgresUserRepository(pool)
	authServer := service.NewAuthServer(repo, tokenStore, logger, []byte(cfg.JWTSecret))

	// ── gRPC server ──────────────────────────────────────────────────────────────
	grpcAddr := ":" + cfg.GRPCPort
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("failed to listen on gRPC port", zap.String("addr", grpcAddr), zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	authv1.RegisterAuthServiceServer(grpcServer, authServer)
	reflection.Register(grpcServer) // enable grpcurl introspection

	go func() {
		logger.Info("gRPC server starting", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	// Pitfall 4 mitigation: give the gRPC server a moment to bind before
	// the gateway dials it (avoids "connection refused" on first request).
	time.Sleep(100 * time.Millisecond)

	// ── grpc-gateway HTTP/JSON proxy ─────────────────────────────────────────────
	gwAddr := "0.0.0.0:" + cfg.GRPCPort
	conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("failed to dial gRPC for gateway", zap.String("addr", gwAddr), zap.Error(err))
	}
	defer conn.Close() //nolint:errcheck

	gwmux := runtime.NewServeMux()
	if err := authv1.RegisterAuthServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register gateway handler", zap.Error(err))
	}

	// ── /healthz endpoint ─────────────────────────────────────────────────────────
	if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	}); err != nil {
		logger.Fatal("failed to register /healthz handler", zap.Error(err))
	}

	// ── /api/auth/validate — Traefik ForwardAuth endpoint ────────────────────────
	// Returns 200 + X-User-ID header when the Bearer token is valid, 401 otherwise.
	jwtSecret := []byte(cfg.JWTSecret)
	if err := gwmux.HandlePath("GET", "/api/auth/validate", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := token.ParseAccessToken(jwtSecret, tokenStr)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		w.Header().Set("X-User-ID", claims.UserID)
		w.WriteHeader(http.StatusOK)
	}); err != nil {
		logger.Fatal("failed to register /api/auth/validate handler", zap.Error(err))
	}

	// ── HTTP server ───────────────────────────────────────────────────────────────
	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{
		Addr:    httpAddr,
		Handler: gwmux,
	}

	logger.Info("auth service ready",
		zap.String("grpc_addr", grpcAddr),
		zap.String("http_addr", httpAddr),
	)

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}

// redactURL removes the password from a DSN for safe logging.
func redactURL(dsn string) string {
	// Simple redaction: just show scheme + host, hide credentials.
	if idx := strings.Index(dsn, "@"); idx != -1 {
		scheme := strings.SplitN(dsn, "://", 2)
		if len(scheme) == 2 {
			return scheme[0] + "://*****@" + dsn[idx+1:]
		}
	}
	return "[redacted]"
}
