package auth

import (
	"errors"
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	account "app/handlers/account"
	"app/models"
	"app/policies"
	"app/support"
)

// apiError renders the contract's ErrorEnvelope (05-api/api-conventions.md).
func apiError(r *web.Request, status int, code, message string, details map[string]any) *web.Response {
	if details == nil {
		details = map[string]any{}
	}

	return web.JSON(map[string]any{
		"error": map[string]any{
			"code":       code,
			"message":    message,
			"request_id": r.ID(),
			"details":    details,
		},
	}).WithStatus(status)
}

// issueChallenge refuses a session until the second factor is checked and
// hands the client a short-lived, signed token carrying no permissions.
func issueChallenge(r *web.Request, userID int64, purpose support.ChallengePurpose, extra map[string]any) *web.Response {
	token, err := support.IssueChallenge(r, userID, purpose)
	if err != nil {
		return web.Fail(err)
	}

	details := map[string]any{"challenge_token": token}
	for key, value := range extra {
		details[key] = value
	}

	return apiError(r, http.StatusUnauthorized, "TWO_FACTOR_REQUIRED",
		"Complete the second-factor challenge to continue.", details)
}

type MfaEnrollRequest struct {
	CurrentPassword string `json:"current_password"`
}

func (f *MfaEnrollRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, laravelauth.CurrentPassword),
	)
}

type MfaEnrollChallengeRequest struct {
	ChallengeToken string `json:"challenge_token"`
}

func (f *MfaEnrollChallengeRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ChallengeToken, rule.Required))
}

// enrollmentUser resolves the account for an enrolment started from the
// login challenge of a role that mandates MFA.
func enrollmentUser(r *web.Request, token string) (*models.User, error) {
	state, _, err := support.ReadChallenge(r, token, support.ChallengeEnroll)
	if err != nil {
		return nil, err
	}

	return modelUser(r, state.UserID)
}

// EnrollMfa begins TOTP enrolment (openapi authEnrollMfa, x-audit).
func EnrollMfa(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		form, err := r.Validate[MfaEnrollChallengeRequest]()
		if err != nil {
			return web.Fail(err)
		}
		user, err = enrollmentUser(r, form.ChallengeToken)
		if err != nil {
			return apiError(r, http.StatusUnauthorized, "UNAUTHENTICATED", err.Error(), nil)
		}
	} else {
		if _, err := r.Validate[MfaEnrollRequest](); err != nil {
			return web.Fail(err)
		}
	}
	if user.MfaEnabledAt != nil {
		return apiError(r, http.StatusConflict, "CONFLICT", "Two-factor authentication is already enabled.", nil)
	}

	secret, uri, codes, err := account.StartEnrollment(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := support.StoreEnrollmentCodes(r, user.ID, codes); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{
		"secret":         secret,
		"otpauth_uri":    uri,
		"recovery_codes": codes,
	})
}

type MfaConfirmRequest struct {
	Code           string `json:"code"`
	ChallengeToken string `json:"challenge_token"`
}

func (f *MfaConfirmRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Digits(6)))
}

// ConfirmEnrollment activates MFA only after a valid code (openapi
// authConfirmMfaEnrollment, x-audit).
func ConfirmEnrollment(r *web.Request) *web.Response {
	form, err := r.Validate[MfaConfirmRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if user == nil {
		if form.ChallengeToken == "" {
			return unauthenticated()
		}
		user, err = enrollmentUser(r, form.ChallengeToken)
		if err != nil {
			return apiError(r, http.StatusUnauthorized, "UNAUTHENTICATED", err.Error(), nil)
		}
	}
	if err := account.ConfirmEnrollment(r, user, form.Code); err != nil {
		return mfaFailure(r, err)
	}
	if err := RecordSecurityEvent(r, user.ID, "mfa_enrolled"); err != nil {
		return web.Fail(err)
	}
	codes, err := support.TakeEnrollmentCodes(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if codes == nil {
		codes = []string{}
	}

	return web.JSON(map[string]any{
		"recovery_codes": codes,
		"generated_at":   date.Now(r),
	})
}

type MfaChallengeRequest struct {
	ChallengeToken string `json:"challenge_token"`
	Code           string `json:"code"`
}

func (f *MfaChallengeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChallengeToken, rule.Required),
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
	)
}

