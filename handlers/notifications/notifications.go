// Package notifications implements in-app notifications, per-channel
// preferences, templates, and delivery logs (PA-20).
package notifications

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	items, err := model.Query[models.Notification]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unread, err := model.Query[models.Notification]().
		Where("user_id", "=", user.ID).
		WhereNull("read_at").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"notifications": items, "unread": unread})
}

func Read(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	notification, err := model.FromRoute[models.Notification](r, "notification")
	if err != nil {
		return web.Fail(err)
	}
	if notification.UserID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Notification not found.")})
	}
	if notification.ReadAt == nil {
		now := date.Now(r)
		notification.ReadAt = &now
		if err := model.Save(r, &notification); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(notification)
}

func ReadAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	_, err := model.Query[models.Notification]().
		Where("user_id", "=", user.ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": now})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type PreferencesRequest struct {
	Preferences []Preference `json:"preferences"`
}

type Preference struct {
	Category string `json:"category"`
	Channel  string `json:"channel"`
	Enabled  bool   `json:"enabled"`
}

func (f *PreferencesRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Preferences, rule.Required),
	)
}

func Preferences(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	preferences, err := model.Query[models.NotificationPreference]().
		Where("user_id", "=", user.ID).
		OrderBy("category").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(preferences)
}

func UpdatePreferences(r *web.Request) *web.Response {
	form, err := r.Validate[PreferencesRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	for _, preference := range form.Preferences {
		row, _, err := model.FirstOrCreate[models.NotificationPreference](r,
			db.Values{"user_id": user.ID, "category": preference.Category, "channel": preference.Channel},
			db.Values{"enabled": preference.Enabled},
		)
		if err != nil {
			return web.Fail(err)
		}
		if row.Enabled != preference.Enabled {
			row.Enabled = preference.Enabled
			if err := model.Save(r, &row); err != nil {
				return web.Fail(err)
			}
		}
	}

	return Preferences(r)
}

type TemplateRequest struct {
	Key     string `json:"key"`
	Channel string `json:"channel"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (f *TemplateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(150)),
		rule.Field(&f.Channel, rule.In("email", "in_app", "sms", "push")),
		rule.Field(&f.Subject, rule.Required, rule.Max(300)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
	)
}

func Templates(r *web.Request) *web.Response {
	if err := requireNotificationAdmin(r); err != nil {
		return web.Fail(err)
	}

	templates, err := model.Query[models.NotificationTemplate]().OrderBy("key").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(templates)
}

func StoreTemplate(r *web.Request) *web.Response {
	if err := requireNotificationAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TemplateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	channel := form.Channel
	if channel == "" {
		channel = "email"
	}
	template := models.NotificationTemplate{
		Key:     form.Key,
		Channel: channel,
		Subject: form.Subject,
		Body:    form.Body,
	}
	if err := model.Create(r, &template); err != nil {
		return web.Fail(err)
	}

	return web.Created(template)
}

func Deliveries(r *web.Request) *web.Response {
	if err := requireNotificationAdmin(r); err != nil {
		return web.Fail(err)
	}

	deliveries, err := model.Query[models.NotificationDelivery]().
		OrderByDesc("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(deliveries)
}

func RetryDelivery(r *web.Request) *web.Response {
	if err := requireNotificationAdmin(r); err != nil {
		return web.Fail(err)
	}

	delivery, err := model.FromRoute[models.NotificationDelivery](r, "delivery")
	if err != nil {
		return web.Fail(err)
	}
	if delivery.Status != "failed" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a failed delivery can be retried.")})
	}

	delivery.Status = "queued"
	delivery.Error = nil
	if err := model.Save(r, &delivery); err != nil {
		return web.Fail(err)
	}

	return web.JSON(delivery)
}

func requireNotificationAdmin(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("super_administrator", "general_secretary", "content_administrator"))
}
