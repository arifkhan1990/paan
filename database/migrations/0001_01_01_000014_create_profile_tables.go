package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProfileTables(ctx context.Context) error {
	// A profile is the member's public and professional identity. Every
	// personal field starts private; the member opts fields into wider
	// visibility explicitly (docs/07-security/privacy-policy-requirements.md).
	err := schema.Create(ctx, "alumni_profiles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Unique().References("users").CascadeOnDelete()
		table.String("headline").Nullable()
		table.Text("bio").Nullable()
		table.String("photo_path").Nullable()
		table.String("country").Length(2).Nullable()
		table.String("city").Nullable()
		table.String("industry").Nullable()
		table.String("current_company").Nullable()
		table.String("job_title").Nullable()
		table.Text("expertise").Nullable()
		table.Enum("visibility", "public", "verified_members", "connections", "private").Default("verified_members")
		table.Boolean("is_directory_visible").Default(false)
		table.Boolean("featured").Default(false)
		table.Integer("completeness").Default(0)
		table.Timestamps()
		table.Index("country")
		table.Index("industry")
		table.Index("is_directory_visible")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "profile_employments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.String("company")
		table.String("title")
		table.String("industry").Nullable()
		table.Date("start_date").Nullable()
		table.Date("end_date").Nullable()
		table.Boolean("is_current").Default(false)
		table.Text("description").Nullable()
		table.Timestamps()
		table.Index("profile_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "profile_educations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.String("institution")
		table.String("degree")
		table.String("field_of_study").Nullable()
		table.Integer("start_year").Nullable()
		table.Integer("end_year").Nullable()
		table.Timestamps()
		table.Index("profile_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "profile_skills", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.String("name")
		table.String("level").Nullable()
		table.Integer("years_experience").Nullable()
		table.Timestamps()
		table.Unique("profile_id", "name")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "profile_links", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.String("kind").Length(50)
		table.String("url")
		table.Timestamps()
		table.Index("profile_id")
	})
	if err != nil {
		return err
	}

	// Per-field visibility keeps personal contact data private while the
	// member chooses what the directory and public website may show.
	err = schema.Create(ctx, "profile_visibility_settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.String("field").Length(100)
		table.Enum("visibility", "public", "verified_members", "connections", "private").Default("private")
		table.Timestamps()
		table.Unique("profile_id", "field")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "saved_members", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("profile_id").References("alumni_profiles").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("user_id", "profile_id")
	})
	if err != nil {
		return err
	}

	return nil
}
