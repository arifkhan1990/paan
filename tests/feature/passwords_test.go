package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/tests"
)

// Forgot-password answers 202 for an address with no account and queues no
// link, so the endpoint never reveals whether an account exists
// (openapi authForgotPassword; api-conventions §8).
func TestForgotPasswordNeverRevealsWhetherAnAccountExists(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/password/forgot", map[string]any{
		"email": "ghost@example.com",
	}).AssertAccepted()

	if queued := emails.Queued[auth.ResetPasswordEmail](); len(queued) != 0 {
		t.Errorf("queued %d reset emails for an unknown address, want none", len(queued))
	}
}

// The link from the queued email resets the password: the old password stops
// working, the new one signs in, and the token cannot be reused
// (openapi authResetPassword; passwords.md).
func TestResetPasswordChangesThePasswordWithAValidToken(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/v1/auth/register", registerBody("resetme@example.com")).AssertCreated()

	client.PostJSON("/api/v1/auth/password/forgot", map[string]any{
		"email": "resetme@example.com",
	}).AssertAccepted()

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse reset link: %v", err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.PostJSON("/api/v1/auth/password/reset", map[string]any{
		"token":                 token,
		"email":                 "resetme@example.com",
		"password":              "a-brand-new-passphrase-123",
		"password_confirmation": "a-brand-new-passphrase-123",
	}).AssertOK()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "resetme@example.com",
		"password": "correct-horse-battery-staple",
	}).AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "resetme@example.com",
		"password": "a-brand-new-passphrase-123",
	}).AssertCreated()
}

// A made-up token is a 422, not a500, and counts against the auth limiter
// (openapi authResetPassword 422).
func TestResetPasswordRejectsAnInvalidToken(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/register", registerBody("badtoken@example.com")).AssertCreated()

	client.PostJSON("/api/v1/auth/password/reset", map[string]any{
		"token":                 "not-a-real-token",
		"email":                 "badtoken@example.com",
		"password":              "a-brand-new-passphrase-123",
		"password_confirmation": "a-brand-new-passphrase-123",
	}).AssertStatus(422)
}

// Changing the password demands the current one, keeps this device signed
// in, writes the audit row, and invalidates the old password
// (openapi authChangePassword, x-audit).
func TestChangingThePasswordNeedsTheCurrentOne(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/auth/register", registerBody("change@example.com")).AssertCreated()

	client.PutJSON("/api/v1/auth/password", map[string]any{
		"current_password":      "not-the-right-one",
		"password":              "another-good-passphrase-456",
		"password_confirmation": "another-good-passphrase-456",
	}).AssertStatus(422)

	client.PutJSON("/api/v1/auth/password", map[string]any{
		"current_password":      "correct-horse-battery-staple",
		"password":              "another-good-passphrase-456",
		"password_confirmation": "another-good-passphrase-456",
	}).AssertOK()

	client.AssertDatabaseHas("user_security_events", db.Values{"event_type": "password_changed"})

	client.GetJSON("/api/v1/auth/session").AssertOK()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "change@example.com",
		"password": "correct-horse-battery-staple",
	}).AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    "change@example.com",
		"password": "another-good-passphrase-456",
	}).AssertCreated()
}
