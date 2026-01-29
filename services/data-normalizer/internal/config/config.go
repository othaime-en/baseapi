package config

import "os"

type Config struct {
	Port        string
	Environment string
	RedisURL    string
	DatabaseURL string
}

func New() *Config {
	return &Config{
		Port:        getEnv("PORT", "3003"),
		Environment: getEnv("ENVIRONMENT", "development"),
		RedisURL:    getEnv("REDIS_URL", "localhost:6379"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
