package auth

import (
	"go.laravel.com/web"

	"app/models"
)

// Session reports the authenticated session and its effective permissions
// (openapi authShowSession: 200; a guest gets 401).
func Session(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	payload, err := SessionResponse(r.Context(), user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(payload)
}
