package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCareerTables(ctx context.Context) error {
	err := schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.String("website").Nullable()
		table.String("industry").Nullable()
		table.String("logo_path").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "career_jobs", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("company_id").References("companies").CascadeOnDelete()
		table.ForeignID("posted_by").References("users").CascadeOnDelete()
		table.String("title")
		table.String("slug").Unique()
		table.Text("description")
		table.String("category").Nullable()
		table.Enum("employment_type", "full_time", "part_time", "contract", "internship", "volunteer").Default("full_time")
		table.String("location").Nullable()
		table.Boolean("is_remote").Default(false)
		table.Decimal("salary_min", 14, 2).Nullable()
		table.Decimal("salary_max", 14, 2).Nullable()
		table.Char("currency").Length(3).Default("BDT")
		table.Enum("status", "draft", "published", "closed").Default("draft")
		table.Timestamp("published_at").Nullable()
		table.Timestamp("closes_at").Nullable()
		table.Timestamps()
		table.Index("status", "published_at")
		table.Index("company_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "job_applications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("job_id").References("career_jobs").CascadeOnDelete()
		table.ForeignID("applicant_id").References("users").CascadeOnDelete()
		table.Enum("status", "submitted", "shortlisted", "interview", "offer", "accepted", "declined", "rejected", "withdrawn").Default("submitted")
		table.Text("cover_letter").Nullable()
		table.String("resume_path").Nullable()
		table.Timestamps()
		table.Unique("job_id", "applicant_id")
		table.Index("applicant_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "job_application_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("application_id").References("job_applications").CascadeOnDelete()
		table.ForeignID("actor_id").Nullable().References("users").NullOnDelete()
		table.String("from_status").Nullable()
		table.String("to_status")
		table.Text("notes").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("application_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "referrals", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("job_id").References("career_jobs").CascadeOnDelete()
		table.ForeignID("referrer_id").References("users").CascadeOnDelete()
		table.ForeignID("candidate_id").Nullable().References("users").NullOnDelete()
		table.Text("note").Nullable()
		table.Enum("status", "offered", "accepted", "declined").Default("offered")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "career_resources", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.Text("body").Nullable()
		table.String("link").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return nil
}
