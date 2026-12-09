// Package cms implements developer-free website content: pages, articles,
// media, announcements, menus, and the homepage composition (PA-19).
package cms

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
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

// DestroyPage removes a draft page only; published content must be archived
// first (openapi cmsPageDestroy).
func DestroyPage(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	page, err := model.FromRoute[models.CMSPage](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	if page.Status == "published" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Unpublish the page before deleting it.")})
	}
	if _, err := db.Table("cms_pages").Where("id", "=", page.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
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

func UpdateArticle(r *web.Request) *web.Response {
	if err := requireContent(r); err != nil {
		return web.Fail(err)
	}

	article, err := model.FromRoute[models.CMSArticle](r, "article")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ArticleRequest]()
	if err != nil {
		return web.Fail(err)
	}

	article.Title = form.Title
	if form.Slug != "" {
		article.Slug = form.Slug
	}
	article.Excerpt = optional(form.Excerpt)
	article.Body = form.Body
	article.Category = optional(form.Category)
	if err := model.Save(r, &article); err != nil {
		return web.Fail(err)
	}

	return web.JSON(article)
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

// MenuRequest replaces one named menu's items in a single write so the
// navigation can never be left half-updated (openapi cmsMenuUpdate).
type MenuRequest struct {
	Key   string           `json:"key"`
	Items []map[string]any `json:"items"`
}

func (f *MenuRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(40)),
		rule.Field(&f.Items, rule.Required),
	)
}

var menuAudiences = []string{"public", "verified_members", "staff"}

// Menus returns the navigation trimmed to what the caller may see: guests
// get public links, signed-in members also get member-portal links, and
// staff see everything (openapi cmsMenuIndex, security: []).
func Menus(r *web.Request) *web.Response {
	menus, err := model.Query[models.CMSMenu]().OrderBy("key").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	audience := "public"
	if models.CurrentUser(r.Context()) != nil {
		audience = "verified_members"
	}
	if contentManager(r) {
		audience = "staff"
	}

	rank := map[string]int{"public": 0, "verified_members": 1, "staff": 2}
	visible := make([]map[string]any, 0, len(menus))
	for _, menu := range menus {
		items := make([]map[string]any, 0, len(menu.Items.V))
		for _, item := range menu.Items.V {
			itemAudience, _ := item["visible_to"].(string)
			if itemAudience == "" {
				itemAudience = "public"
			}
			if rank[itemAudience] <= rank[audience] {
				items = append(items, item)
			}
		}
		visible = append(visible, map[string]any{
			"id": menu.ID, "key": menu.Key, "items": items,
		})
	}

	return web.JSON(visible)
}

// UpdateMenus replaces every item of one named menu (openapi cmsMenuUpdate).
func UpdateMenus(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("cms.menu.manage")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MenuRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := validateMenuItems(form.Items); len(errs) > 0 {
		return web.Fail(validationError(errs))
	}

	value := db.NewJSON(form.Items)
	menu, _, err := model.FirstOrCreate[models.CMSMenu](r,
		db.Values{"key": form.Key},
		db.Values{"items": value},
	)
	if err != nil {
		return web.Fail(err)
	}
	menu.Items = value
	if err := model.Save(r, &menu); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id": menu.ID, "key": menu.Key, "items": form.Items,
	})
}

func validateMenuItems(items []map[string]any) map[string]any {
	errs := map[string]any{}
	for i, item := range items {
		field := fmt.Sprintf("items[%d]", i)

		label, _ := item["label"].(string)
		switch {
		case strings.TrimSpace(label) == "":
			errs[field+".label"] = []string{"The label field is required."}
		case len(label) > 80:
			errs[field+".label"] = []string{"The label field may not be greater than 80 characters."}
		}

		url, _ := item["url"].(string)
		switch {
		case strings.TrimSpace(url) == "":
			errs[field+".url"] = []string{"The url field is required."}
		case len(url) > 500:
			errs[field+".url"] = []string{"The url field may not be greater than 500 characters."}
		}

		audience, _ := item["visible_to"].(string)
		if !slices.Contains(menuAudiences, audience) {
			errs[field+".visible_to"] = []string{"The visible_to field must be one of public, verified_members, staff."}
		}
	}
	return errs
}

