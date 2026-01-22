package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port           int
	DatabaseURL    string
	WorkerPoolSize int

	// Alert configurations
	SlackWebhookURL string
	SMTPHost        string
	SMTPPort        int
	SMTPUser        string
	SMTPPass        string

	// Monitoring settings
	DefaultInterval int
	DefaultTimeout  int
	MaxRetries      int
}

func Load() *Config {
	return &Config{
		Port:           getEnvAsInt("PORT", 8080),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://monitor:password@localhost:5432/service_monitor?sslmode=disable"),
		WorkerPoolSize: getEnvAsInt("WORKER_POOL_SIZE", 10),

		SlackWebhookURL: getEnv("SLACK_WEBHOOK_URL", ""),
		SMTPHost:        getEnv("SMTP_HOST", ""),
		SMTPPort:        getEnvAsInt("SMTP_PORT", 587),
		SMTPUser:        getEnv("SMTP_USER", ""),
		SMTPPass:        getEnv("SMTP_PASS", ""),

		DefaultInterval: getEnvAsInt("DEFAULT_INTERVAL", 60),
		DefaultTimeout:  getEnvAsInt("DEFAULT_TIMEOUT", 10),
		MaxRetries:      getEnvAsInt("MAX_RETRIES", 3),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
