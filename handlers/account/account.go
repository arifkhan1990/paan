// Package account covers the member-controlled lifecycle: two-factor
// authentication, portable data exports, and cancellable erasure requests
// (PA-08, PA-10).
package account

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

var (
	// ErrInvalidCode covers both a bad TOTP code and a replayed time-step.
	ErrInvalidCode = errors.New("That authentication code is invalid.")
	// ErrNotEnrolled means there is no pending or active secret to check.
	ErrNotEnrolled = errors.New("Start two-factor enrolment first.")
)

// SecretOf returns the decrypted TOTP secret. The model field is encrypted at
// rest by the framework encrypter (authentication.md §5).
func SecretOf(user *models.User) string {
	if user.MfaSecret == nil {
		return ""
	}

	return user.MfaSecret.Value
}

// StartEnrollment creates a pending secret and ten single-use recovery codes.
// The caller decides when the enrolment becomes active by confirming a code.
func StartEnrollment(r *web.Request, user *models.User) (string, string, []string, error) {
	secret, err := support.GenerateTOTPSecret()
	if err != nil {
		return "", "", nil, err
	}
	codes, hashes, err := support.GenerateRecoveryCodes(10)
	if err != nil {
		return "", "", nil, err
	}
	encoded, err := json.Marshal(hashes)
	if err != nil {
		return "", "", nil, err
	}
	stored := string(encoded)
	encrypted := crypt.NewEncrypted(secret)

	user.MfaSecret = &encrypted
	user.MfaEnabledAt = nil
	user.MfaRecoveryCodes = &stored
	user.MfaLastUsedStep = nil
	if err := model.Save(r, user); err != nil {
		return "", "", nil, err
	}

	return secret, support.ProvisioningURI("PAAN", user.Email, secret), codes, nil
}

// ConfirmEnrollment activates a pending enrolment once a valid code proves
// the authenticator app was configured.
func ConfirmEnrollment(r *web.Request, user *models.User, code string) error {
	if SecretOf(user) == "" {
		return ErrNotEnrolled
	}

	if _, ok := support.VerifyTOTPStep(SecretOf(user), code, date.Now(r)); !ok {
		return ErrInvalidCode
	}

	// Enrolment confirmation is not an authentication: the replay guard starts
	// at the first successful sign-in, so the code just shown to the user still
	// works for the immediate challenge.
	now := date.Now(r)
	user.MfaEnabledAt = &now

	return model.Save(r, user)
}

// Disable clears every second-factor credential after a valid code.
func Disable(r *web.Request, user *models.User, code string) error {
	if user.MfaEnabledAt == nil || SecretOf(user) == "" {
		return ErrNotEnrolled
	}
	ok, err := VerifyCode(r, user, code)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidCode
	}

	user.MfaSecret = nil
	user.MfaEnabledAt = nil
	user.MfaRecoveryCodes = nil
	user.MfaLastUsedStep = nil

	return model.Save(r, user)
}

// RegenerateRecoveryCodes replaces the whole set after a fresh code. Old
// codes stop working immediately because only their hashes are stored.
func RegenerateRecoveryCodes(r *web.Request, user *models.User, code string) ([]string, error) {
	if user.MfaEnabledAt == nil || SecretOf(user) == "" {
		return nil, ErrNotEnrolled
	}
	ok, err := VerifyCode(r, user, code)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrInvalidCode
	}

	codes, hashes, err := support.GenerateRecoveryCodes(10)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(hashes)
	if err != nil {
		return nil, err
	}
	stored := string(encoded)
	user.MfaRecoveryCodes = &stored
	if err := model.Save(r, user); err != nil {
		return nil, err
	}

	return codes, nil
}

// VerifyCode accepts a TOTP code (with replay defence) or one recovery code.
// A successful TOTP code advances the stored time-step only after the write
// succeeds, so a crash cannot unlock a code twice.
func VerifyCode(r *web.Request, user *models.User, code string) (bool, error) {
	if secret := SecretOf(user); secret != "" {
		step, ok := support.VerifyTOTPStep(secret, code, date.Now(r))
		if ok {
			if user.MfaLastUsedStep != nil && step <= *user.MfaLastUsedStep {
				return false, nil
			}
			user.MfaLastUsedStep = &step
			if err := model.Save(r, user); err != nil {
				return false, err
			}

			return true, nil
		}
	}

	return consumeRecoveryCode(r, user, code), nil
}

