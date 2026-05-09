package config

import "os"

// Config holds all configuration values for the auth service,
// loaded from environment variables at startup.
type Config struct {
	DBUrl     string
	RedisAddr string
	JWTSecret string
	GRPCPort  string
	HTTPPort  string
}

// Load reads configuration from environment variables.
// Defaults: GRPC_PORT="50051", HTTP_PORT="8080".
// All other variables must be set in the environment.
func Load() *Config {
	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "50051"
	}

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}

	return &Config{
		DBUrl:     os.Getenv("DB_URL"),
		RedisAddr: os.Getenv("REDIS_ADDR"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		GRPCPort:  grpcPort,
		HTTPPort:  httpPort,
	}
}
