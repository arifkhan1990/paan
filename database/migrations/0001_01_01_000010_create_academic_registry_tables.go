package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAcademicRegistryTables(ctx context.Context) error {
	err := schema.Create(ctx, "universities", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.String("country").Length(2)
		table.String("website").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "faculties", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("university_id").References("universities").CascadeOnDelete()
		table.String("name")
		table.String("slug")
		table.Unique("university_id", "slug")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// Departments are database rows, never a hardcoded enum: a new department
	// must be addable without a redesign (PA-02).
	err = schema.Create(ctx, "departments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("faculty_id").References("faculties").CascadeOnDelete()
		table.String("name")
		table.String("slug")
		table.String("code").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("faculty_id", "slug")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "degree_programmes", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("department_id").References("departments").CascadeOnDelete()
		table.String("name")
		table.String("code").Nullable()
		table.Enum("level", "certificate", "diploma", "undergraduate", "postgraduate")
		table.Integer("duration_years").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// A cohort is a batch of students, distinct from a graduation year.
	err = schema.Create(ctx, "academic_cohorts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("department_id").References("departments").CascadeOnDelete()
		table.ForeignUUID("programme_id").Nullable().References("degree_programmes").NullOnDelete()
		table.String("label")
		table.Integer("start_year")
		table.Integer("graduation_year").Nullable()
		table.Timestamps()
		table.Unique("department_id", "label")
	})
	if err != nil {
		return err
	}

	// user_id stays nullable so the registrar can preload records for people
	// who have not registered yet; registration links them later.
	err = schema.Create(ctx, "academic_records", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignUUID("department_id").References("departments").RestrictOnDelete()
		table.ForeignUUID("programme_id").References("degree_programmes").RestrictOnDelete()
		table.ForeignUUID("cohort_id").Nullable().References("academic_cohorts").NullOnDelete()
		table.String("registration_number").Nullable()
		table.Date("enrollment_date").Nullable()
		table.Date("graduation_date").Nullable()
		table.Enum("status", "enrolled", "graduated", "withdrawn", "suspended").Default("enrolled")
		table.Timestamps()
		table.Index("user_id")
		table.Unique("department_id", "registration_number")
	})
	if err != nil {
		return err
	}

	return nil
}
