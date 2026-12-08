// Package mentorship implements mentor profiles, requests, matches, sessions,
// and feedback for alumni-to-alumni programmes (PA-11).
package mentorship

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProfileRequest struct {
	Headline    string `json:"headline"`
	Expertise   string `json:"expertise"`
	Capacity    *int64 `json:"capacity"`
	IsAvailable *bool  `json:"is_available"`
}

func (f *ProfileRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Headline, rule.Required, rule.Max(200)),
		rule.Field(&f.Expertise, rule.Required, rule.Max(4000)),
	)
}

func Mentors(r *web.Request) *web.Response {
	mentors, err := model.Query[models.MentorProfile]().
		Where("is_available", "=", true).
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(mentors)
}

func ShowMentor(r *web.Request) *web.Response {
	mentor, err := model.FromRoute[models.MentorProfile](r, "mentor")
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.MentorProfile]().
		Where("id", "=", mentor.ID).
		With("user").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func SaveProfile(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	profile, err := model.Query[models.MentorProfile]().
		Where("user_id", "=", user.ID).
		First(r)
	existing := err == nil
	if !existing {
		profile = models.MentorProfile{UserID: user.ID}
	}

	profile.Headline = form.Headline
	profile.Expertise = form.Expertise
	if form.Capacity != nil {
		profile.Capacity = *form.Capacity
	}
	if form.IsAvailable != nil {
		profile.IsAvailable = *form.IsAvailable
	}

	if !existing {
		if err := model.Create(r, &profile); err != nil {
			return web.Fail(err)
		}
		return web.Created(profile)
	}
	if err := model.Save(r, &profile); err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}

func Profile(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	profile, err := model.Query[models.MentorProfile]().Where("user_id", "=", user.ID).First(r)
	if err != nil {
		return web.JSON(map[string]any{"profile": nil})
	}

	return web.JSON(profile)
}

type RequestRequest struct {
	MentorID  int64  `json:"mentor_id"`
	FocusArea string `json:"focus_area"`
	Message   string `json:"message"`
}

func (f *RequestRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MentorID, rule.Required),
		rule.Field(&f.FocusArea, rule.Required, rule.Max(200)),
		rule.Field(&f.Message, rule.Max(4000)),
	)
}

func Requests(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	requests, err := model.Query[models.MentorshipRequest]().
		WhereGroup(func(q *model.Builder[models.MentorshipRequest]) *model.Builder[models.MentorshipRequest] {
			return q.Where("requester_id", "=", user.ID).OrWhere("mentor_id", "=", user.ID)
		}).
		With("requester", "mentor").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(requests)
}

func StoreRequest(r *web.Request) *web.Response {
	form, err := r.Validate[RequestRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if form.MentorID == user.ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot request mentorship from yourself.")})
	}

	active, err := model.Query[models.MentorshipRequest]().
		Where("requester_id", "=", user.ID).
		Where("mentor_id", "=", form.MentorID).
		WhereIn("status", []string{"pending", "accepted"}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if active {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You already have an open request with this mentor.")})
	}

	request := models.MentorshipRequest{
		RequesterID: user.ID,
		MentorID:    form.MentorID,
		FocusArea:   form.FocusArea,
		Message:     optional(form.Message),
	}
	if err := model.Create(r, &request); err != nil {
		return web.Fail(err)
	}

	return web.Created(request)
}

func AcceptRequest(r *web.Request) *web.Response {
	request, err := mentorRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	return accept(r, request)
}

func DeclineRequest(r *web.Request) *web.Response {
	request, err := mentorRequest(r)
	if err != nil {
		return web.Fail(err)
	}

	if request.Status != models.MentorshipPending {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This request is no longer pending.")})
	}

	now := date.Now(r)
	request.Status = models.MentorshipDeclined
	request.RespondedAt = &now
	if err := model.Save(r, request); err != nil {
		return web.Fail(err)
	}

	return web.JSON(request)
}

func Matches(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	matches, err := model.Query[models.MentorshipMatch]().
		WhereGroup(func(q *model.Builder[models.MentorshipMatch]) *model.Builder[models.MentorshipMatch] {
			return q.Where("mentor_id", "=", user.ID).OrWhere("mentee_id", "=", user.ID)
		}).
		With("mentor", "mentee", "sessions").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(matches)
}

func EndMatch(r *web.Request) *web.Response {
	match, err := participantMatch(r)
	if err != nil {
		return web.Fail(err)
	}
	if match.Status != "active" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This mentorship has already ended.")})
	}

	now := date.Now(r)
	match.Status = "ended"
	match.EndedAt = &now
	if err := model.Save(r, match); err != nil {
		return web.Fail(err)
	}

	return web.JSON(match)
}

