package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support"
	"app/tests"
)

// Two-factor enrolment requires the current password, confirms with a real
// TOTP code, and then blocks a password-only login (PA-10).
func TestTwoFactorAuthenticationGuardsLogin(t *testing.T) {
	client := tests.New(t)
	password := "correct-horse-battery"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	user := client.Create(factories.User)
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatalf("save password: %v", err)
	}

	enrollment := client.ActingAs(&user).PostJSON("/api/v1/account/mfa/enroll", map[string]any{
		"password": password,
	}).AssertOK()
	payload := enrollment.JSON[map[string]any]()
	secret, _ := payload["secret"].(string)
	if secret == "" {
		t.Fatal("enrolment did not return a secret")
	}
	codes, _ := payload["recovery_codes"].([]any)
	if len(codes) != 10 {
		t.Fatalf("want 10 recovery codes, got %d", len(codes))
	}

	code, err := support.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate TOTP: %v", err)
	}
	reloaded, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil || reloaded.MfaSecret == nil {
		t.Fatalf("enrolment was not persisted: %v", err)
	}
	client.ActingAs(&reloaded).PostJSON("/api/v1/account/mfa/confirm", map[string]any{"code": code}).AssertOK()

	// A password-only login returns a signed challenge, never a session.
	pending := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": password,
	}).AssertStatus(401)
	envelope := pending.JSON[map[string]any]()["error"].(map[string]any)
	if envelope["code"] != "TWO_FACTOR_REQUIRED" {
		t.Fatalf("want TWO_FACTOR_REQUIRED, got %v", envelope["code"])
	}
	token, _ := envelope["details"].(map[string]any)["challenge_token"].(string)
	if token == "" {
		t.Fatal("login did not return a challenge token")
	}

	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": token,
		"code":            code,
	}).AssertOK()

	// The same token cannot be spent a second time.
	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": token,
		"code":            code,
	}).AssertUnauthorized()

	// A recovery code works once, then the same code is rejected.
	recovery, _ := codes[0].(string)
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": password,
		"mfa_code": recovery,
	}).AssertCreated()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email":    user.Email,
		"password": password,
		"mfa_code": recovery,
	}).AssertStatus(401)
}

// Members can download their own export, and deletion only happens after an
// administrator approves the request (PA-08).
func TestDataExportAndMakerCheckedDeletion(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	member := client.Create(factories.User)
	export := client.ActingAs(&member).PostJSON("/api/v1/account/exports", map[string]any{}).AssertCreated()
	exportID, _ := export.JSON[map[string]any]()["id"].(string)
	client.ActingAs(&member).Get("/api/v1/account/exports/" + exportID + "/download").AssertOK()

	deletion := client.ActingAs(&member).PostJSON("/api/v1/account/deletion", map[string]any{
		"reason": "Leaving the association",
	}).AssertCreated()
	deletionID, _ := deletion.JSON[map[string]any]()["id"].(string)

	admin := client.Create(factories.User)
	giveRole(t, client.Context(), &admin, "super_administrator")
	client.ActingAs(&admin).PostJSON("/api/v1/admin/account-deletions/"+deletionID+"/approve", map[string]any{}).AssertOK()

	anonymized, err := model.Query[models.User]().Where("id", "=", member.ID).First(client.Context())
	if err != nil {
		t.Fatalf("reload member: %v", err)
	}
	if !strings.HasPrefix(anonymized.Email, "deleted-") || anonymized.SuspendedAt == nil {
		t.Fatalf("account was not anonymized: %+v", anonymized)
	}
}
