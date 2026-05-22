package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	AWSRegion                string
	AWSEndpoint              string
	ProcessedQueueURL        string
	EventsTable              string
	SummaryTable             string
	HTTPAddr                 string
	Workers                  int
	MaxMessages              int
	PollWaitSeconds          int32
	VisibilityTimeoutSeconds int32
	RetryAttempts            int
	RetryBase                time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		AWSRegion:                getEnv("AWS_REGION", "us-east-1"),
		AWSEndpoint:              getEnv("AWS_ENDPOINT", "http://localhost:4566"),
		ProcessedQueueURL:        os.Getenv("PROCESSED_QUEUE_URL"),
		EventsTable:              getEnv("EVENTS_TABLE", "events"),
		SummaryTable:             getEnv("SUMMARY_TABLE", "developer_summary"),
		HTTPAddr:                 getEnv("HTTP_ADDR", ":8080"),
		Workers:                  getEnvInt("WORKERS", 4),
		MaxMessages:              getEnvInt("MAX_MESSAGES", 10),
		PollWaitSeconds:          int32(getEnvInt("POLL_WAIT_SECONDS", 5)),
		VisibilityTimeoutSeconds: int32(getEnvInt("VISIBILITY_TIMEOUT_SECONDS", 5)),
		RetryAttempts:            getEnvInt("RETRY_ATTEMPTS", 3),
		RetryBase:                time.Duration(getEnvInt("RETRY_BASE_MS", 200)) * time.Millisecond,
	}

	if cfg.ProcessedQueueURL == "" {
		return Config{}, fmt.Errorf("PROCESSED_QUEUE_URL is required")
	}
	if cfg.Workers <= 0 {
		return Config{}, fmt.Errorf("WORKERS must be greater than zero")
	}
	if cfg.RetryAttempts <= 0 {
		return Config{}, fmt.Errorf("RETRY_ATTEMPTS must be greater than zero")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
