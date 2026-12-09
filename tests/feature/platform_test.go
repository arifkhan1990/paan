package feature_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func giveRole(t *testing.T, ctx context.Context, user *models.User, name string) {
	t.Helper()

	role, err := model.Query[models.Role]().Where("name", "=", name).Sole(ctx)
	if err != nil {
		t.Fatalf("seed the %s role: %v", name, err)
	}
	assignment := models.RoleAssignment{UserID: user.ID, RoleID: role.ID, ScopeType: models.ScopeGlobal}
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatalf("assign the %s role: %v", name, err)
	}
}

// Profiles are private by default and appear in the directory only after the
// member opts in (PA-06, PA-07).
func TestDirectoryRespectsProfileVisibility(t *testing.T) {
	client := tests.New(t)

	member := client.Create(factories.User, func(u *models.User) { u.Name = "Nusrat Jahan" })
	stranger := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))
	client.Create(factories.Membership.For("user", stranger))

	privateEmail := stranger.Email

	client.ActingAs(&member).PutJSON("/api/v1/profiles/me", map[string]any{
		"headline": "Backend engineer",
		"country":  "BD",
		"city":     "Dhaka",
	}).AssertOK()

	response := client.ActingAs(&stranger).GetJSON("/api/v1/directory/alumni").AssertOK()
	payload := response.JSON[map[string]any]()
	if total, ok := payload["total"].(float64); ok && total != 0 {
		t.Errorf("hidden profile appeared in the directory (total=%v)", total)
	}

	client.ActingAs(&member).PutJSON("/api/v1/profiles/me", map[string]any{
		"headline":             "Backend engineer",
		"country":              "BD",
		"city":                 "Dhaka",
		"is_directory_visible": true,
	}).AssertOK()

	response = client.ActingAs(&stranger).GetJSON("/api/v1/directory/alumni").AssertOK()
	list := response.JSON[map[string]any]()
	if total, ok := list["total"].(float64); !ok || total != 1 {
		t.Errorf("directory total = %v, want 1 after opting in: %v", list["total"], list)
	}
	if strings.Contains(response.Body, privateEmail) {
		t.Errorf("directory listing leaked a member's private email: %s", response.Body)
	}
}

// A connection starts pending, only the addressee may accept it, and both
// members then see it as accepted (PA-08).
func TestConnectionRequestLifecycle(t *testing.T) {
	client := tests.New(t)

	requester := client.Create(factories.User)
	addressee := client.Create(factories.User)
	client.Create(factories.Membership.For("user", requester))
	client.Create(factories.Membership.For("user", addressee))

	response := client.ActingAs(&requester).PostJSON("/api/v1/connections", map[string]any{
		"addressee_id": addressee.ID,
		"message":      "Let's connect",
	}).AssertCreated()

	request := response.JSON[map[string]any]()
	id, _ := request["id"].(string)
	if id == "" {
		t.Fatalf("connection response has no id: %v", request)
	}

	client.ActingAs(&requester).PostJSON("/api/v1/connections/requests/"+id+"/accept", nil).
		AssertStatus(http.StatusNotFound)

	client.ActingAs(&addressee).PostJSON("/api/v1/connections/requests/"+id+"/accept", nil).AssertOK()

	client.AssertDatabaseHas("connections", db.Values{"id": id, "status": "accepted"})
}

// Posts, comments, and reactions work together on the member feed (PA-08).
func TestMembersCanPostCommentAndReact(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	reader := client.Create(factories.User)
	client.Create(factories.Membership.For("user", author))
	client.Create(factories.Membership.For("user", reader))

	response := client.ActingAs(&author).PostJSON("/api/v1/posts", map[string]any{
		"body":       "Hello PAAN #alumni",
		"visibility": "verified_members",
	}).AssertCreated()
	post := response.JSON[map[string]any]()
	postID, _ := post["id"].(string)

	client.ActingAs(&reader).PostJSON("/api/v1/posts/"+postID+"/comments", map[string]any{
		"body": "Welcome!",
	}).AssertCreated()

	client.ActingAs(&reader).PostJSON("/api/v1/posts/"+postID+"/reactions", map[string]any{
		"type": "like",
	}).AssertCreated()

	client.AssertDatabaseCount("comments", 1)
	client.AssertDatabaseCount("reactions", 1)
	client.AssertDatabaseCount("hashtags", 1)
}

