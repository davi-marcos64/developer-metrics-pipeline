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

type RawEvent struct {
	EventID     string `json:"event_id"`
	DeveloperID string `json:"developer_id"`
	MetricType  string `json:"metric_type"`
	Value       int    `json:"value"`
	Repository  string `json:"repository"`
	Timestamp   string `json:"timestamp"`
}

type ProcessedEvent struct {
	EventID     string `json:"event_id"`
	DeveloperID string `json:"developer_id"`
	MetricType  string `json:"metric_type"`
	Value       int    `json:"value"`
	Repository  string `json:"repository"`
	Timestamp   string `json:"timestamp"`
	ProcessedAt string `json:"processed_at"`
	ProcessorID string `json:"processor_id"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf(" não é valido %s: %s", e.Field, e.Message)
}

func (e RawEvent) Validate(now time.Time) error {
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
	parsed, err := time.Parse(time.RFC3339, e.Timestamp)
	if err != nil {
		return ValidationError{Field: "timestamp", Message: "deve ser um valor válido"}
	}
	if parsed.After(now) {
		return ValidationError{Field: "timestamp", Message: "não pode estar no futuro"}
	}
	return nil
}

func (e RawEvent) ToProcessed(processedAt time.Time, processorID string) ProcessedEvent {
	return ProcessedEvent{
		EventID:     e.EventID,
		DeveloperID: e.DeveloperID,
		MetricType:  e.MetricType,
		Value:       e.Value,
		Repository:  e.Repository,
		Timestamp:   e.Timestamp,
		ProcessedAt: processedAt.UTC().Format(time.RFC3339),
		ProcessorID: processorID,
	}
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
