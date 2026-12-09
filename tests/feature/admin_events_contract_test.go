package feature_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// PATCH /events/{event} is the contract verb for eventUpdate (openapi ~3909);
// the managing creator can rename the event through it.
func TestPatchEventUpdatesEvent(t *testing.T) {
	client := tests.New(t)

	creator := client.Create(factories.User)
	ctx := client.Context()
	event := models.Event{
		CreatedBy:   creator.ID,
		Title:       "Old title",
		Slug:        "patch-event-old",
		Description: "Original description.",
		Type:        "meetup",
		StartsAt:    time.Now().Add(72 * time.Hour),
		Timezone:    "Asia/Dhaka",
		Status:      models.EventDraft,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	response := client.ActingAs(&creator).PatchJSON("/api/v1/events/"+event.ID.String(), map[string]any{
		"title":       "Updated reunion",
		"description": "Updated description.",
		"type":        "reunion",
		"starts_at":   time.Now().Add(96 * time.Hour).UTC().Format(time.RFC3339),
		"timezone":    "Asia/Dhaka",
		"venue":       "Dhaka Club",
	}).AssertOK()

	payload := response.JSON[map[string]any]()
	if payload["title"] != "Updated reunion" {
		t.Errorf("patched title = %v, want Updated reunion", payload["title"])
	}
	client.AssertDatabaseHas("events", db.Values{"id": event.ID, "title": "Updated reunion", "type": "reunion"})
}

// GET /events/{event}/ticket-types lists the event's ticket types
// (openapi eventTicketTypeIndex); POST alone left the list unreachable.
func TestEventTicketTypeIndexListsTicketTypes(t *testing.T) {
	client := tests.New(t)

	owner := client.Create(factories.User)
	ctx := client.Context()
	event := models.Event{
		CreatedBy:   owner.ID,
		Title:       "Ticketed dinner",
		Slug:        "ticketed-dinner",
		Description: "A dinner with paid tickets.",
		Type:        "meetup",
		StartsAt:    time.Now().Add(72 * time.Hour),
		Timezone:    "Asia/Dhaka",
		Status:      models.EventPublished,
	}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	quantity := int64(100)
	for _, priced := range []struct{ name, price string }{{"General", "500.00"}, {"Student", "200.00"}} {
		price, err := numeric.Parse(priced.price)
		if err != nil {
			t.Fatalf("parse price: %v", err)
		}
		ticket := models.EventTicketType{
			EventID:  event.ID,
			Name:     priced.name,
			Price:    price,
			Currency: "BDT",
			Quantity: &quantity,
		}
		if err := model.Create(ctx, &ticket); err != nil {
			t.Fatalf("create ticket type: %v", err)
		}
	}

	attendee := client.Create(factories.User)
	response := client.ActingAs(&attendee).GetJSON("/api/v1/events/" + event.ID.String() + "/ticket-types").AssertOK()
	rows := response.JSON[[]any]()
	if len(rows) != 2 {
		t.Fatalf("ticket types = %v, want the two created ticket types", response.Body)
	}
	first, _ := rows[0].(map[string]any)
	if first["name"] != "General" || first["event_id"] != event.ID.String() {
		t.Errorf("first ticket type = %v, want General for this event", first)
	}
}

// POST /admin/users invites an account (201, 409 on a duplicate address) and
// PATCH /admin/users/{user} updates its contact data (openapi adminUserStore,
// adminUserUpdate).
func TestAdminUserCreateAndUpdate(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	admin := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &admin, "super_administrator")

	response := client.ActingAs(&admin).PostJSON("/api/v1/admin/users", map[string]any{
		"name":   "Invited Member",
		"email":  "invited@example.com",
		"status": "invited",
	}).AssertCreated()
	payload := response.JSON[map[string]any]()
	if payload["email"] != "invited@example.com" || payload["name"] != "Invited Member" {
		t.Errorf("created user = %v, want the invited member", payload)
	}
	idFloat, _ := payload["id"].(float64)
	id := strconv.FormatInt(int64(idFloat), 10)

	client.ActingAs(&admin).PostJSON("/api/v1/admin/users", map[string]any{
		"name":  "Duplicate",
		"email": "invited@example.com",
	}).AssertStatus(http.StatusConflict)

	client.ActingAs(&admin).PatchJSON("/api/v1/admin/users/"+id, map[string]any{
		"name":  "Renamed Member",
		"email": "renamed@example.com",
	}).AssertOK()

	client.AssertDatabaseHas("users", db.Values{"id": id, "name": "Renamed Member", "email": "renamed@example.com"})
}

// GET /admin/users/{user}/roles lists role assignments (openapi
// adminUserRoleIndex) and stays behind an admin role.
func TestAdminUserRolesIndex(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	admin := client.Create(factories.User)
	target := client.Create(factories.User)
	ctx := client.Context()
	giveRole(t, ctx, &admin, "super_administrator")
	giveRole(t, ctx, &target, "treasurer")

	response := client.ActingAs(&admin).
		GetJSON("/api/v1/admin/users/" + strconv.FormatInt(target.ID, 10) + "/roles").
		AssertOK()
	rows := response.JSON[[]any]()
	if len(rows) != 1 {
		t.Fatalf("role assignments = %v, want the treasurer assignment", response.Body)
	}
	role, _ := rows[0].(map[string]any)["role"].(map[string]any)
	if role["name"] != "treasurer" {
		t.Errorf("assigned role = %v, want treasurer", role)
	}

	ordinary := client.Create(factories.User)
	client.ActingAs(&ordinary).
		GetJSON("/api/v1/admin/users/" + strconv.FormatInt(target.ID, 10) + "/roles").
		AssertForbidden()
}

// PATCH /admin/roles/{role} is the contract verb for adminRoleUpdate
// (openapi ~7528); the existing update handler now answers to PATCH.
func TestPatchAdminRoleUpdatesRole(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	admin := client.Create(factories.User)
	role := client.Create(factories.Role)
	ctx := client.Context()
	giveRole(t, ctx, &admin, "super_administrator")

	response := client.ActingAs(&admin).PatchJSON("/api/v1/admin/roles/"+role.ID.String(), map[string]any{
		"name":         role.Name,
		"display_name": "Updated Role",
		"description":  "Renamed by an administrator.",
	}).AssertOK()

	payload := response.JSON[map[string]any]()
	if payload["display_name"] != "Updated Role" {
		t.Errorf("patched role = %v, want Updated Role", payload)
	}
	client.AssertDatabaseHas("roles", db.Values{"id": role.ID, "display_name": "Updated Role"})
}