// validationError reports manual field failures in the same envelope
// r.Validate produces (api-conventions.md §3: VALIDATION_FAILED with
// details.errors).
func validationError(fields map[string]any) error {
	return &support.APIError{
		Status:  http.StatusUnprocessableEntity,
		Code:    "VALIDATION_FAILED",
		Message: "The given data was invalid.",
		Details: map[string]any{"errors": fields},
	}
}

const homepageSettingKey = "cms.homepage"

var homepageSectionTypes = []string{
	"hero", "stats", "news", "events", "directory_preview", "donation_cta", "testimonials",
}

type HomepageSection struct {
	Type     string         `json:"type"`
	Title    *string        `json:"title"`
	Enabled  bool           `json:"enabled"`
	Order    int64          `json:"order"`
	Settings map[string]any `json:"settings,omitempty"`
}

type HomepageRequest struct {
	Sections []HomepageSection `json:"sections"`
}

func (f *HomepageRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Sections, rule.Required))
}

// Homepage returns the editor-composed section layout of the public landing
// page. Until someone saves a layout the page simply has no sections
// (openapi cmsHomepageShow, security: []).
func Homepage(r *web.Request) *web.Response {
	setting, err := model.Query[models.SystemSetting]().Where("key", "=", homepageSettingKey).First(r)
	if db.IsNotFound(err) {
		return web.JSON(map[string]any{"sections": []HomepageSection{}})
	}
	if err != nil {
		return web.Fail(err)
	}

	sections, ok := setting.Value.V["sections"]
	if !ok {
		sections = []HomepageSection{}
	}

	return web.JSON(map[string]any{
		"sections":   sections,
		"updated_at": setting.UpdatedAt,
	})
}

// UpdateHomepage replaces the whole section layout in one write so the
// landing page is never composed from a half-saved configuration
// (openapi cmsHomepageUpdate).
func UpdateHomepage(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("cms.homepage.manage")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[HomepageRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if errs := validateHomepageSections(form.Sections); len(errs) > 0 {
		return web.Fail(validationError(errs))
	}

	user := models.CurrentUser(r.Context())
	value := db.NewJSON(map[string]any{"sections": form.Sections})
	setting, _, err := model.FirstOrCreate[models.SystemSetting](r,
		db.Values{"key": homepageSettingKey},
		db.Values{"value": value, "updated_by": user.ID},
	)
	if err != nil {
		return web.Fail(err)
	}
	setting.Value = value
	setting.UpdatedBy = &user.ID
	if err := model.Save(r, &setting); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"sections":   form.Sections,
		"updated_at": setting.UpdatedAt,
	})
}

func validateHomepageSections(sections []HomepageSection) map[string]any {
	errs := map[string]any{}
	for i, section := range sections {
		field := fmt.Sprintf("sections[%d]", i)
		if !slices.Contains(homepageSectionTypes, section.Type) {
			errs[field+".type"] = []string{"The type field must be one of hero, stats, news, events, directory_preview, donation_cta, testimonials."}
		}
		if section.Order < 0 {
			errs[field+".order"] = []string{"The order field must be at least 0."}
		}
		if section.Title != nil && len(*section.Title) > 200 {
			errs[field+".title"] = []string{"The title field may not be greater than 200 characters."}
		}
	}
	return errs
}

const seoSettingPrefix = "cms.seo"

var seoRobotsValues = []string{"index_follow", "index_nofollow", "noindex_follow", "noindex_nofollow"}

type SeoQuery struct {
	Path string `json:"path"`
}

