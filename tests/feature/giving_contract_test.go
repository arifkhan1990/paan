package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const givingPaidAt = "2026-12-01T10:00:00Z"

func givingDecimal(t *testing.T, value string) numeric.Decimal {
	t.Helper()
	decimal, err := numeric.Parse(value)
	if err != nil {
		t.Fatalf("parse %s: %v", value, err)
	}

	return decimal
}

func givingAssertDecimal(t *testing.T, got any, want string) {
	t.Helper()
	parsed, err := numeric.Parse(fmt.Sprint(got))
	if err != nil {
		t.Fatalf("parse amount %v: %v", got, err)
	}
	if parsed.Cmp(givingDecimal(t, want)) != 0 {
		t.Fatalf("amount = %v, want %s", got, want)
	}
}

func givingAssertAmount(t *testing.T, got any, want string) {
	t.Helper()
	amount, ok := got.(map[string]any)
	if !ok {
		t.Fatalf("amount is not an object: %v", got)
	}
	givingAssertDecimal(t, amount["amount"], want)
}

func givingClient(t *testing.T) (*laraveltest.Client, *models.User) {
	t.Helper()
	client := tests.New(t)
	client.Seed("roles")
	user := client.Create(factories.User)
	giveRole(t, client.Context(), &user, "treasurer")

	return client.ActingAs(&user), &user
}

func givingCampaign(t *testing.T, client *laraveltest.Client, owner int64, slug string) models.DonationCampaign {
	t.Helper()
	campaign := models.DonationCampaign{
		Title:       "Building fund",
		Slug:        slug,
		Description: "A campaign for the contract tests.",
		GoalAmount:  givingDecimal(t, "1000.00"),
		Currency:    "BDT",
		Status:      "active",
		CreatedBy:   owner,
	}
	if err := model.Create(client.Context(), &campaign); err != nil {
		t.Fatalf("create campaign: %v", err)
	}

	return campaign
}

func givingScholarship(t *testing.T, client *laraveltest.Client, owner int64, slug string) models.Scholarship {
	t.Helper()
	programme := models.Scholarship{
		Title:       "Merit scholarship",
		Slug:        slug,
		Description: "A programme for the contract tests.",
		Amount:      givingDecimal(t, "500.00"),
		Status:      "open",
		CreatedBy:   owner,
	}
	if err := model.Create(client.Context(), &programme); err != nil {
		t.Fatalf("create scholarship: %v", err)
	}

	return programme
}

// A pledge can be made and fulfilled; replaying the same idempotency key
// returns the original response without a second fulfilment (pledgeFulfil).
func TestPledgeLifecycleAndFulfilmentReplay(t *testing.T) {
	client, user := givingClient(t)
	campaign := givingCampaign(t, client, user.ID, "pledge-lifecycle-campaign")

	created := client.PostJSON("/api/v1/fundraising/pledges", map[string]any{
		"campaign_id": campaign.ID.String(),
		"amount":      map[string]any{"amount": "100.00", "currency": "BDT"},
		"schedule":    "monthly",
	}).AssertStatus(http.StatusCreated).JSON[map[string]any]()
	pledgeID, _ := created["id"].(string)
	if pledgeID == "" {
		t.Fatalf("pledge was not created: %v", created)
	}

	fulfilPath := "/api/v1/fundraising/pledges/" + pledgeID + "/fulfil"
	fulfilment := []byte(`{"amount":{"amount":"100.00","currency":"BDT"},"paid_at":"` + givingPaidAt + `","method":"bank_transfer"}`)
	keyed := client.WithHeader("Accept", "application/json").WithHeader("Idempotency-Key", "pledge-fulfil-once")
	fulfilled := keyed.PostBody(fulfilPath, "application/json", fulfilment).AssertOK().JSON[map[string]any]()
	if fulfilled["status"] != "fulfilled" {
		t.Fatalf("pledge status after fulfilment: %v", fulfilled["status"])
	}
	givingAssertAmount(t, fulfilled["fulfilled_amount"], "100.00")

	replay := keyed.PostBody(fulfilPath, "application/json", fulfilment).AssertOK().JSON[map[string]any]()
	givingAssertAmount(t, replay["fulfilled_amount"], "100.00")
	if replay["status"] != "fulfilled" {
		t.Fatalf("replay changed the pledge: %v", replay)
	}

	client.WithHeader("Accept", "application/json").WithHeader("Idempotency-Key", "pledge-fulfil-twice").
		PostBody(fulfilPath, "application/json", fulfilment).
		AssertStatus(http.StatusConflict)

	shown := client.GetJSON("/api/v1/fundraising/pledges/" + pledgeID).AssertOK().JSON[map[string]any]()
	if shown["status"] != "fulfilled" {
		t.Fatalf("show after fulfilment: %v", shown["status"])
	}
}

