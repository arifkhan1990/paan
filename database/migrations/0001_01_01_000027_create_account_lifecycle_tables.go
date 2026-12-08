package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createAccountLifecycleTables adds self-service data export and erasure
// requests plus the TOTP state used for two-factor authentication (PA-08,
// PA-10). Deletion is maker-checked: the request row exists before an
// administrator approves it.
func createAccountLifecycleTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("mfa_secret").Nullable()
		table.Timestamp("mfa_enabled_at").Nullable()
		table.Text("mfa_recovery_codes").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "account_data_exports", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.BigInteger("user_id")
		table.Enum("status", "pending", "ready", "failed").Default("pending")
		table.String("path").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "account_deletion_requests", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.BigInteger("user_id")
		table.Text("reason").Nullable()
		table.Enum("status", "pending", "approved", "rejected", "cancelled").Default("pending")
		table.BigInteger("reviewed_by").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()
		table.Index("user_id")
		table.Index("status")
	})
}
