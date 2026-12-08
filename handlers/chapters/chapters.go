// Package chapters implements country and city alumni chapters, membership
// requests, and chapter leadership (PA-12).
package chapters

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

type StoreRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Country     string `json:"country" transform:"uppercase"`
	City        string `json:"city"`
	Description string `json:"description"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Type, rule.In("country", "city", "interest")),
		rule.Field(&f.Country, rule.Required, rule.Max(2)),
		rule.Field(&f.City, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(4000)),
	)
}

func Index(r *web.Request) *web.Response {
	chapters, err := model.Query[models.Chapter]().
		WhereIn("status", []string{"pending", "active"}).
		OrderBy("country").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(chapters)
}

func Show(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.ChapterMembership]().
		Where("chapter_id", "=", chapter.ID).
		Where("status", "=", "active").
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"chapter": chapter, "members": members})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	kind := form.Type
	if kind == "" {
		kind = "country"
	}
	status := "pending"
	if manager(r) {
		status = "active"
	}

	chapter := models.Chapter{
		Name:        form.Name,
		Slug:        support.Slug(form.Name),
		Type:        kind,
		Country:     form.Country,
		City:        optional(form.City),
		Description: optional(form.Description),
		Status:      status,
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &chapter); err != nil {
		return web.Fail(err)
	}

	membership := models.ChapterMembership{
		ChapterID: chapter.ID,
		UserID:    user.ID,
		Role:      "lead",
		Status:    "active",
	}
	if err := model.Create(r, &membership); err != nil {
		return web.Fail(err)
	}

	return web.Created(chapter)
}

func Update(r *web.Request) *web.Response {
	chapter, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	chapter.Name = form.Name
	if form.Type != "" {
		chapter.Type = form.Type
	}
	chapter.Country = form.Country
	chapter.City = optional(form.City)
	chapter.Description = optional(form.Description)
	if err := model.Save(r, chapter); err != nil {
		return web.Fail(err)
	}

	return web.JSON(chapter)
}

func Memberships(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.ChapterMembership]().
		Where("chapter_id", "=", chapter.ID).
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(members)
}

func Join(r *web.Request) *web.Response {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return web.Fail(err)
	}
	if chapter.Status == "suspended" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This chapter is suspended.")})
	}

	user := models.CurrentUser(r.Context())
	membership, _, err := model.FirstOrCreate[models.ChapterMembership](r,
		db.Values{"chapter_id": chapter.ID, "user_id": user.ID},
		db.Values{"role": "member", "status": "pending"},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(membership)
}

func ApproveMembership(r *web.Request) *web.Response {
	chapter, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.ChapterMembership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.ChapterID != chapter.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Membership not found.")})
	}

	membership.Status = "active"
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}

	return web.JSON(membership)
}

type LeadershipRequest struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}

func (f *LeadershipRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Role, rule.In("member", "lead")),
	)
}

func StoreLeadership(r *web.Request) *web.Response {
	chapter, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[LeadershipRequest]()
	if err != nil {
		return web.Fail(err)
	}

	membership, _, err := model.FirstOrCreate[models.ChapterMembership](r,
		db.Values{"chapter_id": chapter.ID, "user_id": form.UserID},
		db.Values{"role": form.Role, "status": "active"},
	)
	if err != nil {
		return web.Fail(err)
	}
	if membership.Role != form.Role || membership.Status != "active" {
		membership.Role = form.Role
		membership.Status = "active"
		if err := model.Save(r, &membership); err != nil {
			return web.Fail(err)
		}
	}

	return web.Created(membership)
}

func DestroyLeadership(r *web.Request) *web.Response {
	chapter, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = model.Query[models.ChapterMembership]().
		Where("chapter_id", "=", chapter.ID).
		Where("id", "=", r.PathValue("leadership")).
		Update(r, db.Values{"role": "member"})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func managed(r *web.Request) (*models.Chapter, error) {
	chapter, err := model.FromRoute[models.Chapter](r, "chapter")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if chapter.CreatedBy == user.ID || manager(r) {
		return &chapter, nil
	}

	count, err := db.Table("chapter_memberships").
		Where("chapter_id", "=", chapter.ID).
		Where("user_id", "=", user.ID).
		Where("role", "=", "lead").
		Where("status", "=", "active").
		Count(r)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &chapter, nil
	}

	return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Chapter not found.")}
}

func manager(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("chapter_coordinator", "super_administrator", "association_president")) == nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