type SeoSettingsRequest struct {
	Path            string         `json:"path"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	Canonical       string         `json:"canonical"`
	Robots          string         `json:"robots"`
	OgMediaID       string         `json:"og_media_id"`
	StructuredData  map[string]any `json:"structured_data"`
	SitemapIncluded *bool          `json:"sitemap_included"`
}

func (f *SeoSettingsRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Path, rule.Max(300)),
		rule.Field(&f.Title, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(320)),
		rule.Field(&f.Robots, rule.In(seoRobotsValues...)),
	)
}

func seoSettingKey(path string) string {
	if path == "" {
		return seoSettingPrefix
	}
	return seoSettingPrefix + ":" + path
}

// SeoShow returns the stored SEO defaults for one path, or the site-wide
// defaults when no path is given (openapi cmsSeoShow).
func SeoShow(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("cms.seo.view")); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[SeoQuery]()
	if err != nil {
		return web.Fail(err)
	}

	setting, err := model.Query[models.SystemSetting]().Where("key", "=", seoSettingKey(query.Path)).First(r)
	if db.IsNotFound(err) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("No SEO settings saved for that path.")})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(seoPayload(setting.Value.V))
}

// SeoUpdate saves the SEO defaults for one path, resolving the Open Graph
// image through its media asset (openapi cmsSeoUpdate).
func SeoUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("cms.seo.manage")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SeoSettingsRequest]()
	if err != nil {
		return web.Fail(err)
	}

	errs := map[string]any{}
	if form.Canonical != "" && !strings.HasPrefix(form.Canonical, "http://") && !strings.HasPrefix(form.Canonical, "https://") {
		errs["canonical"] = []string{"The canonical field must be an absolute http or https URL."}
	}

	ogImageURL := ""
	if form.OgMediaID != "" {
		media, err := model.Query[models.CMSMedia]().Find(r, form.OgMediaID)
		if db.IsNotFound(err) {
			errs["og_media_id"] = []string{"The selected og_media_id is invalid."}
		} else if err != nil {
			return web.Fail(err)
		} else {
			ogImageURL = media.Path
		}
	}
	if len(errs) > 0 {
		return web.Fail(validationError(errs))
	}

	sitemapIncluded := true
	if form.SitemapIncluded != nil {
		sitemapIncluded = *form.SitemapIncluded
	}
	stored := map[string]any{
		"path":             form.Path,
		"title":            form.Title,
		"description":      form.Description,
		"canonical":        form.Canonical,
		"robots":           form.Robots,
		"og_media_id":      form.OgMediaID,
		"og_image_url":     ogImageURL,
		"structured_data":  form.StructuredData,
		"sitemap_included": sitemapIncluded,
	}

	user := models.CurrentUser(r.Context())
	value := db.NewJSON(stored)
	setting, _, err := model.FirstOrCreate[models.SystemSetting](r,
		db.Values{"key": seoSettingKey(form.Path)},
		db.Values{"value": value, "updated_by": user.ID},
	)
	if err != nil {
		return web.Fail(err)
	}
	setting.Value = value
	setting.UpdatedBy = &user.ID
	if err := model.Save(r, &setting); err != nil {
		return web.Fail(err)
	}

	return web.JSON(seoPayload(stored))
}

// seoPayload shapes a stored SEO record to the contract's SeoSettings:
// absent values come back as null and robots and the sitemap flag fall back
// to their safe defaults.
func seoPayload(stored map[string]any) map[string]any {
	payload := map[string]any{
		"robots":           "index_follow",
		"sitemap_included": true,
	}
	for _, field := range []string{"path", "title", "description", "canonical", "og_image_url", "structured_data"} {
		payload[field] = nil
	}
	for _, field := range []string{"path", "title", "description", "canonical", "og_image_url"} {
		if text, ok := stored[field].(string); ok && text != "" {
			payload[field] = text
		}
	}
	if structured, ok := stored["structured_data"]; ok && structured != nil {
		payload["structured_data"] = structured
	}
	if robots, ok := stored["robots"].(string); ok && robots != "" {
		payload["robots"] = robots
	}
	if sitemap, ok := stored["sitemap_included"].(bool); ok {
		payload["sitemap_included"] = sitemap
	}
	return payload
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
