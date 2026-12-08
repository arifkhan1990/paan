package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// alterUsersAddSuspendedAt gives the auth layer its suspension switch: a
// suspended account keeps every row it owns but can no longer sign in
// (docs/05-api/authentication.md §2.2, PA-10).
func alterUsersAddSuspendedAt(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("suspended_at").Nullable()
	})
}
