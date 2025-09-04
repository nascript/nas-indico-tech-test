package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
	Workers     int
	BatchSize   int
	CSVDir      string
	GinMode     string
}

func Load() (*Config, error) {
	// Load .env file if exists (ignore error for production)
	_ = godotenv.Load()

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgresql://nas@localhost:5432/tech_test_recruitment?sslmode=disable"),
		Port:        getEnv("PORT", "8080"),
		Workers:     getEnvInt("WORKERS", 8),
		BatchSize:   getEnvInt("BATCH_SIZE", 10000),
		CSVDir:      getEnv("CSV_DIR", "/tmp/settlements"),
		GinMode:     getEnv("GIN_MODE", "release"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}