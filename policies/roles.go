package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// MfaRequiredRoles are the positions that cannot sign in without a second
// factor (docs/05-api/authentication.md §5, DEC-07 provisional).
var MfaRequiredRoles = []string{
	"platform_owner",
	"super_administrator",
	"treasurer",
	"finance_approver",
	"finance_reviewer",
	"auditor",
}

// HoldsAnyRole reports whether the user currently holds any of the named
// roles, using the same validity window as the authorization abilities.
func HoldsAnyRole(ctx context.Context, userID int64, roleNames ...string) (bool, error) {
	for _, roleName := range roleNames {
		holds, err := holdsRole(ctx, userID, roleName)
		if err != nil {
			return false, err
		}
		if holds {
			return true, nil
		}
	}

	return false, nil
}

// RequireRole allows a user who currently holds roleName in at least one
// assignment: started, unexpired, and active. Scope (department or chapter)
// is enforced by the abilities that need it, not here.
func RequireRole(roleName string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		holds, err := holdsRole(ctx, user.ID, roleName)
		if err != nil {
			return err
		}

		return auth.Allow(holds)
	}
}

// RequireAnyRole allows a user who holds at least one of the named roles.
func RequireAnyRole(roleNames ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		for _, roleName := range roleNames {
			holds, err := holdsRole(ctx, user.ID, roleName)
			if err != nil {
				return err
			}

			if holds {
				return nil
			}
		}

		return auth.Deny("This action requires a different role.")
	}
}

func holdsRole(ctx context.Context, userID int64, roleName string) (bool, error) {
	now := date.Now(ctx)

	count, err := db.Table("role_assignments").
		Join("roles", "roles.id", "=", "role_assignments.role_id").
		Where("role_assignments.user_id", "=", userID).
		Where("roles.name", "=", roleName).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("expires_at").OrWhere("expires_at", ">", now)
		}).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("starts_at").OrWhere("starts_at", "<=", now)
		}).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
