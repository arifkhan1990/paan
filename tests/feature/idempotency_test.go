package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func openEvent(t *testing.T, client *laraveltest.Client, slug string) models.Event {
	t.Helper()

	manager := client.Create(factories.User)
	capacity := int64(10)
	event := models.Event{
		CreatedBy:   manager.ID,
		Title:       "Idempotency workshop",
		Slug:        slug,
		Description: "A workshop used to verify replay protection.",
		Type:        "meetup",
		StartsAt:    time.Now().Add(48 * time.Hour),
		Timezone:    "Asia/Dhaka",
		Capacity:    &capacity,
		Status:      models.EventRegistrationOpen,
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	return event
}

// Privileged operations refuse to run without a key and answer repeats from
// the stored response (05-api/api-conventions.md §4).
func TestIdempotencyRequiresAKeyAndReplaysResponses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	event := openEvent(t, client, "idempotent-workshop")
	path := "/api/v1/events/" + event.ID.String() + "/registrations"

	missing := client.ActingAs(&user).PostJSON(path, map[string]any{}).AssertStatus(422).JSON[map[string]any]()
	if missing["error"].(map[string]any)["details"].(map[string]any)["errors"] == nil {
		t.Fatalf("missing key did not name the field: %v", missing)
	}

	keyed := client.ActingAs(&user).WithHeader("Idempotency-Key", "workshop-seat")
	first := keyed.PostJSON(path, map[string]any{}).AssertCreated().JSON[map[string]any]()
	replay := keyed.PostJSON(path, map[string]any{}).AssertCreated().JSON[map[string]any]()

	firstID, _ := first["id"].(string)
	replayID, _ := replay["id"].(string)
	if firstID == "" || firstID != replayID {
		t.Fatalf("replay did not return the original registration: %q vs %q", firstID, replayID)
	}
}

// Reusing a key for a different payload is a conflict, not a new effect.
func TestIdempotencyKeyReuseWithAnotherBodyIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	event := openEvent(t, client, "idempotent-reuse")
	path := "/api/v1/events/" + event.ID.String() + "/registrations"

	keyed := client.ActingAs(&user).WithHeader("Idempotency-Key", "one-key")
	keyed.PostJSON(path, map[string]any{}).AssertCreated()
	reused := keyed.PostJSON(path, map[string]any{"note": "different payload"}).AssertStatus(409).JSON[map[string]any]()
	if reused["error"].(map[string]any)["code"] != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("wrong error code: %v", reused)
	}
}