// Awards list, disbursement, and repeated disbursement with a replayed key.
func TestScholarshipAwardListAndDisburse(t *testing.T) {
	client, user := givingClient(t)
	programme := givingScholarship(t, client, user.ID, "award-disburse-programme")
	application := models.ScholarshipApplication{
		ScholarshipID: programme.ID,
		ApplicantID:   user.ID,
		Statement:     "Application for the award disbursement contract test.",
		Status:        "awarded",
	}
	if err := model.Create(client.Context(), &application); err != nil {
		t.Fatalf("create application: %v", err)
	}
	award := models.ScholarshipAward{
		ApplicationID: application.ID,
		ProgrammeID:   programme.ID,
		RecipientID:   user.ID,
		Amount:        models.Money{Amount: givingDecimal(t, "500.00"), Currency: "BDT"},
		Status:        "awarded",
		AwardedAt:     time.Now().UTC(),
	}
	if err := model.Create(client.Context(), &award); err != nil {
		t.Fatalf("create award: %v", err)
	}

	listed := client.GetJSON("/api/v1/scholarships/awards").AssertOK().JSON[[]map[string]any]()
	if len(listed) == 0 {
		t.Fatal("award index returned no awards")
	}

	path := "/api/v1/scholarships/awards/" + award.ID.String() + "/disburse"
	disbursement := []byte(`{"amount":{"amount":"500.00","currency":"BDT"},"paid_at":"` + givingPaidAt + `","method":"bank_transfer"}`)
	keyed := client.WithHeader("Accept", "application/json").WithHeader("Idempotency-Key", "award-disburse-once")
	disbursed := keyed.PostBody(path, "application/json", disbursement).AssertOK().JSON[map[string]any]()
	if disbursed["status"] != "disbursed" {
		t.Fatalf("award status after disbursement: %v", disbursed["status"])
	}

	replay := keyed.PostBody(path, "application/json", disbursement).AssertOK().JSON[map[string]any]()
	if replay["status"] != "disbursed" {
		t.Fatalf("replay changed the award: %v", replay)
	}
	givingAssertAmount(t, replay["disbursed_amount"], "500.00")

	count, err := model.Query[models.PaymentWebhookEvent]().Count(client.Context())
	if err != nil || count != 0 {
		t.Fatalf("unexpected webhook events: count=%d err=%v", count, err)
	}
}

// Global applications take programme_id from the body and are visible on
// the collection and show endpoints (scholarshipApplicationIndex/Store/Show).
func TestGlobalScholarshipApplicationStoreListShow(t *testing.T) {
	client, user := givingClient(t)
	programme := givingScholarship(t, client, user.ID, "global-application-programme")

	statement := strings.Repeat("I meet the eligibility requirements. ", 5)
	created := client.PostJSON("/api/v1/scholarships/applications", map[string]any{
		"programme_id": programme.ID.String(),
		"statement":    statement,
		"cgpa":         3.75,
		"declaration":  map[string]any{"truthful": true},
	}).AssertStatus(http.StatusCreated).JSON[map[string]any]()
	applicationID, _ := created["id"].(string)
	if created["programme_id"] != programme.ID.String() || applicationID == "" {
		t.Fatalf("application was not created: %v", created)
	}
	if created["status"] != "submitted" {
		t.Fatalf("initial application status: %v", created["status"])
	}

	indexed := client.GetJSON("/api/v1/scholarships/applications").AssertOK().JSON[map[string]any]()
	data, _ := indexed["data"].([]any)
	if len(data) == 0 {
		t.Fatalf("application index is empty: %v", indexed)
	}
	first, _ := data[0].(map[string]any)
	if first["id"] != applicationID || first["programme_id"] != programme.ID.String() {
		t.Fatalf("application index payload: %v", first)
	}

	shown := client.GetJSON("/api/v1/scholarships/applications/" + applicationID).AssertOK().JSON[map[string]any]()
	if shown["id"] != applicationID || shown["status"] != "submitted" {
		t.Fatalf("application show payload: %v", shown)
	}
}

