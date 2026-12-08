// Package cms implements developer-free website content: pages, articles,
// media, announcements, menus, and the homepage composition (PA-19).
package cms

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

type PageRequest struct {
	Title          string `json:"title"`
	Slug           string `json:"slug" transform:"lowercase"`
	Body           string `json:"body"`
	SEOTitle       string `json:"seo_title"`
	SEODescription string `json:"seo_description"`
}

func (f *PageRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Slug, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(100000)),
		rule.Field(&f.SEOTitle, rule.Max(200)),
		rule.Field(&f.SEODescription, rule.Max(500)),
	)
}

func Pages(r *web.Request) *web.Response {
	query := model.Query[models.CMSPage]().OrderByDesc("created_at")
	if !contentManager(r) {
		query = query.Where("status", "=", "published")
	}

	pages, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pages)
}

func ShowPage(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.CMSPage](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	if page.Status != "published" && !contentManager(r) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Page not found.")})
	}

	return web.JSON(page)
}

func StorePage(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PageRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	slug := form.Slug
	if slug == "" {
		slug = support.Slug(form.Title)
	}

	page := models.CMSPage{
		Title:          form.Title,
		Slug:           slug,
		Body:           form.Body,
		AuthorID:       user.ID,
		SEOTitle:       optional(form.SEOTitle),
		SEODescription: optional(form.SEODescription),
	}
	if err := model.Create(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.Created(page)
}

func UpdatePage(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	page, err := model.FromRoute[models.CMSPage](r, "page")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PageRequest]()
	if err != nil {
		return web.Fail(err)
	}

	page.Title = form.Title
	if form.Slug != "" {
		page.Slug = form.Slug
	}
	page.Body = form.Body
	page.SEOTitle = optional(form.SEOTitle)
	page.SEODescription = optional(form.SEODescription)
	if err := model.Save(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

func PublishPage(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	page, err := model.FromRoute[models.CMSPage](r, "page")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	page.Status = "published"
	page.PublishedAt = &now
	if err := model.Save(r, &page); err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

type ArticleRequest struct {
	Title    string `json:"title"`
	Slug     string `json:"slug" transform:"lowercase"`
	Excerpt  string `json:"excerpt"`
	Body     string `json:"body"`
	Category string `json:"category"`
}

func (f *ArticleRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Slug, rule.Max(200)),
		rule.Field(&f.Excerpt, rule.Max(1000)),
		rule.Field(&f.Body, rule.Required, rule.Max(100000)),
		rule.Field(&f.Category, rule.Max(100)),
	)
}

func Articles(r *web.Request) *web.Response {
	query := model.Query[models.CMSArticle]().OrderByDesc("created_at")
	if !contentManager(r) {
		query = query.Where("status", "=", "published")
	}

	articles, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(articles)
}

func ShowArticle(r *web.Request) *web.Response {
	article, err := model.FromRoute[models.CMSArticle](r, "article")
	if err != nil {
		return web.Fail(err)
	}
	if article.Status != "published" && !contentManager(r) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Article not found.")})
	}

	return web.JSON(article)
}

func StoreArticle(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ArticleRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	slug := form.Slug
	if slug == "" {
		slug = support.Slug(form.Title)
	}

	article := models.CMSArticle{
		Title:    form.Title,
		Slug:     slug,
		Excerpt:  optional(form.Excerpt),
		Body:     form.Body,
		Category: optional(form.Category),
		AuthorID: user.ID,
	}
	if err := model.Create(r, &article); err != nil {
		return web.Fail(err)
	}

	return web.Created(article)
}

func PublishArticle(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	article, err := model.FromRoute[models.CMSArticle](r, "article")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	article.Status = "published"
	article.PublishedAt = &now
	if err := model.Save(r, &article); err != nil {
		return web.Fail(err)
	}

	return web.JSON(article)
}

type MediaRequest struct {
	File      *web.Upload `json:"file"`
	Path      string      `json:"path"`
	Name      string      `json:"name"`
	MimeType  string      `json:"mime_type"`
	SizeBytes int64       `json:"size_bytes"`
}

func (f *MediaRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.File, rule.Max(10240)),
		rule.Field(&f.Path, rule.Max(1000)),
		rule.Field(&f.Name, rule.Max(300)),
		rule.Field(&f.MimeType, rule.Max(100)),
	)
}

func Media(r *web.Request) *web.Response {
	media, err := model.Query[models.CMSMedia]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(media)
}

func StoreMedia(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MediaRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	path := form.Path
	name := form.Name
	mimeType := form.MimeType
	size := form.SizeBytes
	if form.File != nil {
		stored, err := form.File.Store(r, storage.Use("public"), "media")
		if err != nil {
			return web.Fail(err)
		}
		path = stored
		name = form.File.Name
		mimeType = form.File.ContentType()
		size = form.File.Size
	}
	if path == "" || name == "" {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Attach a file or provide a media path.")})
	}
	item := models.CMSMedia{
		Path:       path,
		Name:       name,
		MimeType:   mimeType,
		SizeBytes:  size,
		UploadedBy: user.ID,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func DestroyMedia(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.CMSMedia](r, "media")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type AnnouncementRequest struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Audience string `json:"audience"`
}

func (f *AnnouncementRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
		rule.Field(&f.Audience, rule.Max(50)),
	)
}

func Announcements(r *web.Request) *web.Response {
	query := model.Query[models.CMSAnnouncement]().OrderByDesc("created_at")
	if !contentManager(r) {
		query = query.Where("status", "=", "published")
	}

	announcements, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(announcements)
}

func StoreAnnouncement(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AnnouncementRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	audience := form.Audience
	if audience == "" {
		audience = "all"
	}
	announcement := models.CMSAnnouncement{
		Title:     form.Title,
		Body:      form.Body,
		Audience:  audience,
		CreatedBy: user.ID,
	}
	if err := model.Create(r, &announcement); err != nil {
		return web.Fail(err)
	}

	return web.Created(announcement)
}

func PublishAnnouncement(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	announcement, err := model.FromRoute[models.CMSAnnouncement](r, "announcement")
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	announcement.Status = "published"
	announcement.PublishedAt = &now
	if err := model.Save(r, &announcement); err != nil {
		return web.Fail(err)
	}

	return web.JSON(announcement)
}

type MenuRequest struct {
	Label     string `json:"label"`
	URL       string `json:"url"`
	Location  string `json:"location"`
	SortOrder int64  `json:"sort_order"`
}

func (f *MenuRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.URL, rule.Required, rule.Max(500)),
		rule.Field(&f.Location, rule.Max(50)),
	)
}

func Menus(r *web.Request) *web.Response {
	items, err := model.Query[models.CMSMenuItem]().
		Where("is_active", "=", true).
		OrderBy("location").
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func StoreMenuItem(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MenuRequest]()
	if err != nil {
		return web.Fail(err)
	}

	location := form.Location
	if location == "" {
		location = "header"
	}
	item := models.CMSMenuItem{
		Label:     form.Label,
		URL:       form.URL,
		Location:  location,
		SortOrder: form.SortOrder,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

// Homepage composes the public landing page from published content and
// featured alumni without exposing private profile data.
func Homepage(r *web.Request) *web.Response {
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

	featured, err := model.Query[models.AlumniProfile]().
		Where("featured", "=", true).
		Where("is_directory_visible", "=", true).
		With("user").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"articles":      articles,
		"announcements": announcements,
		"featured":      featured,
	})
}

func requireContent(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("content_editor", "content_administrator", "super_administrator", "general_secretary"))
}

func contentManager(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("content_editor", "content_administrator", "super_administrator", "general_secretary")) == nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
