// Package pages renders the Inertia experiences: the public website, the
// sign-in screen, and the verified member portal. Data-heavy API endpoints
// live under /api/v1; these pages provide their initial props.
package pages

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	account "app/handlers/account"
	"app/handlers/admin"
	"app/handlers/directory"
	"app/models"
	"app/policies"
	"app/support"
)

func Home(r *web.Request) *web.Response {
	articles, err := model.Query[models.CMSArticle]().
		Where("status", "=", "published").
		OrderByDesc("published_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.Event]().
		WhereIn("status", []string{"published", "registration_open", "registration_closed"}).
		Where("starts_at", ">=", date.Now(r)).
		OrderBy("starts_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	alumni, err := db.Table("alumni_profiles").Where("is_directory_visible", "=", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	countries, err := db.Table("alumni_profiles").
		Where("is_directory_visible", "=", true).
		WhereNotNull("country").
		CountDistinct(r, "country")
	if err != nil {
		return web.Fail(err)
	}
	chapters, err := db.Table("chapters").Where("status", "=", "active").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Public/Home", inertia.Props{
		"articles": articles,
		"events":   events,
		"statistics": map[string]any{
			"alumni":    alumni,
			"countries": countries,
			"chapters":  chapters,
		},
	})
}

func LoginPage(r *web.Request) *web.Response {
	if models.CurrentUser(r.Context()) != nil {
		return web.Redirect("/dashboard")
	}

	return inertia.Render("Auth/Login", inertia.Props{})
}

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

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("These credentials do not match our records.")})
	}
	if user.SuspendedAt != nil {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("This account has been suspended.")})
	}

	// Roles that mandate MFA cannot slip through the browser login without it.
	// The signed challenge is rendered back into the sign-in page so the UI can
	// complete the second factor without ever receiving a session from a
	// password alone.
	if user.MfaEnabledAt == nil {
		required, err := policies.HoldsAnyRole(r.Context(), user.ID, policies.MfaRequiredRoles...)
		if err != nil {
			return web.Fail(err)
		}
		if required {
			return renderMfaChallenge(r, form.Email, user.ID, true)
		}
	}

	if user.MfaEnabledAt != nil {
		if strings.TrimSpace(form.MfaCode) == "" {
			return renderMfaChallenge(r, form.Email, user.ID, false)
		}
		valid, err := account.VerifyMfa(r, user, form.MfaCode)
		if err != nil {
			return web.Fail(err)
		}
		if !valid {
			return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errors.New("That authentication code is invalid.")})
		}
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/dashboard")
}

// renderMfaChallenge returns the sign-in page with a signed, single-use token
// bound to the pre-authentication session (authentication.md §5).
func renderMfaChallenge(r *web.Request, email string, userID int64, enrollment bool) *web.Response {
	purpose := support.ChallengeLogin
	if enrollment {
		purpose = support.ChallengeEnroll
	}
	token, err := support.IssueChallenge(r, userID, purpose)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Login", inertia.Props{
		"challengeToken":     token,
		"enrollmentRequired": enrollment,
		"email":              email,
	})
}

func Logout(r *web.Request) *web.Response {
	if models.CurrentUser(r.Context()) != nil {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/")
}

func Dashboard(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Redirect("/login")
	}

	profile, _ := model.Query[models.AlumniProfile]().
		Where("user_id", "=", user.ID).
		First(r)

	membership, _ := model.Query[models.Membership]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		First(r)

	notifications, err := model.Query[models.Notification]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	upcoming, err := model.Query[models.Event]().
		WhereIn("status", []string{"published", "registration_open", "registration_closed"}).
		Where("starts_at", ">=", date.Now(r)).
		OrderBy("starts_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	registrations, err := model.Query[models.EventRegistration]().
		Where("user_id", "=", user.ID).
		With("event", "ticket_type").
		OrderByDesc("created_at").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	active := make([]models.EventRegistration, 0, len(registrations))
	for _, registration := range registrations {
		if registration.Status == models.RegistrationCancelled || registration.Event == nil {
			continue
		}
		if registration.Event.Status == models.EventCancelled || registration.Event.Status == models.EventArchived {
			continue
		}
		if registration.Event.StartsAt.Before(date.Now(r).AddDate(0, 0, -1)) {
			continue
		}
		active = append(active, registration)
		if len(active) == 5 {
			break
		}
	}

	return inertia.Render("Member/Dashboard", inertia.Props{
		"profile":       profile,
		"membership":    membership,
		"notifications": notifications,
		"events":        upcoming,
		"registrations": active,
	})
}

// EventPass renders one registration as a printable pass. Only confirmed
// registrations belong on a pass, and only to the member who owns them.
func EventPass(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Redirect("/login")
	}

	registration, err := model.FromRoute[models.EventRegistration](r, "registration")
	if err != nil {
		return web.Fail(err)
	}
	if registration.UserID != user.ID {
		return web.Abort(http.StatusNotFound)
	}

	loaded, err := model.Query[models.EventRegistration]().
		Where("id", "=", registration.ID).
		With("event", "ticket_type").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	switch loaded.Status {
	case models.RegistrationConfirmed, models.RegistrationCheckedIn, models.RegistrationAttended:
	default:
		return web.Abort(http.StatusNotFound)
	}
	if loaded.Event == nil {
		return web.Abort(http.StatusNotFound)
	}

	memberNumber := ""
	membership, _ := model.Query[models.Membership]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		First(r)
	if membership.MemberNumber != nil {
		memberNumber = *membership.MemberNumber
	}

	return inertia.Render("Member/EventPass", inertia.Props{
		"registration": loaded,
		"member": map[string]any{
			"name":          user.Name,
			"email":         user.Email,
			"member_number": memberNumber,
		},
	})
}

