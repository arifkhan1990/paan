package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// The member sees their own membership; officers see any.
func ViewMembership(m *models.Membership) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if m.UserID == user.ID {
			return nil
		}

		return RequireRole("membership_officer")(ctx, user)
	}
}

// Managing memberships (status changes, suspension, reinstatement) belongs to
// the membership officer role.
func ManageMembership(_ *models.Membership) auth.Ability[models.User] {
	return RequireRole("membership_officer")
}

// ActiveMember is the portal gate: a user reaches member-only features only
// with a currently active membership. Registration and email verification
// never create that membership on their own (PA-02-001, PA-05-001/006).
func ActiveMember() auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		now := date.Now(ctx)

		active, err := db.Table("memberships").
			Where("user_id", "=", user.ID).
			Where("status", "=", string(models.MembershipActive)).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereNull("expires_at").OrWhere("expires_at", ">", now)
			}).
			Count(ctx)
		if err != nil {
			return err
		}
		if active > 0 {
			return nil
		}

		suspended, err := db.Table("memberships").
			Where("user_id", "=", user.ID).
			Where("status", "=", string(models.MembershipSuspended)).
			Count(ctx)
		if err != nil {
			return err
		}
		if suspended > 0 {
			return auth.Deny("MEMBERSHIP_NOT_ACTIVE")
		}

		return auth.Deny("MEMBERSHIP_VERIFICATION_REQUIRED")
	}
}
