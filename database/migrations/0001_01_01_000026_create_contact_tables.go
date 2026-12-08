package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContactTables(ctx context.Context) error {
	return schema.Create(ctx, "contact_inquiries", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("email")
		table.String("subject")
		table.Text("message")
		table.Enum("status", "new", "read", "closed").Default("new")
		table.String("ip_address").Nullable()
		table.Timestamps()
		table.Index("status")
	})
}
