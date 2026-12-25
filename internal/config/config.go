package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	GeminiAPIKey  string
	GroqAPIKey    string
	AllowedOrigin string
	Env           string
	// TrustedProxies are the IPs/CIDRs allowed to set X-Forwarded-For.
	TrustedProxies []string
	// OnFly is true on a Fly.io machine; Fly sets FLY_APP_NAME at runtime.
	OnFly bool
}

func Load() *Config {
	wd, _ := os.Getwd()
	log.Println("Working directory:", wd)

	if err := godotenv.Load(); err != nil {
		log.Printf("godotenv.Load() error: %v\n", err)
	}

	return &Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", ""),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", ""),
		GeminiAPIKey:  getEnv("GEMINI_API_KEY", ""),
		GroqAPIKey:    getEnv("GROQ_API_KEY", ""),
		AllowedOrigin: getEnv("ALLOWED_ORIGIN", "http://localhost:3000"),
		Env:           getEnv("ENV", "development"),

		TrustedProxies: splitList(os.Getenv("TRUSTED_PROXIES")),
		OnFly:          os.Getenv("FLY_APP_NAME") != "",
	}
}

// splitList parses a comma-separated value, dropping blanks.
func splitList(s string) []string {
	var out []string
	for _, item := range strings.Split(s, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
