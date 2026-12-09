package feature_test

import (
	"context"
	"encoding/json"
	"testing"

	"go.laravel.com/db"

	"app/jobs"
	"app/support/outbox"
	"app/tests"
)

// Cross-domain events are durable and consumers see each event exactly once
// even when the relay is run twice (ADR-009).
func TestOutboxRelayDeliversOnce(t *testing.T) {
	client := tests.New(t)
	calls := 0
	outbox.Register("test.delivery", func(_ context.Context, payload json.RawMessage) error {
		calls++
		var body map[string]any
		if err := json.Unmarshal(payload, &body); err != nil {
			return err
		}
		if body["member"] != "Nusrat" {
			t.Errorf("unexpected payload: %v", body)
		}

		return nil
	})

	if err := outbox.Record(client.Context(), "test.delivery", map[string]any{"member": "Nusrat"}); err != nil {
		t.Fatalf("record event: %v", err)
	}
	if err := (jobs.OutboxRelay{}).Handle(client.Context()); err != nil {
		t.Fatalf("relay: %v", err)
	}
	if err := (jobs.OutboxRelay{}).Handle(client.Context()); err != nil {
		t.Fatalf("second relay: %v", err)
	}
	if calls != 1 {
		t.Fatalf("consumer ran %d times, want 1", calls)
	}
	client.AssertDatabaseHas("outbox_events", db.Values{"event_type": "test.delivery", "status": "dispatched"})
	client.AssertDatabaseHas("outbox_consumptions", db.Values{"consumer": "test.delivery"})
}

// Failed deliveries stay pending with backoff instead of being lost.
func TestOutboxRelayRetriesFailures(t *testing.T) {
	client := tests.New(t)
	outbox.Register("test.retry", func(context.Context, json.RawMessage) error {
		return context.DeadlineExceeded
	})

	if err := outbox.Record(client.Context(), "test.retry", map[string]any{"attempt": 1}); err != nil {
		t.Fatal(err)
	}
	if err := (jobs.OutboxRelay{}).Handle(client.Context()); err != nil {
		t.Fatalf("relay: %v", err)
	}
	client.AssertDatabaseHas("outbox_events", db.Values{"event_type": "test.retry", "status": "pending", "attempts": 1})
}
