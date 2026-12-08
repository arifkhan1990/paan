// Package moderation implements the community moderation queue (PA-08,
// PA-09): reports are reviewed by moderators, never by the reporter.
package moderation

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("community_moderator", "super_administrator", "association_president")); err != nil {
		return web.Fail(err)
	}

	reports, err := model.Query[models.ContentReport]().
		Where("status", "=", "open").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(reports)
}

func Resolve(r *web.Request) *web.Response {
	return decide(r, "resolved")
}

func Dismiss(r *web.Request) *web.Response {
	return decide(r, "dismissed")
}

func decide(r *web.Request, status string) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("community_moderator", "super_administrator", "association_president")); err != nil {
		return web.Fail(err)
	}

	report, err := model.FromRoute[models.ContentReport](r, "report")
	if err != nil {
		return web.Fail(err)
	}
	if report.Status != "open" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This report is already closed.")})
	}

	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	report.Status = status
	report.ResolvedBy = &user.ID
	report.ResolvedAt = &now

	if err := model.Save(r, &report); err != nil {
		return web.Fail(err)
	}

	if status == "resolved" {
		switch report.ReportableType {
		case "post":
			_, err = model.Query[models.Post]().
				Where("id", "=", report.ReportableID).
				Update(r, map[string]any{"status": string(models.PostRemoved)})
		}
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(report)
}