// VerifyMfa is kept for the web and API login handlers that still accept a
// code inline; the signed-challenge flow calls VerifyCode directly.
func VerifyMfa(r *web.Request, user *models.User, code string) (bool, error) {
	return VerifyCode(r, user, code)
}

// consumeRecoveryCode matches one stored hash and removes it so the code works
// exactly once.
func consumeRecoveryCode(r *web.Request, user *models.User, code string) bool {
	if user.MfaRecoveryCodes == nil {
		return false
	}
	var hashes []string
	if err := json.Unmarshal([]byte(*user.MfaRecoveryCodes), &hashes); err != nil {
		return false
	}

	wanted := support.RecoveryCodeHash(code)
	remaining := make([]string, 0, len(hashes))
	matched := false
	for _, candidate := range hashes {
		if candidate == wanted {
			matched = true
			continue
		}
		remaining = append(remaining, candidate)
	}
	if !matched {
		return false
	}

	encoded, err := json.Marshal(remaining)
	if err != nil {
		return false
	}
	encodedString := string(encoded)
	user.MfaRecoveryCodes = &encodedString

	return model.Save(r, user) == nil
}

func MfaStatus(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errors.New("Unauthenticated.")})
	}

	return web.JSON(map[string]any{
		"enabled": user.MfaEnabledAt != nil,
	})
}

type MfaEnrollRequest struct {
	Password string `json:"password"`
}

func (f *MfaEnrollRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, laravelauth.CurrentPassword))
}

func MfaEnroll(r *web.Request) *web.Response {
	if _, err := r.Validate[MfaEnrollRequest](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	secret, uri, codes, err := StartEnrollment(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"secret":           secret,
		"provisioning_uri": uri,
		"recovery_codes":   codes,
	})
}

type MfaCodeRequest struct {
	Code string `json:"code"`
}

func (f *MfaCodeRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(20)))
}

func MfaConfirm(r *web.Request) *web.Response {
	form, err := r.Validate[MfaCodeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if err := ConfirmEnrollment(r, user, form.Code); err != nil {
		return failMfa(err)
	}

	return web.JSON(map[string]any{"enabled": true})
}

type MfaDisableRequest struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (f *MfaDisableRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, laravelauth.CurrentPassword),
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
	)
}

func MfaDisable(r *web.Request) *web.Response {
	form, err := r.Validate[MfaDisableRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if err := Disable(r, user, form.Code); err != nil {
		return failMfa(err)
	}

	return web.JSON(map[string]any{"enabled": false})
}

// RegenerateCodes is the account-page equivalent of the contract's
// POST /auth/mfa/recovery-codes.
func RegenerateCodes(r *web.Request) *web.Response {
	form, err := r.Validate[MfaCodeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	codes, err := RegenerateRecoveryCodes(r, models.CurrentUser(r.Context()), form.Code)
	if err != nil {
		return failMfa(err)
	}

	return web.JSON(map[string]any{
		"recovery_codes": codes,
		"generated_at":   date.Now(r),
	})
}

func failMfa(err error) *web.Response {
	switch {
	case errors.Is(err, ErrNotEnrolled):
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: err})
	case errors.Is(err, ErrInvalidCode):
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: err})
	default:
		return web.Fail(err)
	}
}

func Exports(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	exports, err := model.Query[models.AccountDataExport]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(exports)
}

// StoreExport generates the export synchronously; the dataset is small enough
// that a queued job would add no user-visible benefit.
func StoreExport(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	profile, _ := model.Query[models.AlumniProfile]().Where("user_id", "=", user.ID).First(r)
	memberships, _ := model.Query[models.Membership]().Where("user_id", "=", user.ID).Get(r)
	registrations, _ := model.Query[models.EventRegistration]().Where("user_id", "=", user.ID).Get(r)
	donations, _ := model.Query[models.Donation]().Where("donor_id", "=", user.ID).Get(r)

	export := models.AccountDataExport{UserID: user.ID, Status: "pending"}
	if err := model.Create(r, &export); err != nil {
		return web.Fail(err)
	}

	payload := map[string]any{
		"generated_at":        date.Now(r),
		"user":                user,
		"profile":             profile,
		"memberships":         memberships,
		"event_registrations": registrations,
		"donations":           donations,
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	path := fmt.Sprintf("exports/account/%d/%s.json", user.ID, export.ID.String())
	if err := storage.Put(r, path, encoded); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	export.Path = &path
	export.Status = "ready"
	export.CompletedAt = &now
	if err := model.Save(r, &export); err != nil {
		return web.Fail(err)
	}

	return web.Created(export)
}

func DownloadExport(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	export, err := model.FromRoute[models.AccountDataExport](r, "export")
	if err != nil {
		return web.Fail(err)
	}
	if export.UserID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Export not found.")})
	}
	if export.Path == nil || export.Status != "ready" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This export is not ready.")})
	}

	return web.DiskDownload(storage.From(r), *export.Path, "paan-data-export.json")
}

