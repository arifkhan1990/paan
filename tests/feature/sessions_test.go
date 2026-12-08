package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// databaseSessions runs the app on the database session driver, because only
// that driver writes the rows the session endpoints read (authentication.md
// §2.5 — PAAN requires server-side sessions for revocation).
func databaseSessions(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{
		"SESSION_DRIVER": "database",
	}))
}

// Listing shows the signed-in user's own sessions with exactly one row marked
// current, and revoking that row ends the session (openapi authListSessions,
// authRevokeSession).
func TestListingSessionsMarksTheCurrentDeviceAndRevokingItEndsTheSession(t *testing.T) {
	client := databaseSessions(t)

	client.PostJSON("/api/v1/auth/register", registerBody("devices@example.com")).AssertCreated()

	records := client.GetJSON("/api/v1/auth/sessions").AssertOK().JSON[[]map[string]any]()
	if len(records) == 0 {
		t.Fatal("expected at least the current session row")
	}

	current := ""
	for _, record := range records {
		if record["ip_address"] == nil || record["user_agent"] == nil {
			t.Errorf("session record misses required fields: %v", record)
		}
		if record["current"] == true {
			if current != "" {
				t.Error("more than one session marked current")
			}
			id, _ := record["id"].(string)
			current = id
		}
	}
	if current == "" {
		t.Fatal("no session marked current")
	}

	client.DeleteJSON("/api/v1/auth/sessions/" + current).AssertNoContent()
	client.AssertDatabaseHas("user_security_events", db.Values{"event_type": "session_revoked"})
	client.GetJSON("/api/v1/auth/session").AssertUnauthorized()
}

// Another user's session is a 403 and an unknown id a 404; neither row is
// touched (openapi authRevokeSession).
func TestRevokingSomeoneElsesSessionIsForbidden(t *testing.T) {
	client := databaseSessions(t)

	client.PostJSON("/api/v1/auth/register", registerBody("owner@example.com")).AssertCreated()

	foreign := "foreign-session-row"
	err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            foreign,
		"user_id":       int64(999999),
		"ip_address":    "10.0.0.9",
		"user_agent":    "someone-elses-device",
		"payload":       "",
		"last_activity": time.Now(),
	})
	if err != nil {
		t.Fatalf("insert foreign session: %v", err)
	}

	client.DeleteJSON("/api/v1/auth/sessions/" + foreign).AssertForbidden()
	client.DeleteJSON("/api/v1/auth/sessions/no-such-session").AssertNotFound()

	client.AssertDatabaseHas("sessions", db.Values{"id": foreign})
}

// Revoking other devices demands the current password, keeps this device
// signed in, writes the audit row, and leaves the password usable
// (openapi authRevokeOtherSessions, x-audit).
func TestRevokingOtherSessionsNeedsTheCurrentPassword(t *testing.T) {
	client := databaseSessions(t)

	client.PostJSON("/api/v1/auth/register", registerBody("revokemany@example.com")).AssertCreated()

	client.PostJSON("/api/v1/auth/sessions/revoke-others", map[string]any{
		"current_password": "definitely-not-the-password",
	}).AssertStatus(422)

	client.PostJSON("/api/v1/auth/sessions/revoke-others", map[string]any{
		"current_password": "correct-horse-battery-staple",
	}).AssertOK()

	client.AssertDatabaseHas("user_security_events", db.Values{"event_type": "other_sessions_revoked"})

	client.GetJSON("/api/v1/auth/session").AssertOK()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "revokemany@example.com",
		"password": "correct-horse-battery-staple",
	}).AssertCreated()
}

// The session-management endpoints all need a signed-in user.
func TestSessionManagementRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/auth/sessions").AssertUnauthorized()
	client.DeleteJSON("/api/v1/auth/sessions/anything").AssertUnauthorized()
	client.PostJSON("/api/v1/auth/sessions/revoke-others", nil).AssertUnauthorized()
}
