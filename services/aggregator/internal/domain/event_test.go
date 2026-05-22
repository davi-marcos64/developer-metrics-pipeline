package domain

import (
	"testing"
	"time"
)

func TestProcessedEventValidateSuccess(t *testing.T) {
	event := ProcessedEvent{
		EventID:     "11111111-1111-4111-8111-111111111111",
		DeveloperID: "dev-123",
		MetricType:  MetricCommits,
		Value:       10,
		Repository:  "org/repo",
		Timestamp:   "2026-04-15T10:30:00Z",
		ProcessedAt: "2026-04-15T10:30:05Z",
		ProcessorID: "processor-1",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err != nil {
		t.Fatalf("expected valid event, got %v", err)
	}
}

func TestProcessedEventValidateMissingProcessorID(t *testing.T) {
	event := ProcessedEvent{
		EventID:     "11111111-1111-4111-8111-111111111111",
		DeveloperID: "dev-123",
		MetricType:  MetricCommits,
		Value:       10,
		Timestamp:   "2026-04-15T10:30:00Z",
		ProcessedAt: "2026-04-15T10:30:05Z",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err == nil {
		t.Fatal("expected validation error")
	}
}
