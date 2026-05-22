package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"developer-metrics-pipeline/processor/internal/domain"
)

type fakePublisher struct {
	published []domain.ProcessedEvent
	err       error
}

func (p *fakePublisher) Publish(ctx context.Context, event domain.ProcessedEvent) error {
	if p.err != nil {
		return p.err
	}
	p.published = append(p.published, event)
	return nil
}

func TestHandleValidEventPublishesProcessedEvent(t *testing.T) {
	publisher := &fakePublisher{}
	uc := NewProcessEventUseCase(publisher, "processor-test", 1, time.Millisecond)
	uc.now = func() time.Time {
		return time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	}

	payload := []byte(`{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/repo","timestamp":"2026-04-15T10:30:00Z"}`)
	processed, err := uc.Handle(context.Background(), payload)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if processed.ProcessorID != "processor-test" {
		t.Fatalf("expected processor id to be set")
	}
	if len(publisher.published) != 1 {
		t.Fatalf("expected one published event, got %d", len(publisher.published))
	}
}

func TestHandleInvalidEventDoesNotPublish(t *testing.T) {
	publisher := &fakePublisher{}
	uc := NewProcessEventUseCase(publisher, "processor-test", 1, time.Millisecond)
	uc.now = func() time.Time {
		return time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	}

	payload := []byte(`{"event_id":"bad-id","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/repo","timestamp":"2026-04-15T10:30:00Z"}`)
	_, err := uc.Handle(context.Background(), payload)
	if err == nil {
		t.Fatal("expected error")
	}
	if len(publisher.published) != 0 {
		t.Fatalf("expected no published events")
	}
}

func TestHandlePublishError(t *testing.T) {
	publisher := &fakePublisher{err: errors.New("sqs unavailable")}
	uc := NewProcessEventUseCase(publisher, "processor-test", 2, time.Millisecond)
	uc.now = func() time.Time {
		return time.Date(2026, 4, 15, 11, 0, 0, 0, time.UTC)
	}

	payload := []byte(`{"event_id":"11111111-1111-4111-8111-111111111111","developer_id":"dev-123","metric_type":"commits","value":10,"repository":"org/repo","timestamp":"2026-04-15T10:30:00Z"}`)
	_, err := uc.Handle(context.Background(), payload)
	if err == nil {
		t.Fatal("expected publish error")
	}
}
