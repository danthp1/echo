// Package config provides configuration loading from environment variables.
package config

import "os"

// Config holds all configuration values for the posts service,
// loaded from environment variables at startup.
type Config struct {
	DBUrl          string
	RedisAddr      string
	KafkaBrokers   string
	GRPCPort       string
	HTTPPort       string
	AuthGRPCAddr   string
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioBucket    string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		DBUrl:          getEnv("DB_URL", "pgx5://postgres:postgres@localhost:5433/posts_db?sslmode=disable"),
		RedisAddr:      getEnv("REDIS_ADDR", "localhost:6379"),
		KafkaBrokers:   getEnv("KAFKA_BROKERS", "localhost:9092"),
		GRPCPort:       getEnv("GRPC_PORT", "50052"),
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
		AuthGRPCAddr:   getEnv("AUTH_GRPC_ADDR", "auth-service:50051"),
		MinioEndpoint:  getEnv("MINIO_ENDPOINT", "minio:9000"),
		MinioAccessKey: getEnv("MINIO_ACCESS_KEY", "minioadmin"),
		MinioSecretKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
		MinioBucket:    getEnv("MINIO_BUCKET", "posts-images"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
