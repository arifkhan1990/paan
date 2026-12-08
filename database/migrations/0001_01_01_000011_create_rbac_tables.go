package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createRBACTables(ctx context.Context) error {
	// Roles are seeded data, never hardcoded checks; permission checks read
	// these tables through policies.
	err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Unique()
		table.String("display_name")
		table.Text("description").Nullable()
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Unique()
		table.String("display_name")
		table.String("group").Length(50)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignUUID("role_id").References("roles").CascadeOnDelete()
		table.ForeignUUID("permission_id").References("permissions").CascadeOnDelete()
		table.Primary("role_id", "permission_id")
	})
	if err != nil {
		return err
	}

	// scope_type + nullable scope columns implement scoped RBAC: a role can be
	// global, limited to one department, or (later) to one chapter. Temporary
	// elevated access uses starts_at/expires_at.
	err = schema.Create(ctx, "role_assignments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("role_id").References("roles").CascadeOnDelete()
		table.Enum("scope_type", "global", "department").Default("global")
		table.ForeignUUID("department_id").Nullable().References("departments").NullOnDelete()
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.ForeignID("granted_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	// NULLS NOT DISTINCT so a user cannot hold the same global role twice:
	// department_id is NULL for global scope, which plain UNIQUE would treat
	// as all-distinct.
	_, err = db.Exec(ctx, `
		create unique index role_assignments_user_role_scope_unique
		on role_assignments (user_id, role_id, scope_type, department_id)
		nulls not distinct
	`)
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_security_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("event_type").Length(100)
		table.String("ip_address").Nullable()
		table.String("user_agent").Nullable()
		table.JSONB("metadata").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_consents", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("consent_key").Length(100)
		table.String("policy_version").Length(20)
		table.Boolean("granted").Default(false)
		table.Timestamp("granted_at").Nullable()
		table.Timestamp("withdrawn_at").Nullable()
		table.Timestamps()
		table.Unique("user_id", "consent_key")
	})
	if err != nil {
		return err
	}

	return nil
}
