package policies

import (
	"go.laravel.com/auth"

	"app/models"
)

// Granting or revoking roles is limited to the platform's administrators,
// never to the holders of ordinary roles.
func ManageRoleAssignments() auth.Ability[models.User] {
	return RequireAnyRole("platform_owner", "super_administrator")
}
