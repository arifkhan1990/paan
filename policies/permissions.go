package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// RequirePermission allows a user who holds the named permission through a
// current role assignment. It is the single authorization layer for the
// x-permission strings in the OpenAPI contract and the access-control matrix.
// Scope, ownership, maker-checker, and cross-cutting gates stay in the caller.
func RequirePermission(name string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user == nil {
			return auth.Deny("Sign in to continue.")
		}

		count, err := permissionQuery(ctx, user.ID, name).Count(ctx)
		if err != nil {
			return err
		}

		return auth.Allow(count > 0)
	}
}

// RequireAnyPermission allows a user holding at least one of the named
// permissions, for operations the contract marks as callable by several roles.
func RequireAnyPermission(names ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if user == nil {
			return auth.Deny("Sign in to continue.")
		}
		for _, name := range names {
			count, err := permissionQuery(ctx, user.ID, name).Count(ctx)
			if err != nil {
				return err
			}
			if count > 0 {
				return nil
			}
		}

		return auth.Deny("You do not hold a permission required for this action.")
	}
}

func permissionQuery(ctx context.Context, userID int64, name string) *db.Query {
	now := date.Now(ctx)

	return db.Table("role_assignments").
		Join("roles", "roles.id", "=", "role_assignments.role_id").
		Join("role_permissions", "role_permissions.role_id", "=", "roles.id").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		Where("role_assignments.user_id", "=", userID).
		Where("permissions.name", "=", name).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("role_assignments.expires_at").OrWhere("role_assignments.expires_at", ">", now)
		}).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("role_assignments.starts_at").OrWhere("role_assignments.starts_at", "<=", now)
		})
}
