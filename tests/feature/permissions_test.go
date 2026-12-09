package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
)

// Permissions come from role assignments and the seeded matrix, never from
// hardcoded role checks in handlers (access-control.md §2/§3.2).
func TestRequirePermissionReadsTheSeededMatrix(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	user := client.Create(factories.User)
	giveRole(t, client.Context(), &user, "treasurer")

	if err := policies.RequirePermission("finance.journal.create")(client.Context(), &user); err != nil {
		t.Fatalf("treasurer should be able to create journals: %v", err)
	}
	if err := policies.RequirePermission("role.manage")(client.Context(), &user); err == nil {
		t.Fatal("treasurer unexpectedly holds role.manage")
	}

	outsider := client.Create(factories.User)
	if err := policies.RequirePermission("finance.journal.create")(client.Context(), &outsider); err == nil {
		t.Fatal("a user without roles received a privileged permission")
	}
}

// An expired assignment grants nothing even though the row still exists.
func TestRequirePermissionHonoursAssignmentExpiry(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	user := client.Create(factories.User)
	giveRole(t, client.Context(), &user, "auditor")

	assignment, err := model.Query[models.RoleAssignment]().
		Where("user_id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	assignment.ExpiresAt = &past
	if err := model.Save(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}

	if err := policies.RequirePermission("audit.view")(client.Context(), &user); err == nil {
		t.Fatal("expired role assignment still granted audit.view")
	}
}
