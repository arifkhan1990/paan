package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMentorshipTables(ctx context.Context) error {
	err := schema.Create(ctx, "mentor_profiles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Unique().References("users").CascadeOnDelete()
		table.String("headline")
		table.Text("expertise")
		table.Integer("capacity").Default(1)
		table.Boolean("is_available").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mentorship_requests", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("requester_id").References("users").CascadeOnDelete()
		table.ForeignID("mentor_id").References("users").CascadeOnDelete()
		table.String("focus_area")
		table.Text("message").Nullable()
		table.Enum("status", "pending", "accepted", "declined", "cancelled", "completed").Default("pending")
		table.Timestamp("responded_at").Nullable()
		table.Timestamps()
		table.Index("mentor_id", "status")
		table.Index("requester_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mentorship_matches", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("request_id").Unique().References("mentorship_requests").CascadeOnDelete()
		table.ForeignID("mentor_id").References("users").CascadeOnDelete()
		table.ForeignID("mentee_id").References("users").CascadeOnDelete()
		table.Enum("status", "active", "ended").Default("active")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()
		table.Index("mentor_id")
		table.Index("mentee_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mentorship_sessions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("match_id").References("mentorship_matches").CascadeOnDelete()
		table.String("title")
		table.Timestamp("scheduled_at")
		table.Integer("duration_minutes").Default(60)
		table.String("meeting_link").Nullable()
		table.Enum("status", "scheduled", "completed", "cancelled").Default("scheduled")
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Index("match_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "mentorship_session_feedback", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("session_id").References("mentorship_sessions").CascadeOnDelete()
		table.ForeignID("author_id").References("users").CascadeOnDelete()
		table.Integer("rating")
		table.Text("comments").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("session_id", "author_id")
	})
	if err != nil {
		return err
	}

	return nil
}
