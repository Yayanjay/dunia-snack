package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	AppPIN      string
	AppSecret   string
	Environment string
}

func Load() *Config {
	_ = godotenv.Load()

	port := getEnv("PORT", "8080")
	dbURL := getEnv("DATABASE_URL", "postgres://dunia:dunia_password@localhost:5432/dunia_snack_db?sslmode=disable")
	pin := getEnv("APP_PIN", "123456")
	secret := getEnv("APP_SECRET", "dunia-snack-secret-key-change-in-prod")
	env := getEnv("ENV", "development")

	return &Config{
		Port:        port,
		DatabaseURL: dbURL,
		AppPIN:      pin,
		AppSecret:   secret,
		Environment: env,
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
