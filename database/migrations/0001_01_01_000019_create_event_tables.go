package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEventTables(ctx context.Context) error {
	err := schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("chapter_id").Nullable().References("chapters").NullOnDelete()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.String("title")
		table.String("slug").Unique()
		table.Text("description")
		table.Enum("type", "reunion", "meetup", "seminar", "workshop", "webinar", "networking", "other").Default("meetup")
		table.Timestamp("starts_at")
		table.Timestamp("ends_at").Nullable()
		table.String("timezone").Default("Asia/Dhaka")
		table.String("venue").Nullable()
		table.Boolean("is_online").Default(false)
		table.Integer("capacity").Nullable()
		table.Enum("status", "draft", "published", "registration_open", "registration_closed", "completed", "cancelled", "archived").Default("draft")
		table.Timestamps()
		table.Index("status", "starts_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "event_ticket_types", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("event_id").References("events").CascadeOnDelete()
		table.String("name")
		table.Decimal("price", 12, 2).Default(0)
		table.Char("currency").Length(3).Default("BDT")
		table.Integer("quantity").Nullable()
		table.Integer("sold").Default(0)
		table.Timestamps()
		table.Index("event_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "event_registrations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("event_id").References("events").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("ticket_type_id").Nullable().References("event_ticket_types").NullOnDelete()
		table.Enum("status", "confirmed", "waitlisted", "cancelled", "checked_in", "attended").Default("confirmed")
		table.String("qr_token").Unique()
		table.Timestamp("checked_in_at").Nullable()
		table.Timestamps()
		table.Unique("event_id", "user_id")
		table.Index("event_id", "status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "event_feedback", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("event_id").References("events").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Integer("rating")
		table.Text("comments").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("event_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "event_certificates", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("event_id").References("events").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("certificate_number").Unique()
		table.Timestamp("issued_at").UseCurrent()
		table.Unique("event_id", "user_id")
	})
	if err != nil {
		return err
	}

	return nil
}
