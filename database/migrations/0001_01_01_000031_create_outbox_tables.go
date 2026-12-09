package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createOutboxTables stores cross-domain events in the producer's transaction
// and records which consumers have already handled each one (ADR-009).
func createOutboxTables(ctx context.Context) error {
	if err := schema.Create(ctx, "outbox_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("event_type").Length(120)
		table.Text("payload")
		table.String("status").Length(20).Default("pending")
		table.Integer("attempts").Default(0)
		table.Timestamp("available_at")
		table.Timestamp("dispatched_at").Nullable()
		table.Timestamp("created_at")
		table.Index("status", "available_at")
		table.Check("outbox_events_status_check", "status IN ('pending','dispatched','dead')")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "outbox_consumptions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.UUID("event_id")
		table.String("consumer").Length(120)
		table.Timestamp("consumed_at")
		table.Index("event_id", "consumer")
	})
}
