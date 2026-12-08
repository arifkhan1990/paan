// Package middleware holds route middleware that is specific to PAAN.
package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
)

// Member blocks authenticated users who do not hold an active membership.
// JSON clients receive a 403 with the denial reason; browser requests are sent
// back to the public site rather than to a portal page they cannot open.
type Member struct{}

func (Member) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.ActiveMember()); err != nil {
		if r.ExpectsJSON() {
			return web.Fail(err)
		}

		return web.Redirect("/")
	}

	return next(r)
}
