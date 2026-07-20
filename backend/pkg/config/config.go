package config

import (
	"os"
)

type Config struct {
	DBPath      string
	JWTSecret   string
	Port        string
	Environment string
}

func LoadConfig() *Config {
	return &Config{
		DBPath:      getEnv("DB_PATH", "./data/socialnetwork.db"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key"),
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}