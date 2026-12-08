// Package passwords implements the password endpoints from the API contract
// (openapi authForgotPassword, authResetPassword, authChangePassword) plus
// the password.reset route the framework points reset emails at
// (framework docs/passwords.md).
package passwords

import (
	"errors"
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/models"
)

type ForgotPasswordRequest struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// Forgot always answers 202, whether or not the address has an account, so
// the endpoint never reveals existence (openapi authForgotPassword;
// api-conventions §8 — limited per IP).
func Forgot(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "forgot-password|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many reset requests. Please try again later."))
		}

		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	if err := laravelauth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "If that email has an account, we've sent it a reset link.",
	}).WithStatus(http.StatusAccepted)
}

type ResetPasswordRequest struct {
	Token                string `json:"token"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *ResetPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(12), rule.Max(128), hash.Password, rule.Confirmed),
	)
}

// Reset consumes a single-use, 60-minute token, stores the new password, and
// logs every other device out (openapi authResetPassword: 200; passwords.md).
// An invalid or expired token is a 422 on the email field, and failed attempts
// hit the limiter so a token cannot be guessed (api-conventions §8 auth tier).
func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "password-reset|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many reset attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	if _, err := laravelauth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		_ = rate.Hit(r, key, limit)

		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return web.JSON(map[string]any{
		"message": "Your password has been reset.",
	})
}

type ChangePasswordRequest struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *ChangePasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, laravelauth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(12), rule.Max(128), hash.Password, rule.Confirmed),
	)
}

// Change asks for the current password so an unlocked device cannot take over
// the account; the framework keeps this device signed in and revokes every
// other session and remember-me cookie (openapi authChangePassword: 200,
// x-audit; authentication.md "Changing a password").
func Change(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&web.Error{
			Status: http.StatusUnauthorized,
			Err:    errors.New("Unauthenticated."),
		})
	}

	if err := laravelauth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	if err := authhandlers.RecordSecurityEvent(r, user.ID, "password_changed"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Your password has been changed.",
	})
}

// ShowReset answers the link inside a reset email until the Inertia page
// lands; the route must exist under this name for the framework to build
// that link (passwords.md "Routing").
func ShowReset(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}
