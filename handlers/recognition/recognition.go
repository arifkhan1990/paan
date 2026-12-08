// Package recognition implements alumni achievements, awards, and nominations
// with an approval workflow (PA-21).
package recognition

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type AchievementRequest struct {
	Title       string `json:"title"`
	Type        string `json:"type"`
	Description string `json:"description"`
	AchievedAt  string `json:"achieved_at"`
}

func (f *AchievementRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Type, rule.Required, rule.Max(50)),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

func Achievements(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	query := model.Query[models.Achievement]().With("user").OrderByDesc("created_at")
	if !reviewer(r) {
		query = query.WhereGroup(func(q *model.Builder[models.Achievement]) *model.Builder[models.Achievement] {
			return q.Where("status", "=", "approved").OrWhere("user_id", "=", user.ID)
		})
	}

	achievements, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(achievements)
}

func StoreAchievement(r *web.Request) *web.Response {
	form, err := r.Validate[AchievementRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	achievement := models.Achievement{
		UserID:      user.ID,
		Title:       form.Title,
		Type:        form.Type,
		Description: optional(form.Description),
	}
	if parsed, err := date.Parse(form.AchievedAt); err == nil {
		achievement.AchievedAt = &parsed
	}

	if err := model.Create(r, &achievement); err != nil {
		return web.Fail(err)
	}

	return web.Created(achievement)
}

func ApproveAchievement(r *web.Request) *web.Response {
	return decideAchievement(r, "approved")
}

func RejectAchievement(r *web.Request) *web.Response {
	return decideAchievement(r, "rejected")
}

func decideAchievement(r *web.Request, status string) *web.Response {
	if err := requireReviewer(r); err != nil {
		return web.Fail(err)
	}

	achievement, err := model.FromRoute[models.Achievement](r, "achievement")
	if err != nil {
		return web.Fail(err)
	}
	if achievement.Status != "pending" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This achievement is already decided.")})
	}

	user := models.CurrentUser(r.Context())
	achievement.Status = status
	achievement.ApprovedBy = &user.ID
	if err := model.Save(r, &achievement); err != nil {
		return web.Fail(err)
	}

	return web.JSON(achievement)
}

type AwardRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Year        int64  `json:"year"`
}

func (f *AwardRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(5000)),
		rule.Field(&f.Year, rule.Required),
	)
}

func Awards(r *web.Request) *web.Response {
	query := model.Query[models.Award]().OrderByDesc("year")
	if !reviewer(r) {
		query = query.WhereIn("status", []string{"active", "closed"})
	}

	awards, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(awards)
}

func StoreAward(r *web.Request) *web.Response {
	if err := requireReviewer(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AwardRequest]()
	if err != nil {
		return web.Fail(err)
	}

	award := models.Award{
		Name:        form.Name,
		Description: optional(form.Description),
		Year:        form.Year,
		Status:      "active",
	}
	if err := model.Create(r, &award); err != nil {
		return web.Fail(err)
	}

	return web.Created(award)
}

type NominationRequest struct {
	AwardID   string `json:"award_id"`
	NomineeID int64  `json:"nominee_id"`
	Reason    string `json:"reason"`
}

func (f *NominationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AwardID, rule.Required, rule.UUID),
		rule.Field(&f.NomineeID, rule.Required),
		rule.Field(&f.Reason, rule.Required, rule.Max(5000)),
	)
}

func Nominations(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	query := model.Query[models.Nomination]().With("nominee").OrderByDesc("created_at")
	if !reviewer(r) {
		query = query.WhereGroup(func(q *model.Builder[models.Nomination]) *model.Builder[models.Nomination] {
			return q.Where("nominator_id", "=", user.ID).OrWhere("nominee_id", "=", user.ID)
		})
	}

	nominations, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(nominations)
}

func StoreNomination(r *web.Request) *web.Response {
	form, err := r.Validate[NominationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if form.NomineeID == user.ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot nominate yourself.")})
	}

	award, err := model.Query[models.Award]().Where("id", "=", form.AwardID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if award.Status != "active" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Nominations are closed for this award.")})
	}

	nomination := models.Nomination{
		AwardID:     award.ID,
		NomineeID:   form.NomineeID,
		NominatorID: user.ID,
		Reason:      form.Reason,
	}
	if err := model.Create(r, &nomination); err != nil {
		return web.Fail(err)
	}

	return web.Created(nomination)
}

type DecisionRequest struct {
	Status string `json:"status"`
}

func (f *DecisionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("approved", "rejected")),
	)
}

func DecideNomination(r *web.Request) *web.Response {
	if err := requireReviewer(r); err != nil {
		return web.Fail(err)
	}

	nomination, err := model.FromRoute[models.Nomination](r, "nomination")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DecisionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if nomination.Status != "pending" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This nomination is already decided.")})
	}

	user := models.CurrentUser(r.Context())
	nomination.Status = form.Status
	nomination.DecidedBy = &user.ID
	if err := model.Save(r, &nomination); err != nil {
		return web.Fail(err)
	}

	if nomination.Status == "approved" {
		achievement := models.Achievement{
			UserID: nominatee(nomination.NomineeID),
			Title:  "Award nomination approved",
			Type:   "award",
			Status: "approved",
		}
		achievement.ApprovedBy = &user.ID
		_ = model.Create(r, &achievement)
	}

	return web.JSON(nomination)
}

func requireReviewer(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("association_president", "general_secretary", "super_administrator", "content_administrator"))
}

func reviewer(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("association_president", "general_secretary", "super_administrator", "content_administrator")) == nil
}

func nominatee(userID int64) int64 {
	return userID
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
