package models

import (
	"time"

	"uuid"
)

// IdempotencyKey caches a response for a repeated privileged operation for
// 24 hours, scoped to the acting user (api-conventions.md §4).
type IdempotencyKey struct {
	ID             uuid.UUID `json:"id"`
	UserID         int64     `json:"user_id"`
	RequestKey     string    `json:"request_key"`
	RequestHash    string    `json:"request_hash"`
	ResponseStatus int       `json:"response_status"`
	ResponseBody   string    `json:"response_body"`
	CreatedAt      time.Time `json:"created_at"`
}

// OutboxEvent is a durable cross-domain event written with the producer's
// state. The relay delivers it at least once (ADR-009).
type OutboxEvent struct {
	ID           uuid.UUID  `json:"id"`
	EventType    string     `json:"event_type"`
	Payload      string     `json:"payload"`
	Status       string     `json:"status"`
	Attempts     int        `json:"attempts"`
	AvailableAt  time.Time  `json:"available_at"`
	DispatchedAt *time.Time `json:"dispatched_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

// OutboxConsumption is the dedupe marker for one consumer of one event.
type OutboxConsumption struct {
	ID         uuid.UUID `json:"id"`
	EventID    uuid.UUID `json:"event_id"`
	Consumer   string    `json:"consumer"`
	ConsumedAt time.Time `json:"consumed_at"`
}
