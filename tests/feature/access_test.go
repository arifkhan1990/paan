package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

// The member portal and member-only APIs are closed to unverified accounts
// and to accounts that have not completed alumni verification (PA-02-002,
// PA-05-006, PA-07-003).
func TestPortalRequiresAVerifiedActiveMember(t *testing.T) {
	client := tests.New(t)

	unverified := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&unverified).Get("/dashboard").
		AssertRedirectContains("/verification")
	client.ActingAs(&unverified).GetJSON("/api/v1/directory/alumni").AssertForbidden()

	registered := client.Create(factories.User)

	client.ActingAs(&registered).Get("/dashboard").AssertRedirect("/")
	client.ActingAs(&registered).GetJSON("/api/v1/directory/alumni").AssertForbidden()

	member := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))

	client.ActingAs(&member).Get("/dashboard").AssertOK()
	client.ActingAs(&member).GetJSON("/api/v1/directory/alumni").AssertOK()
}