// The PATCH routes registered in routes/giving.go update the existing
// campaign and programme records (fundraisingCampaignUpdate,
// scholarshipProgrammeUpdate).
func TestGivingPatchCampaignAndProgramme(t *testing.T) {
	client, user := givingClient(t)
	campaign := givingCampaign(t, client, user.ID, "patch-campaign")
	programme := givingScholarship(t, client, user.ID, "patch-programme")

	updatedCampaign := client.PatchJSON("/api/v1/fundraising/campaigns/"+campaign.ID.String(), map[string]any{
		"title":       "Revised campaign",
		"description": "Updated description.",
		"goal_amount": "2500.00",
		"currency":    "BDT",
	}).AssertOK().JSON[map[string]any]()
	if updatedCampaign["title"] != "Revised campaign" {
		t.Fatalf("campaign was not updated: %v", updatedCampaign)
	}
	givingAssertDecimal(t, updatedCampaign["goal_amount"], "2500.00")

	updatedProgramme := client.PatchJSON("/api/v1/scholarships/programmes/"+programme.ID.String(), map[string]any{
		"title":       "Revised programme",
		"description": "Updated description.",
		"amount":      "750.00",
		"deadline":    "2027-01-31",
	}).AssertOK().JSON[map[string]any]()
	if updatedProgramme["title"] != "Revised programme" {
		t.Fatalf("programme was not updated: %v", updatedProgramme)
	}
	givingAssertDecimal(t, updatedProgramme["amount"], "750.00")
}

// Verified webhooks are replay-safe by (provider, provider_event_id); an
// invalid signature is refused before any business field is read.
func TestWebhookSignatureAndReplay(t *testing.T) {
	t.Setenv("PAAN_WEBHOOK_SECRET_STRIPE", "test-only-webhook-secret")
	client, user := givingClient(t)
	campaign := givingCampaign(t, client, user.ID, "webhook-campaign")

	payload := map[string]any{
		"event_id":    "evt_giving_contract_1",
		"campaign_id": campaign.ID.String(),
		"amount":      "50.00",
		"currency":    "BDT",
		"donor_id":    user.ID,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte("test-only-webhook-secret"))
	mac.Write(body)
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	path := "/api/v1/donations/webhooks/stripe"
	signed := client.WithHeader("Accept", "application/json")
	invalid := signed.WithHeader("X-Signature", "sha256="+strings.Repeat("0", 64)).
		PostBody(path, "application/json", body)
	invalid.AssertStatus(http.StatusUnauthorized)

	first := signed.WithHeader("X-Signature", signature).
		PostBody(path, "application/json", body).AssertOK().JSON[map[string]any]()
	if first["data"].(map[string]any)["duplicate"] != false {
		t.Fatalf("first webhook was treated as a replay: %v", first)
	}
	replay := signed.WithHeader("X-Signature", signature).
		PostBody(path, "application/json", body).AssertOK().JSON[map[string]any]()
	if replay["data"].(map[string]any)["duplicate"] != true {
		t.Fatalf("replayed webhook was processed twice: %v", replay)
	}

	donations, err := model.Query[models.Donation]().
		Where("provider_reference", "=", "evt_giving_contract_1").
		Count(client.Context())
	if err != nil || donations != 1 {
		t.Fatalf("webhook produced %d donations (err %v), want 1", donations, err)
	}
	events, err := model.Query[models.PaymentWebhookEvent]().
		Where("provider", "=", "stripe").
		Where("provider_event_id", "=", "evt_giving_contract_1").
		Count(client.Context())
	if err != nil || events != 1 {
		t.Fatalf("webhook stored %d events (err %v), want 1", events, err)
	}
}
