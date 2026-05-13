package config

import "os"

type Config struct {
	AppPort string
	DBDSN   string
}

func Load() Config {
	return Config{
		AppPort: getenv("APP_PORT", "8080"),
		DBDSN:   getenv("DB_DSN", "postgres://postgres:postgres@localhost:5439/orgdb?sslmode=disable"),
	}
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
