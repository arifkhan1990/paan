package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/support"
	"app/tests"
)

// enrollMfa performs the two contract calls that activate TOTP and returns
// the secret plus the ten plaintext recovery codes.
func enrollMfa(t *testing.T, client *laraveltest.Client, user *models.User, password string) (*models.User, string, []string) {
	t.Helper()

	authClient := client.ActingAs(user)
	enrollment := authClient.PostJSON("/api/v1/auth/mfa/enroll", map[string]any{
		"current_password": password,
	}).AssertCreated().JSON[map[string]any]()

	secret, _ := enrollment["secret"].(string)
	if secret == "" || enrollment["otpauth_uri"] == nil {
		t.Fatalf("enrolment response misses secret or URI: %v", enrollment)
	}
	codes := []string{}
	for _, raw := range enrollment["recovery_codes"].([]any) {
		code, _ := raw.(string)
		codes = append(codes, code)
	}
	if len(codes) != 10 {
		t.Fatalf("want 10 recovery codes, got %d", len(codes))
	}

	// ActingAs keeps a copy of the user, so reload to see the stored secret.
	pending, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("reload enrolled user: %v", err)
	}
	code, err := support.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatalf("TOTP code: %v", err)
	}
	confirmed := client.ActingAs(&pending).PostJSON("/api/v1/auth/mfa/enroll/confirm", map[string]any{"code": code}).AssertOK()
	shown := confirmed.JSON[map[string]any]()["recovery_codes"].([]any)
	if len(shown) != 10 {
		t.Fatalf("confirmation did not show the codes: %v", confirmed.JSON[map[string]any]())
	}

	enrolled, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatalf("reload confirmed user: %v", err)
	}

	return &enrolled, secret, codes
}

func passwordOnlyLogin(client *laraveltest.Client, email, password string) string {
	pending := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": email, "password": password,
	}).AssertStatus(401).JSON[map[string]any]()
	envelope := pending["error"].(map[string]any)
	token, _ := envelope["details"].(map[string]any)["challenge_token"].(string)

	return token
}

// The contract enrolment/challenge flow never creates a session from a
// password alone, and the stored secret is ciphertext (PA-10, NFR-06).
func TestMfaContractEnrollmentAndSignedChallenge(t *testing.T) {
	client := tests.New(t)
	password := "correct-horse-battery-staple"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	_, secret, codes := enrollMfa(t, client, &user, password)

	stored, err := db.Table("users").Where("id", "=", user.ID).Value[string](client.Context(), "mfa_secret")
	if err != nil {
		t.Fatalf("read stored secret: %v", err)
	}
	if stored == secret {
		t.Fatal("TOTP secret was stored in plain text")
	}

	token := passwordOnlyLogin(client, user.Email, password)
	if token == "" {
		t.Fatal("no challenge token returned")
	}
	code, err := support.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": token, "code": code,
	}).AssertOK()
	client.GetJSON("/api/v1/auth/session").AssertOK()

	// The same token is single-use even with a valid code.
	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": token, "code": code,
	}).AssertUnauthorized()
	_ = codes
}

// A code accepted at sign-in cannot be replayed in the same time-step; a
// recovery code works exactly once (authentication.md §5 — replay defence).
func TestMfaReplayDefenceAndRecoveryCodes(t *testing.T) {
	client := tests.New(t)
	password := "correct-horse-battery-staple"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	_, secret, codes := enrollMfa(t, client, &user, password)
	code, _ := support.TOTPCode(secret, time.Now())

	token := passwordOnlyLogin(client, user.Email, password)
	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": token, "code": code,
	}).AssertOK()

	second := passwordOnlyLogin(client, user.Email, password)
	client.PostJSON("/api/v1/auth/mfa/challenge", map[string]any{
		"challenge_token": second, "code": code,
	}).AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": password, "mfa_code": codes[0],
	}).AssertCreated()
	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": password, "mfa_code": codes[0],
	}).AssertUnauthorized()
}

// A role that mandates MFA gets an enrolment challenge instead of a session,
// and can complete enrolment through the signed token alone.
func TestMfaRequiredRoleGetsAnEnrollmentChallenge(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	password := "correct-horse-battery-staple"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	giveRole(t, client.Context(), &user, "treasurer")

	pending := client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": password,
	}).AssertStatus(401).JSON[map[string]any]()
	details := pending["error"].(map[string]any)["details"].(map[string]any)
	if details["enrollment_required"] != true {
		t.Fatalf("expected an enrolment challenge: %v", details)
	}
	token, _ := details["challenge_token"].(string)

	enrolled := client.PostJSON("/api/v1/auth/mfa/enroll", map[string]any{
		"challenge_token": token,
	}).AssertCreated().JSON[map[string]any]()
	secret, _ := enrolled["secret"].(string)
	code, err := support.TOTPCode(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/v1/auth/mfa/enroll/confirm", map[string]any{
		"challenge_token": token, "code": code,
	}).AssertOK()

	client.PostJSON("/api/v1/auth/login", map[string]any{
		"email": user.Email, "password": password, "mfa_code": code,
	}).AssertCreated()
}

// Disabling MFA and regenerating codes require a live second factor, and a
// role that mandates MFA cannot switch it off (openapi authDisableMfa).
func TestMfaDisableAndRecoveryCodeRegeneration(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	password := "correct-horse-battery-staple"
	hashed, err := hash.Make(client.Context(), password)
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User)
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	enrolled, _, codes := enrollMfa(t, client, &user, password)
	client.ActingAs(enrolled).PostJSON("/api/v1/auth/mfa/recovery-codes", map[string]any{
		"code": codes[0],
	}).AssertCreated()
	// The used code is gone from the new set.
	fresh, err := model.Query[models.User]().Where("id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&fresh).DeleteJSON("/api/v1/auth/mfa", map[string]any{
		"code": codes[0],
	}).AssertStatus(422)
	client.ActingAs(&fresh).DeleteJSON("/api/v1/auth/mfa", map[string]any{
		"code": "000000",
	}).AssertStatus(422)

	giveRole(t, client.Context(), &user, "auditor")
	client.ActingAs(&fresh).DeleteJSON("/api/v1/auth/mfa", map[string]any{
		"code": codes[1],
	}).AssertStatus(409)
}
