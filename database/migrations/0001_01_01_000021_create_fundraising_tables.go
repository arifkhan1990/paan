package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFundraisingTables(ctx context.Context) error {
	err := schema.Create(ctx, "donation_campaigns", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.String("slug").Unique()
		table.Text("description")
		table.Decimal("goal_amount", 14, 2)
		table.Decimal("raised_amount", 14, 2).Default(0)
		table.Char("currency").Length(3).Default("BDT")
		table.Enum("status", "draft", "active", "paused", "completed").Default("draft")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "donations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("campaign_id").Nullable().References("donation_campaigns").NullOnDelete()
		table.ForeignID("donor_id").Nullable().References("users").NullOnDelete()
		table.Decimal("amount", 14, 2)
		table.Char("currency").Length(3).Default("BDT")
		table.Enum("status", "pending", "succeeded", "refunded").Default("pending")
		table.String("provider").Nullable()
		table.String("provider_reference").Nullable().Unique()
		table.String("receipt_number").Nullable().Unique()
		table.Timestamp("donated_at").Nullable()
		table.Timestamps()
		table.Index("campaign_id", "status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "scholarships", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.String("slug").Unique()
		table.Text("description")
		table.Decimal("amount", 14, 2)
		table.Enum("status", "draft", "open", "closed").Default("draft")
		table.Date("deadline").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "scholarship_applications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("scholarship_id").References("scholarships").CascadeOnDelete()
		table.ForeignID("applicant_id").References("users").CascadeOnDelete()
		table.Text("statement")
		table.Enum("status", "submitted", "reviewing", "awarded", "rejected").Default("submitted")
		table.ForeignID("reviewed_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("scholarship_id", "applicant_id")
	})
	if err != nil {
		return err
	}

	return nil
}
