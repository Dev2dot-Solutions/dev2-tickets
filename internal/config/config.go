package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the dev2-tickets service.
type Config struct {
	Port           int
	MongoURI       string
	MongoDatabase  string
	NATSURL        string
	SMTPHost       string
	SMTPPort       int
	SMTPUser       string
	SMTPPassword   string
	ContactEmail   string
	SiteURL        string
	KnowledgeSvcURL string // URL of dev2-knowledge for HTTP calls (fallback if NATS unavailable)
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (*Config, error) {
	port, err := getEnvInt("PORT", 8080)
	if err != nil {
		return nil, fmt.Errorf("PORT: %w", err)
	}

	smtpPort, err := getEnvInt("SMTP_PORT", 587)
	if err != nil {
		return nil, fmt.Errorf("SMTP_PORT: %w", err)
	}

	mongoURI := getEnv("MONGO_URI", "mongodb://root:dev2@mongodb:27017/dev2knowledge?authSource=admin")

	return &Config{
		Port:           port,
		MongoURI:       mongoURI,
		MongoDatabase:  getEnv("MONGO_DATABASE", "dev2knowledge"),
		NATSURL:        getEnv("NATS_URL", "nats://localhost:4223"),
		SMTPHost:       getEnv("SMTP_HOST", ""),
		SMTPPort:       smtpPort,
		SMTPUser:       getEnv("SMTP_USER", ""),
		SMTPPassword:   getEnv("SMTP_PASSWORD", ""),
		ContactEmail:   getEnv("CONTACT_EMAIL", "noreply@dev2.solutions"),
		SiteURL:        getEnv("SITE_URL", "https://dev2.solutions"),
		KnowledgeSvcURL: getEnv("KNOWLEDGE_SVC_URL", "http://dev2-knowledge:8080"),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) (int, error) {
	val := os.Getenv(key)
	if val == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return n, nil
}