type DeletionRequest struct {
	Reason string `json:"reason"`
}

func (f *DeletionRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(2000)))
}

func RequestDeletion(r *web.Request) *web.Response {
	form, err := r.Validate[DeletionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())

	open, err := model.Query[models.AccountDeletionRequest]().
		Where("user_id", "=", user.ID).
		WhereIn("status", []string{"pending", "approved"}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if open {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("A deletion request is already open.")})
	}

	request := models.AccountDeletionRequest{UserID: user.ID, Status: "pending"}
	if strings.TrimSpace(form.Reason) != "" {
		request.Reason = &form.Reason
	}
	if err := model.Create(r, &request); err != nil {
		return web.Fail(err)
	}

	return web.Created(request)
}

func DeletionRequests(r *web.Request) *web.Response {
	if err := requireAdministrator(r); err != nil {
		return web.Fail(err)
	}

	requests, err := model.Query[models.AccountDeletionRequest]().
		Where("status", "=", "pending").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(requests)
}

func ApproveDeletion(r *web.Request) *web.Response {
	if err := requireAdministrator(r); err != nil {
		return web.Fail(err)
	}
	request, err := model.FromRoute[models.AccountDeletionRequest](r, "request")
	if err != nil {
		return web.Fail(err)
	}
	if request.Status != "pending" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This request is not pending.")})
	}

	user, err := model.Query[models.User]().Where("id", "=", request.UserID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	randomPassword, err := hash.Make(r, strings.ReplaceAll(request.ID.String(), "-", ""))
	if err != nil {
		return web.Fail(err)
	}
	user.Name = "Deleted member"
	user.Email = fmt.Sprintf("deleted-%d@paan.invalid", user.ID)
	user.Password = randomPassword
	user.SuspendedAt = &now
	user.MfaSecret = nil
	user.MfaEnabledAt = nil
	user.MfaRecoveryCodes = nil
	user.MfaLastUsedStep = nil
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	if _, err := db.Table("alumni_profiles").Where("user_id", "=", user.ID).Update(r, map[string]any{
		"is_directory_visible": false,
		"visibility":           "private",
		"headline":             nil,
		"bio":                  nil,
		"expertise":            nil,
		"photo_path":           nil,
	}); err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("memberships").Where("user_id", "=", user.ID).Update(r, map[string]any{"status": "cancelled"}); err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("connections").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.Where("requester_id", "=", user.ID).OrWhere("addressee_id", "=", user.ID)
		}).
		Delete(r); err != nil {
		return web.Fail(err)
	}

	reviewer := models.CurrentUser(r.Context())
	request.Status = "approved"
	request.ReviewedBy = &reviewer.ID
	request.DecidedAt = &now
	if err := model.Save(r, &request); err != nil {
		return web.Fail(err)
	}

	return web.JSON(request)
}

func RejectDeletion(r *web.Request) *web.Response {
	if err := requireAdministrator(r); err != nil {
		return web.Fail(err)
	}
	request, err := model.FromRoute[models.AccountDeletionRequest](r, "request")
	if err != nil {
		return web.Fail(err)
	}
	if request.Status != "pending" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This request is not pending.")})
	}

	now := date.Now(r)
	reviewer := models.CurrentUser(r.Context())
	request.Status = "rejected"
	request.ReviewedBy = &reviewer.ID
	request.DecidedAt = &now
	if err := model.Save(r, &request); err != nil {
		return web.Fail(err)
	}

	return web.JSON(request)
}

func requireAdministrator(r *web.Request) error {
	return laravelauth.Authorize(r, policies.RequireAnyRole("super_administrator", "platform_owner", "general_secretary"))
}
