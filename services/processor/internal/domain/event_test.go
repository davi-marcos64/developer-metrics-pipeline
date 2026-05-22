package domain

import (
	"testing"
	"time"
)

func TestRawEventValidateSuccess(t *testing.T) {
	event := RawEvent{
		EventID:     "11111111-1111-4111-8111-111111111111",
		DeveloperID: "dev-123",
		MetricType:  MetricCommits,
		Value:       10,
		Repository:  "org/repo",
		Timestamp:   "2026-04-15T10:30:00Z",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err != nil {
		t.Fatalf("expected valid event, got %v", err)
	}
}

func TestRawEventValidateInvalidUUID(t *testing.T) {
	event := RawEvent{
		EventID:     "bad-id",
		DeveloperID: "dev-123",
		MetricType:  MetricCommits,
		Value:       10,
		Timestamp:   "2026-04-15T10:30:00Z",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestRawEventValidateReviewTimeLimit(t *testing.T) {
	event := RawEvent{
		EventID:     "11111111-1111-4111-8111-111111111111",
		DeveloperID: "dev-123",
		MetricType:  MetricReviewTimeMinutes,
		Value:       1441,
		Timestamp:   "2026-04-15T10:30:00Z",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestRawEventValidateFutureTimestamp(t *testing.T) {
	event := RawEvent{
		EventID:     "11111111-1111-4111-8111-111111111111",
		DeveloperID: "dev-123",
		MetricType:  MetricCommits,
		Value:       10,
		Timestamp:   "2026-04-16T10:30:00Z",
	}

	now := time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	if err := event.Validate(now); err == nil {
		t.Fatal("expected validation error")
	}
}