// ChallengeMfa completes a login with a TOTP or recovery code. The token is
// verified against the pre-authentication session and burned on success
// (openapi authChallengeMfa; authentication.md §5).
func ChallengeMfa(r *web.Request) *web.Response {
	form, err := r.Validate[MfaChallengeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	state, key, err := support.ReadChallenge(r, form.ChallengeToken, support.ChallengeLogin)
	if err != nil {
		return apiError(r, http.StatusUnauthorized, "UNAUTHENTICATED", err.Error(), nil)
	}

	limit := rate.PerMinute(5)
	rateKey := "mfa:challenge:" + key
	if _, err := rate.Check(r, rateKey, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return apiError(r, http.StatusTooManyRequests, "RATE_LIMITED", tooMany.Error(), nil)
		}

		return web.Fail(err)
	}

	user, err := modelUser(r, state.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return apiError(r, http.StatusUnauthorized, "UNAUTHENTICATED", "This sign-in is no longer valid.", nil)
	}
	if user.SuspendedAt != nil || user.MfaEnabledAt == nil {
		return apiError(r, http.StatusForbidden, "ACCOUNT_SUSPENDED", "This sign-in is no longer valid.", nil)
	}

	valid, err := account.VerifyCode(r, user, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if !valid {
		_ = rate.Hit(r, rateKey, limit)
		if err := support.FailChallenge(r, key, state); err != nil {
			return web.Fail(err)
		}
		_ = RecordSecurityEvent(r, user.ID, "mfa_failed")
		if support.ChallengeLocked(state) {
			_ = support.ConsumeChallenge(r, key)
			_ = RecordSecurityEvent(r, user.ID, "lockout")
		}

		return apiError(r, http.StatusUnauthorized, "UNAUTHENTICATED", "That authentication code is invalid.", nil)
	}

	if err := support.ConsumeChallenge(r, key); err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	if err := RecordSecurityEvent(r, user.ID, "login_succeeded"); err != nil {
		return web.Fail(err)
	}

	payload, err := SessionResponse(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payload)
}

type MfaDisableRequest struct {
	Code string `json:"code"`
}

func (f *MfaDisableRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(20)))
}

// DisableMfa clears MFA, but roles that mandate it cannot drop it (openapi
// authDisableMfa, x-audit).
func DisableMfa(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}
	form, err := r.Validate[MfaDisableRequest]()
	if err != nil {
		return web.Fail(err)
	}

	required, err := policies.HoldsAnyRole(r.Context(), user.ID, policies.MfaRequiredRoles...)
	if err != nil {
		return web.Fail(err)
	}
	if required {
		return apiError(r, http.StatusConflict, "MFA_REQUIRED_FOR_ROLE",
			"Your role requires two-factor authentication.", nil)
	}

	if err := account.Disable(r, user, form.Code); err != nil {
		return mfaFailure(r, err)
	}
	if err := RecordSecurityEvent(r, user.ID, "mfa_disabled"); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// RegenerateRecoveryCodes replaces the recovery set after a valid code
// (openapi authRegenerateRecoveryCodes, x-audit).
func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}
	form, err := r.Validate[MfaDisableRequest]()
	if err != nil {
		return web.Fail(err)
	}

	codes, err := account.RegenerateRecoveryCodes(r, user, form.Code)
	if err != nil {
		return mfaFailure(r, err)
	}

	return web.Created(map[string]any{
		"recovery_codes": codes,
		"generated_at":   date.Now(r),
	})
}

func mfaFailure(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, account.ErrNotEnrolled):
		return apiError(r, http.StatusConflict, "CONFLICT", err.Error(), nil)
	case errors.Is(err, account.ErrInvalidCode):
		return apiError(r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error(), nil)
	default:
		return web.Fail(err)
	}
}

func modelUser(r *web.Request, id int64) (*models.User, error) {
	user, err := model.Query[models.User]().Where("id", "=", id).First(r)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
