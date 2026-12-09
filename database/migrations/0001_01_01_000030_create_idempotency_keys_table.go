package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createIdempotencyKeysTable backs the 24-hour per-user response cache used
// by money, capacity, ballot, and irreversible-state operations
// (05-api/api-conventions.md §4).
func createIdempotencyKeysTable(ctx context.Context) error {
	return schema.Create(ctx, "idempotency_keys", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.BigInteger("user_id")
		table.String("request_key").Length(64)
		table.String("request_hash").Length(64)
		table.Integer("response_status")
		table.Text("response_body")
		table.Timestamp("created_at")
		table.Index("user_id", "request_key", "created_at")
	})
}
