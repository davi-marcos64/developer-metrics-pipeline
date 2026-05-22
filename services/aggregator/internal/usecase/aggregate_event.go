package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"developer-metrics-pipeline/aggregator/internal/domain"
)

var ErrDuplicateEvent = errors.New("duplicate event")

type Repository interface {
	SaveEvent(ctx context.Context, event domain.ProcessedEvent) error
	UpdateSummary(ctx context.Context, event domain.ProcessedEvent) error
}

type AggregateResult struct {
	EventID   string
	Duplicate bool
}

type AggregateEventUseCase struct {
	repository    Repository
	retryAttempts int
	retryBase     time.Duration
	now           func() time.Time
}

func NewAggregateEventUseCase(repository Repository, retryAttempts int, retryBase time.Duration) AggregateEventUseCase {
	return AggregateEventUseCase{
		repository:    repository,
		retryAttempts: retryAttempts,
		retryBase:     retryBase,
		now:           time.Now,
	}
}

func (uc AggregateEventUseCase) Handle(ctx context.Context, payload []byte) (AggregateResult, error) {
	var event domain.ProcessedEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return AggregateResult{}, fmt.Errorf("decode processed event: %w", err)
	}
	if err := event.Validate(uc.now().UTC()); err != nil {
		return AggregateResult{EventID: event.EventID}, err
	}

	err := retry(ctx, uc.retryAttempts, uc.retryBase, func() error {
		return uc.repository.SaveEvent(ctx, event)
	})
	if errors.Is(err, ErrDuplicateEvent) {
		return AggregateResult{EventID: event.EventID, Duplicate: true}, nil
	}
	if err != nil {
		return AggregateResult{EventID: event.EventID}, fmt.Errorf("save event: %w", err)
	}

	if err := retry(ctx, uc.retryAttempts, uc.retryBase, func() error {
		return uc.repository.UpdateSummary(ctx, event)
	}); err != nil {
		return AggregateResult{EventID: event.EventID}, fmt.Errorf("update summary: %w", err)
	}

	return AggregateResult{EventID: event.EventID}, nil
}

func retry(ctx context.Context, attempts int, base time.Duration, fn func() error) error {
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := fn(); err != nil {
			if errors.Is(err, ErrDuplicateEvent) {
				return err
			}
			lastErr = err
			if attempt == attempts {
				break
			}
			timer := time.NewTimer(base * time.Duration(1<<(attempt-1)))
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		return nil
	}
	return lastErr
}
