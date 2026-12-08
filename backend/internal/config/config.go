package config

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	DatabasePath       string
	Environment        string
	AppPIN             string
	AppSecret          string
	CORSAllowedOrigins []string
}

func Load() *Config {
	_ = godotenv.Load()

	env := getEnv("ENV", "development")
	dbPath := getEnv("DATABASE_PATH", "./data/dunia_snack.db")
	pin := getEnv("APP_PIN", "123456")
	secret := os.Getenv("APP_SECRET")

	if secret == "" {
		if env == "production" {
			log.Fatal("FATAL: APP_SECRET must be set in production")
		}
		secret = "dunia_snack_dev_secret_local_only_change_in_prod"
	}

	if dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file:") {
		dir := filepath.Dir(dbPath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				log.Fatalf("FATAL: failed to create database directory %s: %v", dir, err)
			}
		}
	}

	rawOrigins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:4173,http://127.0.0.1:4173,http://localhost:8085")
	origins := make([]string, 0)
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return &Config{
		Port:               getEnv("PORT", "8081"),
		DatabasePath:       dbPath,
		Environment:        env,
		AppPIN:             pin,
		AppSecret:          secret,
		CORSAllowedOrigins: origins,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
