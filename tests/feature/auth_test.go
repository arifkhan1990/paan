package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func registerBody(email string) map[string]any {
	return map[string]any{
		"name":                  "Nusrat Jahan",
		"email":                 email,
		"password":              "correct-horse-battery-staple",
		"password_confirmation": "correct-horse-battery-staple",
		"consent": map[string]any{
			"terms":          true,
			"privacy":        true,
			"marketing":      false,
			"policy_version": "2026-01",
		},
	}
}

// Registering creates the account, starts the session immediately, records
// each consent key as its own row, and queues the first verification link
// (openapi authRegister; PA-11 consent capture).
func TestRegisterCreatesAnAccountSessionAndConsents(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/register", registerBody("nusrat@example.com")).AssertCreated()

	client.AssertDatabaseHas("users", db.Values{"email": "nusrat@example.com"})
	client.AssertDatabaseCount("user_consents", 3)
	client.AssertDatabaseHas("user_consents", db.Values{
		"consent_key":    "terms",
		"granted":        true,
		"policy_version": "2026-01",
	})
	client.AssertDatabaseHas("user_consents", db.Values{"consent_key": "privacy", "granted": true})
	client.AssertDatabaseHas("user_consents", db.Values{"consent_key": "marketing", "granted": false})

	session := client.GetJSON("/api/v1/auth/session").AssertOK().JSON[map[string]any]()
	user, ok := session["user"].(map[string]any)
	if !ok {
		t.Fatalf("session payload has no user: %v", session)
	}
	if user["email"] != "nusrat@example.com" {
		t.Errorf("session email = %v, want nusrat@example.com", user["email"])
	}
	if user["status"] != "active" {
		t.Errorf("session status = %v, want active", user["status"])
	}
	if user["email_verified_at"] != nil {
		t.Error("registration must never grant verified status (PA-04)")
	}
	if session["membership_status"] != "none" {
		t.Errorf("membership_status = %v, want none before verification", session["membership_status"])
	}

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}

// The signed link from the queued email verifies the address and the session
// then reports email_verified_at (openapi authVerifyEmail; PA-04).
func TestUsersCanVerifyTheirEmailFromTheSignedLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/register", registerBody("verify@example.com")).AssertCreated()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse verification link: %v", err)
	}

	session := client.GetJSON(link.RequestURI()).AssertOK().JSON[map[string]any]()
	user := session["user"].(map[string]any)
	if user["email_verified_at"] == nil {
		t.Error("opening the signed link must set email_verified_at")
	}
}

// Logging out ends the session; logging back in with the right password
// starts a new one, while a wrong password is a 401 (openapi authLogin,
// authLogout, authShowSession).
func TestLoginStartsASessionAndRejectsWrongCredentials(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/register", registerBody("login@example.com")).AssertCreated()
	client.PostJSON("/api/v1/auth/logout", nil).AssertNoContent()
	client.GetJSON("/api/v1/auth/session").AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "login@example.com",
		"password": "definitely-not-the-password",
	}).AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "login@example.com",
		"password": "correct-horse-battery-staple",
	}).AssertCreated()

	client.GetJSON("/api/v1/auth/session").AssertOK()
}

// A suspended account cannot authenticate, even with the right password;
// suspension answers 403 ACCOUNT_SUSPENDED (authentication.md §2.2).
func TestLoginRefusesASuspendedAccount(t *testing.T) {
	client := tests.New(t)
	suspended := time.Now().Add(-24 * time.Hour)
	user := client.Create(factories.User, func(u *models.User) {
		u.SuspendedAt = &suspended
	})

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": "password",
	}).AssertStatus(http.StatusForbidden)

	client.GetJSON("/api/v1/auth/session").AssertUnauthorized()
}

// Session and logout need a signed-in user; a guest gets 401 on both
// (openapi authShowSession, authLogout).
func TestSessionAndLogoutRequireAuthentication(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/auth/session").AssertUnauthorized()
	client.PostJSON("/api/v1/auth/logout", nil).AssertUnauthorized()
	client.PutJSON("/api/v1/auth/password", nil).AssertUnauthorized()
}

// A second account with the same address is a state conflict, not a 500
// (openapi authRegister 409; api-conventions §7).
func TestRegisterRejectsADuplicateEmailAddress(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/register", registerBody("dupe@example.com")).AssertCreated()
	client.PostJSON("/api/v1/auth/register", registerBody("dupe@example.com")).
		AssertStatus(http.StatusConflict)
}

// Registration demands accepted terms and privacy consents and a confirmed
// password; anything less is a 422 (openapi RegisterRequest).
func TestRegisterRequiresConsentAndAConfirmedPassword(t *testing.T) {
	client := tests.New(t)

	withoutConsent := registerBody("noconsent@example.com")
	withoutConsent["consent"] = map[string]any{"terms": false, "privacy": false}
	client.PostJSON("/api/v1/auth/register", withoutConsent).
		AssertStatus(http.StatusUnprocessableEntity)

	mismatch := registerBody("mismatch@example.com")
	mismatch["password_confirmation"] = "a-completely-different-passphrase"
	client.PostJSON("/api/v1/auth/register", mismatch).
		AssertStatus(http.StatusUnprocessableEntity)
}

// Resending queues another signed link and answers 202, whether or not the
// address is already verified (openapi authResendVerification).
func TestResendingAVerificationLinkAnswersAccepted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/register", registerBody("resend@example.com")).AssertCreated()

	client.PostJSON("/api/v1/auth/email/verification-notification", nil).AssertAccepted()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 2 {
		t.Fatalf("queued %d verification emails, want two", len(sent))
	}
}
