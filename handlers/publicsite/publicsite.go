// Package publicsite exposes the unauthenticated public website API. It only
// ever reads published content and explicitly public profile fields (PA-01).
package publicsite

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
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

	announcements, err := model.Query[models.CMSAnnouncement]().
		Where("status", "=", "published").
		OrderByDesc("published_at").
		Limit(5).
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

	featured, err := model.Query[models.AlumniProfile]().
		Where("featured", "=", true).
		Where("is_directory_visible", "=", true).
		Where("visibility", "=", string(models.VisibilityPublic)).
		With("user").
		Limit(6).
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

	return web.JSON(map[string]any{
		"articles":      articles,
		"announcements": announcements,
		"events":        events,
		"featured":      featured,
		"statistics": map[string]any{
			"alumni":    alumni,
			"countries": countries,
			"chapters":  chapters,
		},
	})
}

func Events(r *web.Request) *web.Response {
	events, err := model.Query[models.Event]().
		WhereIn("status", []string{"published", "registration_open", "registration_closed", "completed"}).
		Where("starts_at", ">=", date.Now(r).AddDate(0, -1, 0)).
		OrderBy("starts_at").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(events)
}

func ShowEvent(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}
	if event.Status == models.EventDraft {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Event not found.")})
	}

	return web.JSON(event)
}

func Articles(r *web.Request) *web.Response {
	articles, err := model.Query[models.CMSArticle]().
		Where("status", "=", "published").
		OrderByDesc("published_at").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(articles)
}

func ShowArticle(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	article, err := model.Query[models.CMSArticle]().
		Where("slug", "=", slug).
		Where("status", "=", "published").
		First(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Article not found.")})
	}

	return web.JSON(article)
}

func Page(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	page, err := model.Query[models.CMSPage]().
		Where("slug", "=", slug).
		Where("status", "=", "published").
		First(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Page not found.")})
	}

	return web.JSON(page)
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

	return web.JSON(chapters)
}

func Directory(r *web.Request) *web.Response {
	profiles, err := model.Query[models.AlumniProfile]().
		Where("is_directory_visible", "=", true).
		Where("visibility", "=", string(models.VisibilityPublic)).
		With("user").
		OrderByDesc("featured").
		OrderBy("updated_at").
		Limit(60).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, 0, len(profiles))
	for _, profile := range profiles {
		name := ""
		if profile.User != nil {
			name = profile.User.Name
		}
		rows = append(rows, map[string]any{
			"id":              profile.ID,
			"name":            name,
			"headline":        profile.Headline,
			"photo_path":      profile.PhotoPath,
			"country":         profile.Country,
			"city":            profile.City,
			"industry":        profile.Industry,
			"current_company": profile.CurrentCompany,
			"job_title":       profile.JobTitle,
			"featured":        profile.Featured,
		})
	}

	return web.JSON(rows)
}

func MembershipTypes(r *web.Request) *web.Response {
	types, err := model.Query[models.MembershipType]().
		Where("is_active", "=", true).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(types)
}

type ContactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (f *ContactRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Subject, rule.Required, rule.Max(200)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

func Contact(r *web.Request) *web.Response {
	form, err := r.Validate[ContactRequest]()
	if err != nil {
		return web.Fail(err)
	}

	ip := r.IP()
	inquiry := models.ContactInquiry{
		Name:      form.Name,
		Email:     strings.ToLower(strings.TrimSpace(form.Email)),
		Subject:   form.Subject,
		Message:   form.Message,
		IPAddress: &ip,
	}
	if err := model.Create(r, &inquiry); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"message": "Thank you. The association will respond by email."})
}