func Directory(r *web.Request) *web.Response {
	profiles, err := model.Query[models.AlumniProfile]().
		Where("is_directory_visible", "=", true).
		With("user", "employments", "skills").
		OrderByDesc("featured").
		OrderBy("updated_at").
		Limit(60).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	viewer := models.CurrentUser(r.Context())
	rows := make([]map[string]any, 0, len(profiles))
	for i := range profiles {
		rows = append(rows, directory.Projection(&profiles[i], viewer))
	}

	return inertia.Render("Member/Directory", inertia.Props{"profiles": rows})
}

func Events(r *web.Request) *web.Response {
	events, err := model.Query[models.Event]().
		WhereNotIn("status", []string{"draft", "archived"}).
		Where("starts_at", ">=", date.Now(r).AddDate(0, 0, -30)).
		OrderBy("starts_at").
		Limit(40).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Member/Events", inertia.Props{"events": events})
}

func Profile(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Redirect("/login")
	}

	profile, err := model.Query[models.AlumniProfile]().
		Where("user_id", "=", user.ID).
		With("employments", "educations", "skills", "links").
		First(r)
	if err != nil {
		profile = models.AlumniProfile{UserID: user.ID}
	}

	return inertia.Render("Member/Profile", inertia.Props{"profile": profile})
}

func Feed(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().
		Where("status", "=", string(models.PostPublished)).
		WhereIn("visibility", []string{"public", "verified_members"}).
		With("user", "comments", "reactions").
		OrderByDesc("created_at").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Member/Feed", inertia.Props{"posts": posts})
}

func Careers(r *web.Request) *web.Response {
	jobs, err := model.Query[models.Job]().
		Where("status", "=", string(models.JobPublished)).
		With("company").
		OrderByDesc("published_at").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Member/Careers", inertia.Props{"jobs": jobs})
}

func Mentorship(r *web.Request) *web.Response {
	mentors, err := model.Query[models.MentorProfile]().
		Where("is_available", "=", true).
		With("user").
		OrderBy("created_at").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Member/Mentorship", inertia.Props{"mentors": mentors})
}

func Admin(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("association_president", "general_secretary", "super_administrator", "platform_owner", "auditor")); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	memberships, err := db.Table("memberships").Where("status", "=", "active").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := db.Table("verification_cases").WhereIn("status", []string{"submitted", "under_review", "resubmitted", "appealed"}).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := db.Table("alumni_profiles").Where("is_directory_visible", "=", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	logs, err := model.Query[models.AuditLog]().OrderByDesc("created_at").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Overview", inertia.Props{
		"statistics": map[string]any{
			"users":                 users,
			"active_memberships":    memberships,
			"pending_verifications": pending,
			"public_profiles":       profiles,
		},
		"audit_logs": logs,
	})
}

type auditLogFilters struct {
	Actor      string `json:"actor"`
	EntityType string `json:"entity_type"`
	Action     string `json:"action"`
	From       string `json:"from"`
	To         string `json:"to"`
}

func AuditLogs(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("auditor", "super_administrator", "platform_owner", "association_president")); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[auditLogFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.AuditLog]().With("actor").OrderByDesc("created_at")
	if filters.EntityType != "" {
		query = query.Where("entity_type", "=", filters.EntityType)
	}
	if filters.Action != "" {
		query = query.Where("action", "=", filters.Action)
	}
	query, err = admin.FilterAuditActor(r, query, filters.Actor)
	if err != nil {
		return web.Fail(err)
	}
	if from, err := time.Parse("2006-01-02", filters.From); err == nil {
		query = query.Where("created_at", ">=", from)
	}
	if to, err := time.Parse("2006-01-02", filters.To); err == nil {
		query = query.Where("created_at", "<", to.AddDate(0, 0, 1))
	}

	logs, err := query.Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/AuditLogs", inertia.Props{
		"logs":    logs,
		"filters": filters,
	})
}

func Chapters(r *web.Request) *web.Response {
	chapters, err := model.Query[models.Chapter]().
		Where("status", "=", "active").
		OrderBy("country").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Member/Chapters", inertia.Props{"chapters": chapters})
}
