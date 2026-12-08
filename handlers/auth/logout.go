package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Logout ends the session and clears Inertia history so the browser Back
// button cannot reveal a cached private page (openapi authLogout: 204;
// authentication.md §2.3).
func Logout(r *web.Request) *web.Response {
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.NoContent()
}
