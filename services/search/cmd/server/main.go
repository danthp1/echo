package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v9"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

	searchv1 "github.com/dthoesen/reddit-clone/gen/go/search/v1"
	"github.com/dthoesen/reddit-clone/services/search/internal/config"
	"github.com/dthoesen/reddit-clone/services/search/internal/consumer"
	"github.com/dthoesen/reddit-clone/services/search/internal/indexer"
	"github.com/dthoesen/reddit-clone/services/search/internal/service"
)

func main() {
	cfg := config.Load()

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	// --- Elasticsearch client ---
	esClient, err := elasticsearch.NewTypedClient(elasticsearch.Config{
		Addresses: []string{cfg.ESAddr},
	})
	if err != nil {
		logger.Fatal("failed to create ES client", zap.Error(err))
	}

	// --- Ensure ES indices exist BEFORE consumer starts (Pitfall 1: dynamic:false) ---
	ctx := context.Background()
	if err := indexer.EnsureIndices(ctx, esClient, logger); err != nil {
		logger.Fatal("ES index setup failed", zap.Error(err))
	}

	// --- Create indexer ---
	idx := indexer.New(esClient, logger)

	// --- Start Kafka consumer in background goroutine ---
	cancelCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		consumer.NewConsumer(strings.Split(cfg.KafkaBrokers, ","), idx, logger).Run(cancelCtx)
	}()

	// --- gRPC server ---
	grpcAddr := ":" + cfg.GRPCPort
	grpcLis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		logger.Fatal("failed to listen on gRPC port", zap.String("addr", grpcAddr), zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	searchv1.RegisterSearchServiceServer(grpcServer, service.NewSearchServer(esClient, logger))
	reflection.Register(grpcServer)

	go func() {
		logger.Info("gRPC server starting", zap.String("addr", grpcAddr))
		if err := grpcServer.Serve(grpcLis); err != nil {
			logger.Fatal("gRPC server failed", zap.Error(err))
		}
	}()

	time.Sleep(100 * time.Millisecond) // give gRPC a moment to bind before gateway dials

	// --- grpc-gateway HTTP mux ---
	gwAddr := "0.0.0.0:" + cfg.GRPCPort
	conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("failed to dial gRPC for gateway", zap.String("addr", gwAddr), zap.Error(err))
	}
	defer conn.Close() //nolint:errcheck

	gwmux := runtime.NewServeMux()

	if err := searchv1.RegisterSearchServiceHandler(ctx, gwmux, conn); err != nil {
		logger.Fatal("failed to register search gateway handler", zap.Error(err))
	}

	// Health check endpoint
	if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	}); err != nil {
		logger.Fatal("failed to register /healthz handler", zap.Error(err))
	}

	httpAddr := ":" + cfg.HTTPPort
	httpServer := &http.Server{Addr: httpAddr, Handler: gwmux}

	logger.Info("search service ready",
		zap.String("grpc_addr", grpcAddr),
		zap.String("http_addr", httpAddr),
	)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("HTTP server failed", zap.Error(err))
	}
}
