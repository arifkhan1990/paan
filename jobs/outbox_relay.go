package jobs

import (
	"context"

	"app/support/outbox"
)

// OutboxRelay drains due events. It is safe to run repeatedly: consumers are
// deduplicated by (event_id, consumer) and the event is only marked dispatched
// after every consumer succeeds (ADR-009).
type OutboxRelay struct{}

func (OutboxRelay) Handle(ctx context.Context) error {
	batch, err := outbox.Pending(ctx, 50)
	if err != nil {
		return err
	}

	for _, event := range batch {
		if err := outbox.Consume(ctx, event); err != nil {
			if retryErr := outbox.Retry(ctx, event); retryErr != nil {
				return retryErr
			}
			continue
		}
		if err := outbox.MarkDispatched(ctx, event.ID); err != nil {
			return err
		}
	}

	return nil
}
