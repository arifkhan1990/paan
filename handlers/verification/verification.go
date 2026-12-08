// Package verification implements the email-verification endpoints from the
// API contract (openapi authResendVerification, authVerifyEmail) plus the
// notice route the framework finds by name when it builds signed links
// (framework docs/verification.md).
package verification

import (
	"errors"
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/models"
)

// Notice reports which address is waiting for confirmation. The Inertia page
// replaces this JSON response when the frontend lands; the route exists now
// because signed links and RequireVerifiedEmail resolve it by name.
func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	return web.JSON(map[string]any{
		"email":    user.Email,
		"verified": user.EmailVerifiedAt != nil,
	})
}

// Resend queues a fresh signed link and always answers 202: an already
// verified address is not an error, and the response never reveals whether
// an account exists (openapi authResendVerification).
func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "A new verification link has been sent.",
	}).WithStatus(http.StatusAccepted)
}

// Verify checks the signed link, stamps email_verified_at, and returns the
// refreshed session (openapi authVerifyEmail: 200). An expired or tampered
// link is a 403 wrapping urls.ErrExpired or urls.ErrInvalidSignature; a link
// sent to another user or a changed address is auth.ErrInvalidVerificationLink
// (framework docs/verification.md).
func Verify(r *web.Request) *web.Response {
	user, err := laravelauth.VerifyEmail[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	payload, err := authhandlers.SessionResponse(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payload)
}

func unauthenticated() *web.Response {
	return web.Fail(&web.Error{
		Status: http.StatusUnauthorized,
		Err:    errors.New("Unauthenticated."),
	})
}
