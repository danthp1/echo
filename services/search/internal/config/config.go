package config

import "os"

// Config holds environment-based configuration for the search service.
type Config struct {
	ESAddr       string
	KafkaBrokers string
	GRPCPort     string
	HTTPPort     string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		ESAddr:       getEnv("ES_ADDR", "http://localhost:9200"),
		KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
		GRPCPort:     getEnv("GRPC_PORT", "50053"),
		HTTPPort:     getEnv("HTTP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
