package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGovernanceTables(ctx context.Context) error {
	err := schema.Create(ctx, "governance_committees", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Date("term_start").Nullable()
		table.Date("term_end").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "committee_members", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("committee_id").References("governance_committees").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("position").Length(120)
		table.Date("starts_at").Nullable()
		table.Date("ends_at").Nullable()
		table.Timestamps()
		table.Unique("committee_id", "user_id", "position")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "governance_meetings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.Timestamp("scheduled_at")
		table.String("location").Nullable()
		table.Enum("status", "scheduled", "completed", "cancelled").Default("scheduled")
		table.Text("minutes").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
		table.Index("scheduled_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "governance_resolutions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("meeting_id").Nullable().References("governance_meetings").NullOnDelete()
		table.String("title")
		table.Text("body")
		table.Enum("status", "proposed", "passed", "rejected").Default("proposed")
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "governance_elections", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Enum("status", "draft", "open", "closed", "cancelled").Default("draft")
		table.Timestamp("opens_at").Nullable()
		table.Timestamp("closes_at").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "election_candidates", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("election_id").References("governance_elections").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("position").Length(120)
		table.Text("manifesto").Nullable()
		table.Timestamps()
		table.Unique("election_id", "user_id", "position")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "election_ballots", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("election_id").References("governance_elections").CascadeOnDelete()
		table.ForeignID("voter_id").References("users").CascadeOnDelete()
		table.UUID("candidate_id").References("election_candidates").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("election_id", "voter_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "governance_complaints", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("complainant_id").References("users").CascadeOnDelete()
		table.String("subject")
		table.Text("body")
		table.Enum("status", "open", "investigating", "resolved", "dismissed").Default("open")
		table.Text("resolution").Nullable()
		table.ForeignID("handled_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	return nil
}