type SessionRequest struct {
	Title           string `json:"title"`
	ScheduledAt     string `json:"scheduled_at"`
	DurationMinutes *int64 `json:"duration_minutes"`
	MeetingLink     string `json:"meeting_link"`
	Notes           string `json:"notes"`
}

func (f *SessionRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.ScheduledAt, rule.Required),
		rule.Field(&f.MeetingLink, rule.URL, rule.Max(2048)),
		rule.Field(&f.Notes, rule.Max(4000)),
	)
}

func Sessions(r *web.Request) *web.Response {
	match, err := participantMatch(r)
	if err != nil {
		return web.Fail(err)
	}

	sessions, err := model.Query[models.MentorshipSession]().
		Where("match_id", "=", match.ID).
		OrderBy("scheduled_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(sessions)
}

func StoreSession(r *web.Request) *web.Response {
	match, err := participantMatch(r)
	if err != nil {
		return web.Fail(err)
	}
	if match.Status != "active" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This mentorship has ended.")})
	}

	form, err := r.Validate[SessionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	scheduled, err := time.Parse(time.RFC3339, form.ScheduledAt)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("scheduled_at must be an RFC 3339 timestamp.")})
	}

	duration := int64(60)
	if form.DurationMinutes != nil && *form.DurationMinutes > 0 {
		duration = *form.DurationMinutes
	}

	session := models.MentorshipSession{
		MatchID:         match.ID,
		Title:           form.Title,
		ScheduledAt:     scheduled,
		DurationMinutes: duration,
		MeetingLink:     optional(form.MeetingLink),
		Notes:           optional(form.Notes),
	}
	if err := model.Create(r, &session); err != nil {
		return web.Fail(err)
	}

	return web.Created(session)
}

func CompleteSession(r *web.Request) *web.Response {
	session, err := participantSession(r)
	if err != nil {
		return web.Fail(err)
	}
	if session.Status != "scheduled" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a scheduled session can be completed.")})
	}

	session.Status = "completed"
	if err := model.Save(r, session); err != nil {
		return web.Fail(err)
	}

	return web.JSON(session)
}

type FeedbackRequest struct {
	Rating   int64  `json:"rating"`
	Comments string `json:"comments"`
}

func (f *FeedbackRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Rating, rule.Required),
		rule.Field(&f.Comments, rule.Max(4000)),
	)
}

func StoreFeedback(r *web.Request) *web.Response {
	session, err := participantSession(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FeedbackRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Rating < 1 || form.Rating > 5 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("rating must be between 1 and 5.")})
	}

	user := models.CurrentUser(r.Context())
	feedback := models.MentorshipFeedback{
		SessionID: session.ID,
		AuthorID:  user.ID,
		Rating:    form.Rating,
		Comments:  optional(form.Comments),
	}
	if err := model.Create(r, &feedback); err != nil {
		return web.Fail(err)
	}

	return web.Created(feedback)
}

func accept(r *web.Request, request *models.MentorshipRequest) *web.Response {
	if request.Status != models.MentorshipPending {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This request is no longer pending.")})
	}

	now := date.Now(r)
	request.Status = models.MentorshipAccepted
	request.RespondedAt = &now
	if err := model.Save(r, request); err != nil {
		return web.Fail(err)
	}

	match := models.MentorshipMatch{
		RequestID: request.ID,
		MentorID:  request.MentorID,
		MenteeID:  request.RequesterID,
		Status:    "active",
		StartedAt: &now,
	}
	if err := model.Create(r, &match); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"request": request, "match": match})
}

func mentorRequest(r *web.Request) (*models.MentorshipRequest, error) {
	request, err := model.FromRoute[models.MentorshipRequest](r, "request")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if request.MentorID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Mentorship request not found.")}
	}

	return &request, nil
}

func participantMatch(r *web.Request) (*models.MentorshipMatch, error) {
	match, err := model.FromRoute[models.MentorshipMatch](r, "match")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if match.MentorID != user.ID && match.MenteeID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Mentorship not found.")}
	}

	return &match, nil
}

func participantSession(r *web.Request) (*models.MentorshipSession, error) {
	session, err := model.FromRoute[models.MentorshipSession](r, "session")
	if err != nil {
		return nil, err
	}

	match, err := model.Query[models.MentorshipMatch]().Where("id", "=", session.MatchID).First(r)
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if match.MentorID != user.ID && match.MenteeID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Session not found.")}
	}

	return &session, nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
