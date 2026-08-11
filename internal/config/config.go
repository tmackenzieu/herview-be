package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the API.
type Config struct {
	Port         string
	Env          string
	DatabaseURL  string
	AllowOrigins []string
}

// Load reads a .env file (if present) and environment variables into Config.
func Load() Config {
	_ = godotenv.Load() // no-op if .env doesn't exist (e.g. in prod)

	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		Env:         getEnv("ENV", "development"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		AllowOrigins: []string{
			getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		},
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
