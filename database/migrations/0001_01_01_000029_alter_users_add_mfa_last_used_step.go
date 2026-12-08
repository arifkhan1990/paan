package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createMfaReplayGuard stores the last accepted TOTP time-step so a code
// cannot be used twice inside its 30-second validity window
// (docs/05-api/authentication.md §5 — replay defence).
func createMfaReplayGuard(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.BigInteger("mfa_last_used_step").Nullable()
		// Ciphertext is longer than the original base32 secret.
		table.Text("mfa_secret").Nullable().Change()
	})
}
