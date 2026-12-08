// Package groups implements community groups, membership, and group feeds
// (PA-08).
package groups

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreRequest struct {
	Name        string `json:"name"`
	Slug        string `json:"slug" transform:"lowercase"`
	Description string `json:"description"`
	Visibility  string `json:"visibility"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Slug, rule.Required, rule.Max(140)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Visibility, rule.In("public", "members", "private")),
	)
}

func Index(r *web.Request) *web.Response {
	groups, err := model.Query[models.CommunityGroup]().
		WhereIn("visibility", []string{"public", "members"}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(groups)
}

func Show(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.CommunityGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.CommunityMember]().
		Where("group_id", "=", group.ID).
		Where("status", "=", "active").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"group": group, "members": members})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	visibility := form.Visibility
	if visibility == "" {
		visibility = "members"
	}

	group := models.CommunityGroup{
		Name:        form.Name,
		Slug:        form.Slug,
		Description: optional(form.Description),
		Visibility:  visibility,
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &group); err != nil {
		return web.Fail(err)
	}

	owner := models.CommunityMember{
		GroupID: group.ID,
		UserID:  user.ID,
		Role:    "owner",
		Status:  "active",
	}
	if err := model.Create(r, &owner); err != nil {
		return web.Fail(err)
	}

	return web.Created(group)
}

func Update(r *web.Request) *web.Response {
	group, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	group.Name = form.Name
	group.Slug = form.Slug
	group.Description = optional(form.Description)
	if form.Visibility != "" {
		group.Visibility = form.Visibility
	}
	if err := model.Save(r, group); err != nil {
		return web.Fail(err)
	}

	return web.JSON(group)
}

func Destroy(r *web.Request) *web.Response {
	group, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, group); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Join(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.CommunityGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	status := "active"
	if group.Visibility == "private" {
		status = "pending"
	}

	member, _, err := model.FirstOrCreate[models.CommunityMember](r,
		db.Values{"group_id": group.ID, "user_id": user.ID},
		db.Values{"status": status, "role": "member"},
	)
	if err != nil {
		return web.Fail(err)
	}
	if member.Status != status {
		member.Status = status
		if err := model.Save(r, &member); err != nil {
			return web.Fail(err)
		}
	}

	return web.Created(member)
}

func Leave(r *web.Request) *web.Response {
	group, err := model.FromRoute[models.CommunityGroup](r, "group")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	_, err = model.Query[models.CommunityMember]().
		Where("group_id", "=", group.ID).
		Where("user_id", "=", user.ID).
		Where("role", "!=", "owner").
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func managed(r *web.Request) (*models.CommunityGroup, error) {
	group, err := model.FromRoute[models.CommunityGroup](r, "group")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if group.CreatedBy == user.ID {
		return &group, nil
	}

	count, err := db.Table("community_members").
		Where("group_id", "=", group.ID).
		Where("user_id", "=", user.ID).
		WhereIn("role", []string{"owner", "moderator"}).
		Count(r)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, &web.Error{Status: http.StatusForbidden, Err: errors.New("Only group managers can do that.")}
	}

	return &group, nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
