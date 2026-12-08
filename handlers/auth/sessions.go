package auth

import (
	"errors"
	"net/http"
	"time"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type sessionRecord struct {
	ID           string
	IPAddress    *string
	UserAgent    *string
	LastActivity time.Time
}

type sessionOwner struct {
	UserID *int64
}

// ListSessions reports the signed-in user's server-side sessions, marking the
// device that is making the request (openapi authListSessions). Device names
// arrive with the profile work in PA-06, so device_name stays null for now.
func ListSessions(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	rows, err := db.Table("sessions").
		Where("user_id", "=", user.ID).
		OrderByDesc("last_activity").
		Get[sessionRecord](r)
	if err != nil {
		return web.Fail(err)
	}

	current := r.Session().ID()
	records := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		ip, agent := "", ""
		if row.IPAddress != nil {
			ip = *row.IPAddress
		}
		if row.UserAgent != nil {
			agent = *row.UserAgent
		}

		records = append(records, map[string]any{
			"id":               row.ID,
			"ip_address":       ip,
			"user_agent":       agent,
			"last_activity_at": row.LastActivity,
			"current":          row.ID == current,
		})
	}

	return web.JSON(records)
}

// RevokeSession deletes one of the user's own session rows; an unknown id is
// a 404 and another user's session a 403 (openapi authRevokeSession, x-audit).
func RevokeSession(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	id := r.PathValue("session")

	rows, err := db.Table("sessions").Where("id", "=", id).Get[sessionOwner](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return web.Fail(&web.Error{
			Status: http.StatusNotFound,
			Err:    errors.New("Session not found."),
		})
	}
	if rows[0].UserID == nil || *rows[0].UserID != user.ID {
		return web.Fail(&web.Error{
			Status: http.StatusForbidden,
			Err:    errors.New("You cannot revoke this session."),
		})
	}

	if _, err := db.Table("sessions").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}

	metadata := db.NewJSON(map[string]any{"session_id": id})
	if err := RecordSecurityEvent(r, user.ID, "session_revoked", &metadata); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type RevokeOtherSessionsRequest struct {
	CurrentPassword string `json:"current_password"`
}

func (f *RevokeOtherSessionsRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, laravelauth.CurrentPassword),
	)
}

// RevokeOthers re-stores the current password so its hash — and with it every
// other device's session fingerprint — changes while this device stays signed
// in (openapi authRevokeOtherSessions, x-audit; authentication.md "Logging
// out other devices").
func RevokeOthers(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return unauthenticated()
	}

	form, err := r.Validate[RevokeOtherSessionsRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.UpdatePassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}

	if err := RecordSecurityEvent(r, user.ID, "other_sessions_revoked"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "You're signed out on your other devices.",
	})
}
