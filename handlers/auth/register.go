package auth

import (
	"errors"
	"net/http"
	"time"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RegisterRequest struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	// Phone is accepted now and stored with the profile when PA-06 builds it;
	// registration alone never creates a profile row.
	Phone   *string `json:"phone"`
	Consent struct {
		Terms         bool   `json:"terms"`
		Privacy       bool   `json:"privacy"`
		Marketing     bool   `json:"marketing"`
		PolicyVersion string `json:"policy_version"`
	} `json:"consent"`
}

func (f *RegisterRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Password, rule.Required, rule.Min(12), rule.Max(128), hash.Password, rule.Confirmed),
		rule.Field(&f.Consent.Terms, rule.Accepted),
		rule.Field(&f.Consent.Privacy, rule.Accepted),
	)
}

// Register creates the account, records the consents, starts the session, and
// queues the first verification link (openapi authRegister: 201; 409 for a
// duplicate address per api-conventions §7).
func Register(r *web.Request) *web.Response {
	limit := rate.Per(5, time.Hour)
	key := "register|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many accounts. Please try again later."))
		}

		return web.Fail(err)
	}

	form, err := r.Validate[RegisterRequest]()
	if err != nil {
		return web.Fail(err)
	}

	// The contract answers 409 for a taken address, so check before the
	// unique index could turn the duplicate into a 500.
	count, err := db.Table("users").Where("email", "=", form.Email).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count > 0 {
		return web.Fail(&web.Error{
			Status: http.StatusConflict,
			Err:    errors.New("An account with this email already exists."),
		})
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	if err := recordConsents(r, &user, &form); err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	payload, err := SessionResponse(r.Context(), &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(payload)
}

// recordConsents stores every consent key as its own row, so a later
// withdrawal flips one key without touching the others (PA-11).
func recordConsents(r *web.Request, user *models.User, form *RegisterRequest) error {
	now := date.Now(r)

	for _, consent := range []struct {
		key     string
		granted bool
	}{
		{"terms", form.Consent.Terms},
		{"privacy", form.Consent.Privacy},
		{"marketing", form.Consent.Marketing},
	} {
		var grantedAt *time.Time
		if consent.granted {
			grantedAt = &now
		}

		_, _, err := model.FirstOrCreate[models.UserConsent](r,
			db.Values{"user_id": user.ID, "consent_key": consent.key},
			db.Values{
				"policy_version": form.Consent.PolicyVersion,
				"granted":        consent.granted,
				"granted_at":     grantedAt,
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
