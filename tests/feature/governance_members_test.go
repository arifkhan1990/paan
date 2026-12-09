package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// The committee roster is public but limited to the committee's appointment
// fields; a signed-in member is not required (openapi committeeMemberIndex).
func TestPublicCommitteeMemberIndex(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Nusrat Jahan" })
	committee := models.Committee{Name: "Membership Committee", Slug: "membership-committee", IsActive: true}
	if err := model.Create(client.Context(), &committee); err != nil {
		t.Fatal(err)
	}
	member := models.CommitteeMember{CommitteeID: committee.ID, UserID: user.ID, Position: "Chair"}
	if err := model.Create(client.Context(), &member); err != nil {
		t.Fatal(err)
	}

	others := models.Committee{Name: "Finance Committee", Slug: "finance-committee"}
	if err := model.Create(client.Context(), &others); err != nil {
		t.Fatal(err)
	}

	list := client.GetJSON("/api/v1/governance/committees/" + committee.ID.String() + "/members").AssertOK().JSON[[]map[string]any]()
	if len(list) != 1 || list[0]["position"] != "Chair" {
		t.Fatalf("unexpected roster: %v", list)
	}
	empty := client.GetJSON("/api/v1/governance/committees/" + others.ID.String() + "/members").AssertOK().JSON[[]map[string]any]()
	if len(empty) != 0 {
		t.Fatalf("roster leaked across committees: %v", empty)
	}
	client.GetJSON("/api/v1/governance/committees/no-such-committee/members").AssertNotFound()
}
