package domain

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	MetricCommits           = "commits"
	MetricPullRequests      = "pull_requests"
	MetricReviewTimeMinutes = "review_time_minutes"
)

var uuidV4Regex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-4[0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`)

type ProcessedEvent struct {
	EventID     string `json:"event_id" dynamodbav:"event_id"`
	DeveloperID string `json:"developer_id" dynamodbav:"developer_id"`
	MetricType  string `json:"metric_type" dynamodbav:"metric_type"`
	Value       int    `json:"value" dynamodbav:"value"`
	Repository  string `json:"repository" dynamodbav:"repository"`
	Timestamp   string `json:"timestamp" dynamodbav:"timestamp"`
	ProcessedAt string `json:"processed_at" dynamodbav:"processed_at"`
	ProcessorID string `json:"processor_id" dynamodbav:"processor_id"`
}

type Summary struct {
	DeveloperID          string  `json:"developer_id"`
	TotalCommits         int     `json:"total_commits"`
	TotalPullRequests    int     `json:"total_pull_requests"`
	AvgReviewTimeMinutes float64 `json:"avg_review_time_minutes"`
	EventsProcessed      int     `json:"events_processed"`
	LastActivity         string  `json:"last_activity"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

func (e ProcessedEvent) Validate(now time.Time) error {
	if strings.TrimSpace(e.EventID) == "" {
		return ValidationError{Field: "event_id", Message: "obrigatório"}
	}
	if !uuidV4Regex.MatchString(e.EventID) {
		return ValidationError{Field: "event_id", Message: "deve ser um UUID v4 válido"}
	}
	if strings.TrimSpace(e.DeveloperID) == "" {
		return ValidationError{Field: "developer_id", Message: "obrigatório"}
	}
	if !isAllowedMetricType(e.MetricType) {
		return ValidationError{Field: "metric_type", Message: "deve ser commits, pull_requests ou review_time_minutes"}
	}
	if e.Value < 0 {
		return ValidationError{Field: "value", Message: "deve ser maior ou igual a zero"}
	}
	if e.MetricType == MetricReviewTimeMinutes && e.Value > 1440 {
		return ValidationError{Field: "value", Message: "review_time_minutes não pode ser maior que 1440(24 horas)"}
	}
	if strings.TrimSpace(e.Timestamp) == "" {
		return ValidationError{Field: "timestamp", Message: "obrigatório"}
	}
	parsedTimestamp, err := time.Parse(time.RFC3339, e.Timestamp)
	if err != nil {
		return ValidationError{Field: "timestamp", Message: "deve ser um valor válido"}
	}
	if parsedTimestamp.After(now) {
		return ValidationError{Field: "timestamp", Message: "não pode estar no futuro"}
	}
	if strings.TrimSpace(e.ProcessedAt) == "" {
		return ValidationError{Field: "processed_at", Message: "obrigatório"}
	}
	if _, err := time.Parse(time.RFC3339, e.ProcessedAt); err != nil {
		return ValidationError{Field: "processed_at", Message: "deve ser um valor válido"}
	}
	if strings.TrimSpace(e.ProcessorID) == "" {
		return ValidationError{Field: "processor_id", Message: "obrigatório"}
	}
	return nil
}

func ExtractEventID(payload []byte) string {
	var event struct {
		EventID string `json:"event_id"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		return ""
	}
	return event.EventID
}

func isAllowedMetricType(metricType string) bool {
	switch metricType {
	case MetricCommits, MetricPullRequests, MetricReviewTimeMinutes:
		return true
	default:
		return false
	}
}
