package config

import "os"

// Config holds process-wide settings read from environment variables.
type Config struct {
	DatabaseURL string
	Addr        string
}

func Load() Config {
	return Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://yuyake:yuyake@localhost:5432/yuyake_point?sslmode=disable"),
		Addr:        getEnv("ADDR", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
