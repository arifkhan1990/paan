package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/policies"
	"app/tests"
)

func membershipOfficerRole(t *testing.T, ctx context.Context) models.Role {
	t.Helper()

	return systemRole(t, ctx, "membership_officer")
}

func systemRole(t *testing.T, ctx context.Context, name string) models.Role {
	t.Helper()

	role, err := model.Query[models.Role]().WhereEq("name", name).Sole(ctx)
	if err != nil {
		t.Fatalf("seed the %s role: %v", name, err)
	}

	return role
}

// The case's owner may read it, a stranger may not, and only a membership
// officer may review it — never the applicant (PA-05).
func TestVerificationCasePoliciesSeparateOwnerAndReviewer(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	verificationCase := client.Create(factories.VerificationCase.For("user", owner))
	ctx := client.Context()

	if err := policies.ViewVerificationCase(&verificationCase)(ctx, &owner); err != nil {
		t.Errorf("owner may view their own case: %v", err)
	}
	if err := policies.ViewVerificationCase(&verificationCase)(ctx, &stranger); err == nil {
		t.Error("a stranger may not view someone else's case")
	}

	officer := client.Create(factories.User)
	client.Create(factories.RoleAssignment.For("user", officer).For("role", membershipOfficerRole(t, ctx)))

	if err := policies.ReviewVerificationCase(&verificationCase)(ctx, &officer); err != nil {
		t.Errorf("membership officer may review: %v", err)
	}
	if err := policies.ReviewVerificationCase(&verificationCase)(ctx, &stranger); err == nil {
		t.Error("a user without the role may not review")
	}
	if err := policies.ReviewVerificationCase(&verificationCase)(ctx, &owner); err == nil {
		t.Error("the applicant may not review their own case")
	}
}

// Submitting evidence requires owning the case and a verified email address;
// registration alone never grants verified status (PA-05).
func TestSubmittingAVerificationCaseNeedsOwnershipAndAVerifiedEmail(t *testing.T) {
	client := tests.New(t)

	verified := client.Create(factories.User)
	unverified := client.Create(factories.User.State(factories.Unverified))
	verificationCase := client.Create(factories.VerificationCase.For("user", verified))
	ctx := client.Context()

	if err := policies.SubmitVerificationCase(&verificationCase)(ctx, &verified); err != nil {
		t.Errorf("the verified owner may submit: %v", err)
	}
	if err := policies.SubmitVerificationCase(&verificationCase)(ctx, &unverified); err == nil {
		t.Error("an unverified email may not submit")
	}

	stranger := client.Create(factories.User)
	if err := policies.SubmitVerificationCase(&verificationCase)(ctx, &stranger); err == nil {
		t.Error("a stranger may not submit someone else's case")
	}
}

// A membership officer may view any membership, the member may view their
// own, and managing memberships needs the officer role (PA-05).
func TestMembershipPoliciesSeparateMemberAndOfficer(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	member := client.Create(factories.User)
	stranger := client.Create(factories.User)
	membership := client.Create(factories.Membership.For("user", member))
	ctx := client.Context()

	if err := policies.ViewMembership(&membership)(ctx, &member); err != nil {
		t.Errorf("the member may view their own membership: %v", err)
	}
	if err := policies.ViewMembership(&membership)(ctx, &stranger); err == nil {
		t.Error("a stranger may not view someone else's membership")
	}

	officer := client.Create(factories.User)
	client.Create(factories.RoleAssignment.For("user", officer).For("role", membershipOfficerRole(t, ctx)))

	if err := policies.ViewMembership(&membership)(ctx, &officer); err != nil {
		t.Errorf("membership officer may view any membership: %v", err)
	}
	if err := policies.ManageMembership(&membership)(ctx, &officer); err != nil {
		t.Errorf("membership officer may manage memberships: %v", err)
	}
	if err := policies.ManageMembership(&membership)(ctx, &stranger); err == nil {
		t.Error("a user without the role may not manage memberships")
	}
}

// An expired assignment grants nothing, no matter which role it names.
func TestAnExpiredRoleAssignmentGrantsNothing(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	user := client.Create(factories.User)
	ctx := client.Context()
	expired := time.Now().Add(-time.Hour)
	client.Create(factories.RoleAssignment.For("user", user).For("role", membershipOfficerRole(t, ctx)), func(a *models.RoleAssignment) {
		a.ExpiresAt = &expired
	})

	if err := policies.RequireRole("membership_officer")(ctx, &user); err == nil {
		t.Error("an expired assignment must not grant the role")
	}
}

// Only platform administrators manage role assignments; ordinary role
// holders cannot escalate themselves (RBAC).
func TestManagingRoleAssignmentsNeedsAnAdministratorRole(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	ctx := client.Context()

	owner := client.Create(factories.User)
	client.Create(factories.RoleAssignment.For("user", owner).For("role", systemRole(t, ctx, "platform_owner")))

	officer := client.Create(factories.User)
	client.Create(factories.RoleAssignment.For("user", officer).For("role", membershipOfficerRole(t, ctx)))

	ordinary := client.Create(factories.User)

	if err := policies.ManageRoleAssignments()(ctx, &owner); err != nil {
		t.Errorf("the platform owner may manage assignments: %v", err)
	}
	if err := policies.ManageRoleAssignments()(ctx, &officer); err == nil {
		t.Error("an ordinary officer may not manage assignments")
	}
	if err := policies.ManageRoleAssignments()(ctx, &ordinary); err == nil {
		t.Error("a user with no roles may not manage assignments")
	}
}