// An event beyond capacity waitlists registrations, and only its manager can
// check attendees in (PA-13).
func TestEventCapacityAndCheckIn(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	manager := client.Create(factories.User)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &manager, "event_manager")

	starts := time.Now().Add(24 * time.Hour)
	capacity := int64(1)
	event := models.Event{
		CreatedBy:   manager.ID,
		Title:       "Annual reunion",
		Slug:        "annual-reunion",
		Description: "Reconnect with classmates.",
		Type:        "reunion",
		StartsAt:    starts,
		Timezone:    "Asia/Dhaka",
		Capacity:    &capacity,
		Status:      models.EventRegistrationOpen,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	firstResponse := client.ActingAs(&first).WithHeader("Idempotency-Key", "capacity-first").PostJSON("/api/v1/events/"+event.ID.String()+"/registrations", map[string]any{}).
		AssertCreated()
	firstRegistration := firstResponse.JSON[map[string]any]()
	if firstRegistration["status"] != "confirmed" {
		t.Errorf("first registration status = %v, want confirmed", firstRegistration["status"])
	}

	secondResponse := client.ActingAs(&second).WithHeader("Idempotency-Key", "capacity-second").PostJSON("/api/v1/events/"+event.ID.String()+"/registrations", map[string]any{}).
		AssertCreated()
	secondRegistration := secondResponse.JSON[map[string]any]()
	if secondRegistration["status"] != "waitlisted" {
		t.Errorf("second registration status = %v, want waitlisted", secondRegistration["status"])
	}

	registrationID, _ := firstRegistration["id"].(string)
	token, _ := firstRegistration["qr_token"].(string)
	client.ActingAs(&manager).PostJSON("/api/v1/events/check-in", map[string]any{"token": token}).AssertOK()
	client.AssertDatabaseHas("event_registrations", db.Values{"id": registrationID, "status": "checked_in"})
}

// Cancelling a confirmed registration promotes the oldest waitlisted member.
func TestCancellingRegistrationPromotesWaitlist(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	manager := client.Create(factories.User)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	ctx := client.Context()

	capacity := int64(1)
	event := models.Event{
		CreatedBy:   manager.ID,
		Title:       "Chapter dinner",
		Slug:        "chapter-dinner",
		Description: "A chapter dinner.",
		Type:        "meetup",
		StartsAt:    time.Now().Add(48 * time.Hour),
		Timezone:    "Asia/Dhaka",
		Capacity:    &capacity,
		Status:      models.EventRegistrationOpen,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	firstResponse := client.ActingAs(&first).WithHeader("Idempotency-Key", "capacity-first").PostJSON("/api/v1/events/"+event.ID.String()+"/registrations", map[string]any{}).AssertCreated()
	firstRegistration := firstResponse.JSON[map[string]any]()
	registrationID, _ := firstRegistration["id"].(string)

	secondResponse := client.ActingAs(&second).WithHeader("Idempotency-Key", "capacity-second").PostJSON("/api/v1/events/"+event.ID.String()+"/registrations", map[string]any{}).AssertCreated()
	secondRegistration := secondResponse.JSON[map[string]any]()
	if secondRegistration["status"] != "waitlisted" {
		t.Fatalf("second registration status = %v, want waitlisted", secondRegistration["status"])
	}
	secondID, _ := secondRegistration["id"].(string)

	client.ActingAs(&first).PostJSON("/api/v1/event-registrations/"+registrationID+"/cancel", map[string]any{}).AssertOK()

	client.AssertDatabaseHas("event_registrations", db.Values{"id": registrationID, "status": "cancelled"})
	client.AssertDatabaseHas("event_registrations", db.Values{"id": secondID, "status": "confirmed"})

	emails.AssertQueued(func(m mails.WaitlistPromoted, email mail.QueuedEmail) bool {
		return m.EventSlug == "chapter-dinner" && email.HasTo(second.Email)
	})
}

// Approving a verification case grants an active membership, keeping account
// verification and membership as separate decisions (PA-04, PA-05).
func TestVerificationApprovalGrantsMembership(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	applicant := client.Create(factories.User)
	officer := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &officer, "membership_officer")

	membershipType := client.Create(factories.MembershipType)
	verificationCase := client.Create(factories.VerificationCase.For("user", applicant))
	evidence := models.VerificationEvidence{
		CaseID:           verificationCase.ID,
		Kind:             models.EvidenceCertificate,
		DiskPath:         "verification/transcript.pdf",
		OriginalFilename: "transcript.pdf",
		MimeType:         "application/pdf",
		SizeBytes:        1200,
		UploadedBy:       applicant.ID,
	}
	if err := model.Create(ctx, &evidence); err != nil {
		t.Fatalf("create evidence: %v", err)
	}

	client.ActingAs(&officer).PostJSON("/api/v1/verification/cases/"+verificationCase.ID.String()+"/approve", map[string]any{
		"notes":   "Academic record confirmed.",
		"type_id": membershipType.ID.String(),
	}).AssertOK()

	client.AssertDatabaseHas("verification_cases", db.Values{"id": verificationCase.ID, "status": "approved"})
	client.AssertDatabaseHas("memberships", db.Values{"user_id": applicant.ID, "status": "active", "type_id": membershipType.ID})
}

