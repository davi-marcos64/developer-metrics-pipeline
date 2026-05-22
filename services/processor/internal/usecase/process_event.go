package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"developer-metrics-pipeline/processor/internal/domain"
)

type Publisher interface {
	Publish(ctx context.Context, event domain.ProcessedEvent) error
}

type ProcessEventUseCase struct {
	publisher     Publisher
	processorID   string
	retryAttempts int
	retryBase     time.Duration
	now           func() time.Time
}

func NewProcessEventUseCase(publisher Publisher, processorID string, retryAttempts int, retryBase time.Duration) ProcessEventUseCase {
	return ProcessEventUseCase{
		publisher:     publisher,
		processorID:   processorID,
		retryAttempts: retryAttempts,
		retryBase:     retryBase,
		now:           time.Now,
	}
}

func (uc ProcessEventUseCase) Handle(ctx context.Context, payload []byte) (domain.ProcessedEvent, error) {
	var raw domain.RawEvent
	if err := json.Unmarshal(payload, &raw); err != nil {
		return domain.ProcessedEvent{}, fmt.Errorf("decode raw event: %w", err)
	}

	processedAt := uc.now().UTC()
	if err := raw.Validate(processedAt); err != nil {
		return domain.ProcessedEvent{}, err
	}

	processed := raw.ToProcessed(processedAt, uc.processorID)
	if err := retry(ctx, uc.retryAttempts, uc.retryBase, func() error {
		return uc.publisher.Publish(ctx, processed)
	}); err != nil {
		return domain.ProcessedEvent{}, fmt.Errorf("publish processed event: %w", err)
	}

	return processed, nil
}

func retry(ctx context.Context, attempts int, base time.Duration, fn func() error) error {
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := fn(); err != nil {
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
