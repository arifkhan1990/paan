package pages

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/handlers/directory"
	eventhandlers "app/handlers/events"
	"app/handlers/publicsite"
	"app/models"
	"app/policies"
)

// About renders the association's mission, vision, and history. Content comes
// from the CMS when an "about" page is published; the page ships with sensible
// association copy otherwise (PA-01-001/002).
func About(r *web.Request) *web.Response {
	page, err := model.Query[models.CMSPage]().
		Where("slug", "=", "about").
		Where("status", "=", "published").
		First(r)
	if err != nil {
		page = models.CMSPage{}
	}

	return inertia.Render("Public/About", inertia.Props{"page": page})
}

func News(r *web.Request) *web.Response {
	articles, err := model.Query[models.CMSArticle]().
		Where("status", "=", "published").
		OrderByDesc("published_at").
		Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Public/News", inertia.Props{"articles": articles})
}

func NewsShow(r *web.Request) *web.Response {
	article, err := model.Query[models.CMSArticle]().
		Where("slug", "=", r.PathValue("slug")).
		Where("status", "=", "published").
		First(r)
	if err != nil {
		return web.Abort(404)
	}

	return inertia.Render("Public/NewsDetail", inertia.Props{"article": article})
}

// Alumni is the public directory preview: only opted-in profiles whose whole
// profile is public, projected through the same allow-list as the member API.
func Alumni(r *web.Request) *web.Response {
	profiles, err := model.Query[models.AlumniProfile]().
		Where("is_directory_visible", "=", true).
		Where("visibility", "=", string(models.VisibilityPublic)).
		With("user", "employments", "skills").
		OrderByDesc("featured").
		OrderBy("updated_at").
		Limit(60).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, 0, len(profiles))
	for i := range profiles {
		rows = append(rows, directory.Projection(&profiles[i], nil))
	}

	return inertia.Render("Public/Alumni", inertia.Props{"profiles": rows})
}

func Gallery(r *web.Request) *web.Response {
	media, err := model.Query[models.CMSMedia]().
		WhereLike("mime_type", "image/%", false).
		OrderByDesc("created_at").
		Limit(60).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	disk := storage.Use("public")
	images := make([]map[string]any, 0, len(media))
	for _, item := range media {
		url := item.Path
		if !strings.HasPrefix(item.Path, "/") && !strings.HasPrefix(item.Path, "http") {
			if link, err := disk.URL(r, item.Path); err == nil {
				url = link
			}
		}
		images = append(images, map[string]any{
			"id":         item.ID,
			"name":       item.Name,
			"url":        url,
			"created_at": item.CreatedAt,
		})
	}

	return inertia.Render("Public/Gallery", inertia.Props{"images": images})
}

func PublicEvents(r *web.Request) *web.Response {
	events, err := model.Query[models.Event]().
		WhereNotIn("status", []string{string(models.EventDraft), string(models.EventArchived)}).
		Where("starts_at", ">=", date.Now(r).AddDate(0, 0, -30)).
		With("chapter").
		OrderBy("starts_at").
		Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Public/Events", inertia.Props{"events": events})
}

func PublicEventShow(r *web.Request) *web.Response {
	event, err := model.Query[models.Event]().
		Where("slug", "=", r.PathValue("slug")).
		WhereNotIn("status", []string{string(models.EventDraft), string(models.EventArchived)}).
		With("chapter", "ticket_types").
		First(r)
	if err != nil {
		return web.Abort(404)
	}

	registered := false
	member := false
	if user := models.CurrentUser(r.Context()); user != nil {
		member = auth.Authorize(r, policies.ActiveMember()) == nil
		registered, _ = model.Query[models.EventRegistration]().
			Where("event_id", "=", event.ID).
			Where("user_id", "=", user.ID).
			Exists(r)
	}

	return inertia.Render("Public/EventDetail", inertia.Props{
		"event":      event,
		"registered": registered,
		"member":     member,
	})
}

func RegisterForEvent(r *web.Request) *web.Response {
	event, err := model.Query[models.Event]().
		Where("slug", "=", r.PathValue("slug")).
		WhereNotIn("status", []string{string(models.EventDraft), string(models.EventArchived)}).
		First(r)
	if err != nil {
		return web.Abort(404)
	}

	res := eventhandlers.Register(r, &event)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/events/"+event.Slug).With("status", "Your registration has been recorded.")
}

func PublicChapters(r *web.Request) *web.Response {
	chapters, err := model.Query[models.Chapter]().
		Where("status", "=", "active").
		OrderBy("country").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, 0, len(chapters))
	for _, chapter := range chapters {
		members, err := db.Table("chapter_memberships").
			Where("chapter_id", "=", chapter.ID).
			Where("status", "=", "active").
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		rows = append(rows, map[string]any{
			"id":          chapter.ID,
			"name":        chapter.Name,
			"slug":        chapter.Slug,
			"type":        chapter.Type,
			"country":     chapter.Country,
			"city":        chapter.City,
			"description": chapter.Description,
			"members":     members,
		})
	}

	return inertia.Render("Public/Chapters", inertia.Props{"chapters": rows})
}

func PublicChapterShow(r *web.Request) *web.Response {
	chapter, err := model.Query[models.Chapter]().
		Where("slug", "=", r.PathValue("slug")).
		Where("status", "=", "active").
		First(r)
	if err != nil {
		return web.Abort(404)
	}

	members, err := model.Query[models.ChapterMembership]().
		Where("chapter_id", "=", chapter.ID).
		Where("status", "=", "active").
		Where("role", "=", "lead").
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	leaders := make([]map[string]string, 0, len(members))
	for _, member := range members {
		name := "Chapter lead"
		if member.User != nil {
			name = member.User.Name
		}
		leaders = append(leaders, map[string]string{"name": name, "role": member.Role})
	}

	count, err := db.Table("chapter_memberships").
		Where("chapter_id", "=", chapter.ID).
		Where("status", "=", "active").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.Event]().
		Where("chapter_id", "=", chapter.ID).
		WhereNotIn("status", []string{string(models.EventDraft), string(models.EventArchived)}).
		Where("starts_at", ">=", date.Now(r).AddDate(0, 0, -30)).
		OrderBy("starts_at").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Public/ChapterDetail", inertia.Props{
		"chapter": chapter,
		"leaders": leaders,
		"members": count,
		"events":  events,
	})
}

func ContactPage(r *web.Request) *web.Response {
	return inertia.Render("Public/Contact", inertia.Props{})
}

func ContactSubmit(r *web.Request) *web.Response {
	res := publicsite.Contact(r)
	if res.Status >= 400 {
		return res
	}

	return web.Back().With("status", "Thank you. The association will respond by email.")
}
