package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMembershipTables(ctx context.Context) error {
	err := schema.Create(ctx, "membership_types", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("code").Unique()
		table.Text("description").Nullable()
		table.Decimal("fee_amount", 12, 2).Default(0)
		table.Char("currency").Length(3).Default("BDT")
		table.Integer("duration_months").Nullable()
		table.Boolean("is_active").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// Membership status is separate from the user account status: a verified
	// user may still hold a suspended or expired membership.
	err = schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("type_id").References("membership_types").RestrictOnDelete()
		table.String("member_number").Nullable().Unique()
		table.Enum("status", "active", "expired", "suspended", "cancelled").Default("active")
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("suspended_at").Nullable()
		table.Text("suspension_reason").Nullable()
		table.Timestamps()
		table.Index("user_id")
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "verification_cases", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Enum("status", "draft", "submitted", "under_review", "approved", "rejected", "resubmitted", "appealed").Default("draft")
		table.ForeignID("assigned_to").Nullable().References("users").NullOnDelete()
		table.ForeignID("decided_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Text("decision_notes").Nullable()
		table.Timestamps()
		table.Index("user_id")
		table.Index("status")
	})
	if err != nil {
		return err
	}

	// Evidence files live outside the public profile boundary, always.
	err = schema.Create(ctx, "verification_evidence", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("case_id").References("verification_cases").CascadeOnDelete()
		table.Enum("kind", "academic_record", "certificate", "transcript", "student_id", "other")
		table.String("disk_path")
		table.String("original_filename")
		table.String("mime_type").Length(100)
		table.BigInteger("size_bytes")
		table.ForeignID("uploaded_by").References("users").CascadeOnDelete()
		table.Timestamps()
		table.Index("case_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "verification_reviews", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("case_id").References("verification_cases").CascadeOnDelete()
		table.ForeignID("reviewer_id").References("users").RestrictOnDelete()
		table.Enum("action", "note", "request_more_info", "approve", "reject")
		table.Text("notes").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("case_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "membership_history", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("membership_id").References("memberships").CascadeOnDelete()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(100)
		table.String("from_status").Nullable()
		table.String("to_status").Nullable()
		table.Text("notes").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("membership_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "membership_cards", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("membership_id").References("memberships").CascadeOnDelete()
		table.String("card_number").Unique()
		table.Enum("status", "active", "expired", "revoked").Default("active")
		table.Timestamp("issued_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.Text("revoked_reason").Nullable()
		table.Timestamps()
		table.Index("membership_id")
	})
	if err != nil {
		return err
	}

	return nil
}
