package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort    string
	PostgresDSN string
	MongoURI    string
	MongoDBName string
}

func Load() (*Config, error) {

	// Não falha caso o .env não exista.
	_ = godotenv.Load()

	cfg := &Config{
		GRPCPort:    getEnv("GRPC_PORT", "50051"),
		PostgresDSN: os.Getenv("POSTGRES_DSN"),
		MongoURI:    os.Getenv("MONGO_URI"),
		MongoDBName: os.Getenv("MONGO_DB_NAME"),
	}

	if cfg.PostgresDSN == "" {
		return nil, fmt.Errorf("POSTGRES_DSN is required")
	}

	if cfg.MongoURI == "" {
		return nil, fmt.Errorf("MONGO_URI is required")
	}

	if cfg.MongoDBName == "" {
		return nil, fmt.Errorf("MONGO_DB_NAME is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
