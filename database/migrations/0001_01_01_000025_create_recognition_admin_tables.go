package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRecognitionAdminTables(ctx context.Context) error {
	err := schema.Create(ctx, "recognition_achievements", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("title")
		table.String("type").Length(50)
		table.Text("description").Nullable()
		table.Date("achieved_at").Nullable()
		table.Enum("status", "pending", "approved", "rejected").Default("pending")
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "recognition_awards", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.Text("description").Nullable()
		table.Integer("year")
		table.Enum("status", "draft", "active", "closed").Default("draft")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "recognition_nominations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("award_id").References("recognition_awards").CascadeOnDelete()
		table.ForeignID("nominee_id").References("users").CascadeOnDelete()
		table.ForeignID("nominator_id").References("users").CascadeOnDelete()
		table.Text("reason")
		table.Enum("status", "pending", "approved", "rejected").Default("pending")
		table.ForeignID("decided_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("award_id", "nominee_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(100)
		table.String("entity_type").Length(100)
		table.String("entity_id").Nullable()
		table.JSONB("before").Nullable()
		table.JSONB("after").Nullable()
		table.String("ip_address").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("entity_type", "entity_id")
		table.Index("actor_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "system_settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("key").Unique()
		table.JSONB("value")
		table.ForeignID("updated_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "report_exports", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("report").Length(100)
		table.String("format").Length(10).Default("csv")
		table.Enum("status", "queued", "ready", "failed").Default("queued")
		table.String("path").Nullable()
		table.ForeignID("requested_by").References("users").CascadeOnDelete()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return nil
}
