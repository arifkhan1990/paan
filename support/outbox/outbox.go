// Package outbox implements ADR-009: cross-domain events are written inside
// the producing transaction and delivered at least once. Consumers mark each
// (event, consumer) pair so a redelivery has no second effect.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"uuid"

	"app/models"
)

// Handler turns a stored payload into domain work.
type Handler func(ctx context.Context, payload json.RawMessage) error

var handlers = map[string]Handler{}

// Register installs the single consumer for an event type. Register once at
// startup; a missing handler leaves the event pending for the relay.
func Register(eventType string, handler Handler) {
	handlers[eventType] = handler
}

// Record writes an event with the caller's writes. Pass the same context (a
// *web.Request in handlers) so a rollback also rolls the event back.
func Record(ctx context.Context, eventType string, payload any) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.OutboxEvent{
		EventType:   eventType,
		Payload:     string(encoded),
		Status:      "pending",
		AvailableAt: time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
	})
}

// Consume delivers one stored event to its registered consumer, skipping work
// that this consumer has already acknowledged.
func Consume(ctx context.Context, event models.OutboxEvent) error {
	handler, ok := handlers[event.EventType]
	if !ok {
		return nil
	}

	seen, err := model.Query[models.OutboxConsumption]().
		Where("event_id", "=", event.ID).
		Where("consumer", "=", event.EventType).
		Exists(ctx)
	if err != nil {
		return err
	}
	if seen {
		return nil
	}
	if err := handler(ctx, json.RawMessage(event.Payload)); err != nil {
		return err
	}

	return model.Create(ctx, &models.OutboxConsumption{
		EventID:    event.ID,
		Consumer:   event.EventType,
		ConsumedAt: time.Now().UTC(),
	})
}

// MarkDispatched finishes an event whose consumers have all been invoked.
func MarkDispatched(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := db.Table("outbox_events").Where("id", "=", id).Update(ctx, db.Values{
		"status":        "dispatched",
		"dispatched_at": now,
	})

	return err
}

// Retry schedules a failed event with bounded exponential backoff, moving it
// to the dead list after ten attempts.
func Retry(ctx context.Context, event models.OutboxEvent) error {
	attempts := event.Attempts + 1
	status := "pending"
	backoff := time.Duration(1<<min(attempts, 6)) * time.Minute
	if attempts >= 10 {
		status = "dead"
		backoff = 0
	}

	_, err := db.Table("outbox_events").Where("id", "=", event.ID).Update(ctx, db.Values{
		"status":       status,
		"attempts":     attempts,
		"available_at": time.Now().UTC().Add(backoff),
	})

	return err
}

// Pending returns the next batch due for delivery, oldest first.
func Pending(ctx context.Context, limit int) ([]models.OutboxEvent, error) {
	return model.Query[models.OutboxEvent]().
		Where("status", "=", "pending").
		Where("available_at", "<=", time.Now().UTC()).
		OrderBy("created_at").
		Limit(limit).
		Get(ctx)
}

// ErrNoHandler reports a missing consumer registration.
var ErrNoHandler = errors.New("outbox: no consumer registered for this event")
