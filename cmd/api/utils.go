package main

import (
	"os"
)

type Config struct {
	Port   string
	DBPath string
}

// loadConfig loads config from environment variables
func loadConfig() *Config {
	return &Config{Port: getEnv("PORT", "8080"), DBPath: getEnv("DATABASE_URL", "./data/orders.db")}
}

// getEnv returns the value of an environment variable or a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
