package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// The case's owner may read it; reviewers need the verification role.
func ViewVerificationCase(c *models.VerificationCase) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if c.UserID == user.ID {
			return nil
		}

		return RequireRole("membership_officer")(ctx, user)
	}
}

// Only the owner submits their own evidence, and only with a verified email
// address (registration alone never grants verified status).
func SubmitVerificationCase(c *models.VerificationCase) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if c.UserID != user.ID {
			return auth.Deny("You can only submit your own verification case.")
		}

		return auth.Allow(user.EmailVerifiedAt != nil)
	}
}

// Reviewing a case is a membership officer's job, never the applicant's.
func ReviewVerificationCase(c *models.VerificationCase) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if c.UserID == user.ID {
			return auth.Deny("You cannot review your own verification case.")
		}

		return RequireRole("membership_officer")(ctx, user)
	}
}
