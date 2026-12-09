package models

import "time"
import "uuid"

import "go.laravel.com/db"

func (CMSPage) TableName() string { return "cms_pages" }

func (CMSArticle) TableName() string { return "cms_articles" }

func (CMSMedia) TableName() string { return "cms_media" }

func (CMSAnnouncement) TableName() string { return "cms_announcements" }

func (CMSMenu) TableName() string { return "cms_menus" }

type CMSPage struct {
	ID             uuid.UUID  `json:"id"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	Body           string     `json:"body"`
	Status         string     `json:"status" db:",default"`
	PublishedAt    *time.Time `json:"published_at"`
	AuthorID       int64      `json:"author_id"`
	SEOTitle       *string    `json:"seo_title"`
	SEODescription *string    `json:"seo_description"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CMSArticle struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Excerpt     *string    `json:"excerpt"`
	Body        string     `json:"body"`
	Category    *string    `json:"category"`
	Status      string     `json:"status" db:",default"`
	PublishedAt *time.Time `json:"published_at"`
	AuthorID    int64      `json:"author_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CMSMedia struct {
	ID         uuid.UUID `json:"id"`
	Path       string    `json:"path"`
	Name       string    `json:"name"`
	MimeType   string    `json:"mime_type"`
	SizeBytes  int64     `json:"size_bytes"`
	UploadedBy int64     `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

type CMSAnnouncement struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	Audience    string     `json:"audience" db:",default"`
	Status      string     `json:"status" db:",default"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedBy   int64      `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CMSMenu is a named navigation menu (primary, footer, …) whose ordered
// items with audience visibility are stored as one JSON document so a menu
// is replaced atomically (openapi Menu / cmsMenuUpdate).
type CMSMenu struct {
	ID        uuid.UUID                 `json:"id"`
	Key       string                    `json:"key"`
	Items     db.JSON[[]map[string]any] `json:"items"`
	CreatedAt time.Time                 `json:"created_at"`
	UpdatedAt time.Time                 `json:"updated_at"`
}
