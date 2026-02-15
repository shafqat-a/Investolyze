package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerPort    string
	GinMode       string
	PostgresDSN   string
	MongoURI      string
	MongoDB       string
	MigrationsDir string
	FlippaEmail   string
	FlippaPassword string
}

func Load() *Config {
	return &Config{
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		GinMode:      getEnv("GIN_MODE", "debug"),
		PostgresDSN:  buildPostgresDSN(),
		MongoURI:     buildMongoURI(),
		MongoDB:      getEnv("MONGO_DB", "investolyze"),
		MigrationsDir:  getEnv("MIGRATIONS_DIR", "migrations"),
		FlippaEmail:    getEnv("FLIPPA_EMAIL", ""),
		FlippaPassword: getEnv("FLIPPA_PASSWORD", ""),
	}
}

func buildPostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		getEnv("POSTGRES_USER", "investolyze"),
		getEnv("POSTGRES_PASSWORD", "changeme"),
		getEnv("POSTGRES_HOST", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_DB", "investolyze"),
	)
}

func buildMongoURI() string {
	return fmt.Sprintf("mongodb://%s:%s",
		getEnv("MONGO_HOST", "localhost"),
		getEnv("MONGO_PORT", "27017"),
	)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
