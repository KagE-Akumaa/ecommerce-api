// Package config is responsible for setting the enviornment variables
package config

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	Port     string
	MongoURI string
	DBName   string
}

func Load() Config {
	godotenv.Load()
	return Config{
		Port:     getEnv("PORT", "8000"),
		MongoURI: getEnv("MONGO_URI", "mongodb"),
		DBName:   getEnv("DB_NAME", "ecommerce"),
	}
}

func getEnv(key, fallback string) string {
	value, exists := os.LookupEnv(key)

	if !exists {
		return fallback
	}

	return value
}
