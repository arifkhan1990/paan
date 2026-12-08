package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotificationTables(ctx context.Context) error {
	err := schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("type").Length(100)
		table.String("title")
		table.Text("body").Nullable()
		table.String("url").Nullable()
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id", "read_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "notification_preferences", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("category").Length(100)
		table.String("channel").Length(30)
		table.Boolean("enabled").Default(true)
		table.Timestamps()
		table.Unique("user_id", "category", "channel")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "notification_templates", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("key").Unique()
		table.String("channel").Length(30).Default("email")
		table.String("subject")
		table.Text("body")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "notification_deliveries", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("notification_id").Nullable().References("notifications").NullOnDelete()
		table.String("channel").Length(30)
		table.Enum("status", "queued", "sent", "failed").Default("queued")
		table.Text("error").Nullable()
		table.Timestamp("sent_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	return nil
}
