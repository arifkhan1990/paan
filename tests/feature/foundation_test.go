package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

// An academic record persists with its database-level defaults, and its
// primary key is generated as a UUID when the model leaves it zero (PA-02).
func TestAcademicRecordPersistsWithItsDefaults(t *testing.T) {
	client := tests.New(t)

	record := client.Create(factories.AcademicRecord)

	if record.ID == (uuid.UUID{}) {
		t.Error("academic record ID was not generated")
	}

	client.AssertModelExists(&record)
	client.AssertDatabaseHas("academic_records", db.Values{"id": record.ID, "status": "enrolled"})
}

// Departments are rows, so each one gets its own identity and a new department
// never collides with an earlier one (PA-02).
func TestDepartmentsAreDatabaseRowsNotEnums(t *testing.T) {
	client := tests.New(t)

	first := client.Create(factories.Department)
	second := client.Create(factories.Department)

	if first.ID == second.ID {
		t.Error("two departments must have distinct IDs")
	}

	client.AssertDatabaseCount("departments", 2)
}

// A role assignment links one user to one role inside a scope, with the
// database defaulting the scope to global (scoped RBAC).
func TestRoleAssignmentLinksUserAndRoleInAScope(t *testing.T) {
	client := tests.New(t)

	user := client.Create(factories.User)
	role := client.Create(factories.Role)
	assignment := client.Create(factories.RoleAssignment.For("user", user).For("role", role))

	client.AssertModelExists(&assignment)
	client.AssertDatabaseHas("role_assignments", db.Values{
		"id":         assignment.ID,
		"user_id":    user.ID,
		"role_id":    role.ID,
		"scope_type": "global",
	})
}

// A verification case belongs to a user and starts in draft; nothing about
// registration implies verified status (PA-05).
func TestVerificationCaseStartsInDraft(t *testing.T) {
	client := tests.New(t)

	verificationCase := client.Create(factories.VerificationCase)

	client.AssertDatabaseHas("verification_cases", db.Values{
		"id":     verificationCase.ID,
		"status": "draft",
	})
}

// The roles seeder loads every baseline system role (section 4.1) and stays
// idempotent when it runs again (RBAC).
func TestRolesSeederSeedsSystemRolesIdempotently(t *testing.T) {
	client := tests.New(t)

	client.Seed("roles")
	client.Seed("roles")

	client.AssertDatabaseCount("roles", 20)
	client.AssertDatabaseHas("roles", db.Values{"name": "platform_owner", "is_system": true})
	client.AssertDatabaseHas("roles", db.Values{"name": "membership_officer", "is_system": true})
	client.AssertDatabaseHas("roles", db.Values{"name": "public_visitor", "is_system": true})
}

// A membership joins a user to a membership type and defaults to active,
// separately from the verification case that granted it (PA-05).
func TestMembershipJoinsUserAndTypeAndDefaultsActive(t *testing.T) {
	client := tests.New(t)

	membership := client.Create(factories.Membership)

	client.AssertModelExists(&membership)
	client.AssertDatabaseHas("memberships", db.Values{
		"id":     membership.ID,
		"status": "active",
	})
}