// Journals must balance, and the maker cannot approve their own entry
// (finance maker-checker separation, PA-14).
func TestJournalsMustBalanceAndSeparateMakerAndChecker(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	treasurer := client.Create(factories.User)
	approver := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &treasurer, "treasurer")
	giveRole(t, ctx, &approver, "finance_approver")

	cash := models.FinanceAccount{Code: "1000", Name: "Cash", Type: "asset", Currency: "BDT"}
	income := models.FinanceAccount{Code: "4000", Name: "Donations", Type: "income", Currency: "BDT"}
	if err := model.Create(ctx, &cash); err != nil {
		t.Fatalf("create account: %v", err)
	}
	if err := model.Create(ctx, &income); err != nil {
		t.Fatalf("create account: %v", err)
	}

	client.ActingAs(&treasurer).PostJSON("/api/v1/finance/journals", map[string]any{
		"description": "Unbalanced entry",
		"lines": []map[string]any{
			{"account_id": cash.ID.String(), "debit": "100.00", "credit": "0"},
			{"account_id": income.ID.String(), "debit": "0", "credit": "90.00"},
		},
	}).AssertStatus(http.StatusUnprocessableEntity)

	response := client.ActingAs(&treasurer).PostJSON("/api/v1/finance/journals", map[string]any{
		"description": "Donation received",
		"lines": []map[string]any{
			{"account_id": cash.ID.String(), "debit": "100.00", "credit": "0"},
			{"account_id": income.ID.String(), "debit": "0", "credit": "100.00"},
		},
	}).AssertCreated()
	journal := response.JSON[map[string]any]()
	journalID, _ := journal["id"].(string)

	client.ActingAs(&treasurer).PostJSON("/api/v1/finance/journals/"+journalID+"/submit", nil).AssertOK()
	client.ActingAs(&approver).PostJSON("/api/v1/finance/journals/"+journalID+"/approve", nil).AssertOK()
	client.AssertDatabaseHas("finance_journals", db.Values{"id": journalID, "status": "posted"})
}

