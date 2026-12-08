package auth

import (
	"errors"
	"net/http"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/db"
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

type LoginRequest struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
	MfaCode  string `json:"mfa_code"`
}

func (f *LoginRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Login answers 201 with the session payload, 401 for credentials that do
// not match, and 403 for a suspended account (openapi authLogin;
// authentication.md §2.2 — only failures hit the limiter, success clears it).
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	user, err := laravelauth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)
		recordFailedLogin(r, form.Email)

		return web.Fail(&web.Error{
			Status: http.StatusUnauthorized,
			Err:    errors.New("These credentials do not match our records."),
		})
	}
	if user.SuspendedAt != nil {
		RecordSecurityEvent(r, user.ID, "login_failed")

		return web.Fail(&web.Error{
			Status: http.StatusForbidden,
			Err:    errors.New("This account has been suspended."),
		})
	}

	if user.MfaEnabledAt == nil {
		required, err := policies.HoldsAnyRole(r.Context(), user.ID, policies.MfaRequiredRoles...)
		if err != nil {
			return web.Fail(err)
		}
		if required {
			return issueChallenge(r, user.ID, support.ChallengeEnroll, map[string]any{
				"enrollment_required": true,
			})
		}
	}

	if user.MfaEnabledAt != nil {
		if strings.TrimSpace(form.MfaCode) == "" {
			return issueChallenge(r, user.ID, support.ChallengeLogin, map[string]any{
				"enrollment_required": false,
			})
		}
		valid, err := account.VerifyMfa(r, user, form.MfaCode)
		if err != nil {
			return web.Fail(err)
		}
		if !valid {
			_ = rate.Hit(r, key, limit)
			RecordSecurityEvent(r, user.ID, "login_failed")

			return web.Fail(&web.Error{
				Status: http.StatusUnauthorized,
				Err:    errors.New("That authentication code is invalid."),
			})
		}
	}

	if err := laravelauth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	if err := RecordSecurityEvent(r, user.ID, "login_succeeded"); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	payload, err := SessionResponse(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(payload)
}

// recordFailedLogin attaches the failure to the account when one exists; an
// unknown address has no row to write (user_id is required) and must not
// reveal itself through the response either way.
func recordFailedLogin(r *web.Request, email string) {
	ids, err := db.Table("users").Where("email", "=", email).Pluck[int64](r, "id")
	if err == nil && len(ids) > 0 {
		RecordSecurityEvent(r, ids[0], "login_failed")
	}
}

// RecordSecurityEvent writes the audit row the authentication contract
// requires for login and password outcomes (authentication.md §2.2), with IP,
// agent, and optional context such as the revoked session id.
func RecordSecurityEvent(r *web.Request, userID int64, eventType string, metadata ...*db.JSON[map[string]any]) error {
	ip := r.IP()
	userAgent := r.Header.Get("User-Agent")

	event := models.UserSecurityEvent{
		UserID:    userID,
		EventType: eventType,
		IPAddress: &ip,
		UserAgent: &userAgent,
	}
	if len(metadata) > 0 {
		event.Metadata = metadata[0]
	}

	return model.Create(r, &event)
}
