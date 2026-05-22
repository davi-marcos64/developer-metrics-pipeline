package usecase

import (
	"context"
	"testing"
	"time"

	"developer-metrics-pipeline/aggregator/internal/domain"
)

type fakeRepository struct {
	saved   []domain.ProcessedEvent
	updated []domain.ProcessedEvent
}

func (r *fakeRepository) SaveEvent(ctx context.Context, event domain.ProcessedEvent) error {
	if event.EventID == "11111111-1111-4111-8111-111111111111" && len(r.saved) > 0 {
		return ErrDuplicateEvent
	}
	r.saved = append(r.saved, event)
	return nil
}

func (r *fakeRepository) UpdateSummary(ctx context.Context, event domain.ProcessedEvent) error {
	r.updated = append(r.updated, event)
	return nil
}

func TestHandleValidEventSavesAndUpdatesSummary(t *testing.T) {
	repo := &fakeRepository{}
	uc := NewAggregateEventUseCase(repo, 1, time.Millisecond)
	uc.now = func() time.Time {
		return time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	}

	payload := []byte(`{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/repo","timestamp":"2026-04-15T10:30:00Z","processed_at":"2026-04-15T10:30:05Z","processor_id":"processor-1"}`)
	result, err := uc.Handle(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if result.Duplicate {
		t.Fatal("expected non-duplicate result")
	}
	if len(repo.saved) != 1 || len(repo.updated) != 1 {
		t.Fatalf("expected save and update")
	}
}

func TestHandleDuplicateEventDoesNotUpdateSummary(t *testing.T) {
	repo := &fakeRepository{saved: []domain.ProcessedEvent{{EventID: "already-saved"}}}
	uc := NewAggregateEventUseCase(repo, 1, time.Millisecond)
	uc.now = func() time.Time {
		return time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	}

	payload := []byte(`{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/repo","timestamp":"2026-04-15T10:30:00Z","processed_at":"2026-04-15T10:30:05Z","processor_id":"processor-1"}`)
	result, err := uc.Handle(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected success for duplicate, got %v", err)
	}
	if !result.Duplicate {
		t.Fatal("expected duplicate result")
	}
	if len(repo.updated) != 0 {
		t.Fatalf("expected no summary update for duplicate")
	}
}
