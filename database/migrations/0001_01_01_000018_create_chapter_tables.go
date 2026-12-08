package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChapterTables(ctx context.Context) error {
	err := schema.Create(ctx, "chapters", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.Enum("type", "country", "city", "interest").Default("country")
		table.String("country").Length(2)
		table.String("city").Nullable()
		table.Text("description").Nullable()
		table.Enum("status", "pending", "active", "suspended").Default("pending")
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
		table.Index("country")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "chapter_memberships", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("chapter_id").References("chapters").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Enum("role", "member", "lead").Default("member")
		table.Enum("status", "pending", "active", "rejected").Default("pending")
		table.Timestamps()
		table.Unique("chapter_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	return nil
}