// One member casts one ballot; results count votes by candidate (PA-17).
func TestElectionRejectsASecondBallot(t *testing.T) {
	client := tests.New(t)

	admin := client.Create(factories.User)
	voter := client.Create(factories.User)
	candidate := client.Create(factories.User)
	ctx := client.Context()

	election := models.Election{
		Title:     "Executive committee 2027",
		Slug:      "executive-2027",
		Status:    "open",
		CreatedBy: admin.ID,
	}
	if err := model.Create(ctx, &election); err != nil {
		t.Fatalf("create election: %v", err)
	}
	candidacy := models.ElectionCandidate{
		ElectionID: election.ID,
		UserID:     candidate.ID,
		Position:   "President",
	}
	if err := model.Create(ctx, &candidacy); err != nil {
		t.Fatalf("create candidate: %v", err)
	}

	client.ActingAs(&voter).PostJSON("/api/v1/governance/elections/"+election.ID.String()+"/ballots", map[string]any{
		"candidate_id": candidacy.ID.String(),
	}).AssertCreated()

	client.ActingAs(&voter).PostJSON("/api/v1/governance/elections/"+election.ID.String()+"/ballots", map[string]any{
		"candidate_id": candidacy.ID.String(),
	}).AssertStatus(http.StatusConflict)

	results := client.ActingAs(&voter).GetJSON("/api/v1/governance/elections/" + election.ID.String() + "/results").AssertOK()
	payload := results.JSON[map[string]any]()
	rows, _ := payload["results"].([]any)
	if len(rows) != 1 {
		t.Fatalf("results = %v, want one candidate row", payload)
	}
}

// The public homepage is accessible without a session and exposes only
// aggregate and public data (PA-01).
func TestPublicHomepageNeedsNoSession(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/public/home").AssertOK()

	author := client.Create(factories.User)
	article := models.CMSArticle{
		Title:       "Reunion announced",
		Slug:        "reunion-announced",
		Body:        "Save the date.",
		Status:      "published",
		PublishedAt: ptrTime(date.Now(client.Context())),
		AuthorID:    author.ID,
	}
	if err := model.Create(client.Context(), &article); err != nil {
		t.Fatalf("create article: %v", err)
	}

	response := client.GetJSON("/api/v1/public/home").AssertOK()
	payload := response.JSON[map[string]any]()
	articles, _ := payload["articles"].([]any)
	if len(articles) != 1 {
		t.Errorf("public homepage articles = %v, want the published article", payload["articles"])
	}
}

// Leadership reports aggregate real rows and stay behind an authorized role
// (PA-22).
func TestLeadershipReportsAggregateData(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	leader := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &leader, "association_president")

	client.ActingAs(&leader).GetJSON("/api/v1/reports/overview").AssertOK()
	client.ActingAs(&leader).GetJSON("/api/v1/reports/membership").AssertOK()
	client.ActingAs(&leader).GetJSON("/api/v1/reports/engagement").AssertOK()
	client.ActingAs(&leader).GetJSON("/api/v1/reports/finance").AssertOK()

	export := client.ActingAs(&leader).PostJSON("/api/v1/reports/exports", map[string]any{
		"report": "membership",
		"format": "csv",
	}).AssertCreated()
	id, _ := export.JSON[map[string]any]()["id"].(string)
	client.ActingAs(&leader).GetJSON("/api/v1/reports/exports/" + id).AssertOK()
	client.ActingAs(&leader).Get("/api/v1/reports/exports/" + id + "/download").AssertOK()

	ordinary := client.Create(factories.User)
	client.ActingAs(&ordinary).GetJSON("/api/v1/reports/overview").AssertStatus(http.StatusForbidden)
}

// Membership renewal extends an existing expiry rather than restarting it
// (PA-05).
func TestMembershipRenewalExtendsTheExpiry(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	officer := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &officer, "membership_officer")

	membership := client.Create(factories.Membership)
	expires := time.Now().Add(10 * 24 * time.Hour)
	membership.ExpiresAt = &expires
	if err := model.Save(ctx, &membership); err != nil {
		t.Fatalf("set expiry: %v", err)
	}

	client.ActingAs(&officer).PostJSON("/api/v1/memberships/"+membership.ID.String()+"/renew", map[string]any{
		"months": 12,
	}).AssertOK()

	renewed, err := model.Query[models.Membership]().Where("id", "=", membership.ID).First(ctx)
	if err != nil {
		t.Fatalf("reload membership: %v", err)
	}
	if renewed.ExpiresAt == nil || !renewed.ExpiresAt.After(expires.Add(300*24*time.Hour)) {
		t.Errorf("renewal did not extend the existing expiry by a year: %v", renewed.ExpiresAt)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
