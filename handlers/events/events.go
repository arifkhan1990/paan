// Package events implements event creation, registration, capacity and
// waiting lists, QR check-in, attendance, feedback, and certificates (PA-13).
package events

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/mails"
	"app/models"
	"app/policies"
	"app/support"
)

type EventRequest struct {
	ChapterID   string `json:"chapter_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	Timezone    string `json:"timezone"`
	Venue       string `json:"venue"`
	IsOnline    bool   `json:"is_online"`
	Capacity    *int64 `json:"capacity"`
}

func (f *EventRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(20000)),
		rule.Field(&f.Type, rule.In("reunion", "meetup", "seminar", "workshop", "webinar", "networking", "other")),
		rule.Field(&f.StartsAt, rule.Required),
		rule.Field(&f.Timezone, rule.Max(64)),
		rule.Field(&f.Venue, rule.Max(300)),
	)
}

type Filters struct {
	Q       string `json:"q"`
	Type    string `json:"type"`
	Chapter string `json:"chapter_id"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Event]().
		WhereNotIn("status", []string{"draft", "archived"}).
		Where("starts_at", ">=", date.Now(r).AddDate(0, 0, -30)).
		With("chapter", "ticket_types")

	if filters.Q != "" {
		like := "%" + filters.Q + "%"
		query = query.WhereGroup(func(x *model.Builder[models.Event]) *model.Builder[models.Event] {
			return x.WhereLike("title", like, false).OrWhereLike("description", like, false)
		})
	}
	if filters.Type != "" {
		query = query.Where("type", "=", filters.Type)
	}
	if filters.Chapter != "" {
		query = query.Where("chapter_id", "=", filters.Chapter)
	}

	events, err := query.OrderBy("starts_at").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(events)
}

func Show(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Event]().
		Where("id", "=", event.ID).
		With("chapter", "ticket_types").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EventRequest]()
	if err != nil {
		return web.Fail(err)
	}

	starts, err := time.Parse(time.RFC3339, form.StartsAt)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("starts_at must be an RFC 3339 timestamp.")})
	}

	user := models.CurrentUser(r.Context())
	kind := form.Type
	if kind == "" {
		kind = "meetup"
	}
	zone := form.Timezone
	if zone == "" {
		zone = "Asia/Dhaka"
	}

	event := models.Event{
		CreatedBy:   user.ID,
		Title:       form.Title,
		Slug:        support.Slug(form.Title) + "-" + uuid.New().String()[:8],
		Description: form.Description,
		Type:        kind,
		StartsAt:    starts,
		Timezone:    zone,
		Venue:       optional(form.Venue),
		IsOnline:    form.IsOnline,
		Capacity:    form.Capacity,
	}
	if form.ChapterID != "" {
		chapterID := uuid.MustParse(form.ChapterID)
		event.ChapterID = &chapterID
	}
	if ends, err := time.Parse(time.RFC3339, form.EndsAt); err == nil {
		event.EndsAt = &ends
	}

	if err := model.Create(r, &event); err != nil {
		return web.Fail(err)
	}

	return web.Created(event)
}

func Update(r *web.Request) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EventRequest]()
	if err != nil {
		return web.Fail(err)
	}

	event.Title = form.Title
	event.Description = form.Description
	if form.Type != "" {
		event.Type = form.Type
	}
	if form.Timezone != "" {
		event.Timezone = form.Timezone
	}
	event.Venue = optional(form.Venue)
	event.IsOnline = form.IsOnline
	event.Capacity = form.Capacity
	if starts, err := time.Parse(time.RFC3339, form.StartsAt); err == nil {
		event.StartsAt = starts
	}
	if ends, err := time.Parse(time.RFC3339, form.EndsAt); err == nil {
		event.EndsAt = &ends
	}

	if err := model.Save(r, event); err != nil {
		return web.Fail(err)
	}

	return web.JSON(event)
}

func Publish(r *web.Request) *web.Response {
	return transition(r, models.EventPublished)
}

func OpenRegistration(r *web.Request) *web.Response {
	return transition(r, models.EventRegistrationOpen)
}

func CloseRegistration(r *web.Request) *web.Response {
	return transition(r, models.EventRegistrationClosed)
}

func Complete(r *web.Request) *web.Response {
	return transition(r, models.EventCompleted)
}

func Cancel(r *web.Request) *web.Response {
	return transition(r, models.EventCancelled)
}

func Archive(r *web.Request) *web.Response {
	return transition(r, models.EventArchived)
}

type TicketRequest struct {
	Name     string          `json:"name"`
	Price    numeric.Decimal `json:"price"`
	Currency string          `json:"currency" transform:"uppercase"`
	Quantity *int64          `json:"quantity"`
}

func (f *TicketRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func StoreTicket(r *web.Request) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TicketRequest]()
	if err != nil {
		return web.Fail(err)
	}
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}

	ticket := models.EventTicketType{
		EventID:  event.ID,
		Name:     form.Name,
		Price:    form.Price,
		Currency: currency,
		Quantity: form.Quantity,
	}
	if err := model.Create(r, &ticket); err != nil {
		return web.Fail(err)
	}

	return web.Created(ticket)
}

// TicketTypes lists an event's ticket types with price and quantity
// (openapi eventTicketTypeIndex; a public read like eventShow).
func TicketTypes(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}

	tickets, err := model.Query[models.EventTicketType]().
		Where("event_id", "=", event.ID).
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(tickets)
}

type RegistrationRequest struct {
	TicketTypeID string `json:"ticket_type_id"`
}

func Registrations(r *web.Request) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	registrations, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		With("user", "ticket_type").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(registrations)
}

// StoreRegistration is the API entry point. Event capacity is irreversible
// for the member, so the contract requires an Idempotency-Key
// (openapi eventRegistrationStore; api-conventions.md §4).
func StoreRegistration(r *web.Request) *web.Response {
	return support.Idempotent(r, func() *web.Response {
		event, err := model.FromRoute[models.Event](r, "event")
		if err != nil {
			return web.Fail(err)
		}

		return Register(r, &event)
	})
}

// Register records the current member on an open event. The API and the public
// event page share this path so capacity and duplicate rules stay identical.
func Register(r *web.Request, event *models.Event) *web.Response {
	if event.Status != models.EventRegistrationOpen {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Registration is not open.")})
	}

	form, err := r.Validate[RegistrationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	exists, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		Where("user_id", "=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You are already registered.")})
	}

	status := models.RegistrationConfirmed
	if event.Capacity != nil {
		count, err := db.Table("event_registrations").
			Where("event_id", "=", event.ID).
			WhereIn("status", []string{"confirmed", "checked_in", "attended"}).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if int64(count) >= *event.Capacity {
			status = models.RegistrationWaitlisted
		}
	}

	registration := models.EventRegistration{
		EventID: event.ID,
		UserID:  user.ID,
		Status:  status,
		QRToken: uuid.New().String(),
	}
	if form.TicketTypeID != "" {
		ticketID := uuid.MustParse(form.TicketTypeID)
		registration.TicketTypeID = &ticketID
	}
	if err := model.Create(r, &registration); err != nil {
		return web.Fail(err)
	}

	return web.Created(registration)
}

func CancelRegistration(r *web.Request) *web.Response {
	registration, err := ownRegistration(r)
	if err != nil {
		return web.Fail(err)
	}
	if registration.Status == models.RegistrationCancelled {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This registration is already cancelled.")})
	}

	registration.Status = models.RegistrationCancelled
	if err := model.Save(r, registration); err != nil {
		return web.Fail(err)
	}
	if err := promoteWaitlist(r, registration.EventID); err != nil {
		return web.Fail(err)
	}

	return web.JSON(registration)
}

// promoteWaitlist fills capacity freed by a cancellation with the oldest
// waitlisted registration, preserving the order members joined the queue.
func promoteWaitlist(r *web.Request, eventID uuid.UUID) error {
	event, err := model.Query[models.Event]().Where("id", "=", eventID).First(r)
	if err != nil {
		return err
	}
	if event.Capacity == nil || event.Status == models.EventCancelled || event.Status == models.EventArchived {
		return nil
	}

	confirmed, err := db.Table("event_registrations").
		Where("event_id", "=", eventID).
		WhereIn("status", []string{"confirmed", "checked_in", "attended"}).
		Count(r)
	if err != nil {
		return err
	}
	available := *event.Capacity - int64(confirmed)
	if available <= 0 {
		return nil
	}

	waitlisted, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", eventID).
		Where("status", "=", string(models.RegistrationWaitlisted)).
		With("user").
		OrderBy("created_at").
		Limit(int(available)).
		Get(r)
	if err != nil {
		return err
	}
	for i := range waitlisted {
		waitlisted[i].Status = models.RegistrationConfirmed
		if err := model.Save(r, &waitlisted[i]); err != nil {
			return err
		}
		if waitlisted[i].User != nil {
			if err := notifyPromotion(r, &waitlisted[i], &event); err != nil {
				return err
			}
		}
	}

	return nil
}

// notifyPromotion emails a newly confirmed member. It is queued so a slow mail
// provider never delays the cancellation response.
func notifyPromotion(r *web.Request, registration *models.EventRegistration, event *models.Event) error {
	when := event.StartsAt
	if loc, err := time.LoadLocation(event.Timezone); err == nil {
		when = when.In(loc)
	}
	notice := mails.WaitlistPromoted{
		MemberName: registration.User.Name,
		EventTitle: event.Title,
		EventWhen:  when.Format("Mon, 2 Jan 2006, 3:04 PM") + " (" + event.Timezone + ")",
		EventSlug:  event.Slug,
	}
	if event.Venue != nil {
		notice.EventVenue = *event.Venue
	}

	return mail.To(*registration.User).Queue(r, notice)
}

func CheckIn(r *web.Request) *web.Response {
	registration, err := model.FromRoute[models.EventRegistration](r, "registration")
	if err != nil {
		return web.Fail(err)
	}

	event, err := managedByID(r, registration.EventID)
	if err != nil {
		return web.Fail(err)
	}
	if event.Status != models.EventRegistrationOpen && event.Status != models.EventRegistrationClosed && event.Status != models.EventPublished {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Check-in is not available.")})
	}
	if registration.Status == models.RegistrationCancelled || registration.Status == models.RegistrationWaitlisted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This registration cannot check in.")})
	}

	now := date.Now(r)
	registration.Status = models.RegistrationCheckedIn
	registration.CheckedInAt = &now
	if err := model.Save(r, &registration); err != nil {
		return web.Fail(err)
	}

	return web.JSON(registration)
}

type CheckInTokenRequest struct {
	Token string `json:"token"`
}

func (f *CheckInTokenRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(120)))
}

// CheckInByToken is the scanner endpoint: staff present the QR token from a
// member's registration rather than the registration id.
func CheckInByToken(r *web.Request) *web.Response {
	form, err := r.Validate[CheckInTokenRequest]()
	if err != nil {
		return web.Fail(err)
	}

	registration, err := model.Query[models.EventRegistration]().
		Where("qr_token", "=", form.Token).
		First(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Registration not found.")})
	}
	event, err := managedByID(r, registration.EventID)
	if err != nil {
		return web.Fail(err)
	}
	if event.Status == models.EventDraft || event.Status == models.EventArchived || event.Status == models.EventCancelled {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Check-in is not available.")})
	}
	if registration.Status == models.RegistrationCancelled || registration.Status == models.RegistrationWaitlisted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This registration cannot check in.")})
	}

	now := date.Now(r)
	registration.Status = models.RegistrationCheckedIn
	registration.CheckedInAt = &now
	if err := model.Save(r, &registration); err != nil {
		return web.Fail(err)
	}

	return web.JSON(registration)
}

func Attendance(r *web.Request) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	attendance, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		WhereIn("status", []string{"checked_in", "attended"}).
		With("user").
		OrderBy("checked_in_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(attendance)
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
	event, err := model.FromRoute[models.Event](r, "event")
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
	feedback := models.EventFeedback{
		EventID:  event.ID,
		UserID:   user.ID,
		Rating:   form.Rating,
		Comments: optional(form.Comments),
	}
	if err := model.Create(r, &feedback); err != nil {
		return web.Fail(err)
	}

	return web.Created(feedback)
}

func Certificates(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return web.Fail(err)
	}

	certificates, err := model.Query[models.EventCertificate]().
		Where("event_id", "=", event.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(certificates)
}

type CertificateRequest struct {
	UserID int64 `json:"user_id"`
}

func (f *CertificateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
	)
}

func IssueCertificate(r *web.Request) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CertificateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	attended, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		Where("user_id", "=", form.UserID).
		WhereIn("status", []string{"checked_in", "attended"}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !attended {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("The member did not attend this event.")})
	}

	certificate := models.EventCertificate{
		EventID:           event.ID,
		UserID:            form.UserID,
		CertificateNumber: "PAAN-CERT-" + uuid.New().String()[:12],
		IssuedAt:          date.Now(r),
	}
	if err := model.Create(r, &certificate); err != nil {
		return web.Fail(err)
	}

	return web.Created(certificate)
}

func transition(r *web.Request, status models.EventStatus) *web.Response {
	event, err := managed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed(event.Status, status) {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This event cannot move to that status.")})
	}

	event.Status = status
	if err := model.Save(r, event); err != nil {
		return web.Fail(err)
	}

	return web.JSON(event)
}

func ownRegistration(r *web.Request) (*models.EventRegistration, error) {
	registration, err := model.FromRoute[models.EventRegistration](r, "registration")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if registration.UserID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Registration not found.")}
	}

	return &registration, nil
}

func managed(r *web.Request) (*models.Event, error) {
	event, err := model.FromRoute[models.Event](r, "event")
	if err != nil {
		return nil, err
	}

	return managedByID(r, event.ID)
}

func managedByID(r *web.Request, eventID uuid.UUID) (*models.Event, error) {
	event, err := model.Query[models.Event]().Where("id", "=", eventID).First(r)
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if event.CreatedBy == user.ID {
		return &event, nil
	}
	if auth.Authorize(r, policies.RequireAnyRole("event_manager", "chapter_coordinator", "super_administrator", "association_president")) == nil {
		return &event, nil
	}

	return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Event not found.")}
}

func allowed(from, to models.EventStatus) bool {
	switch from {
	case models.EventDraft:
		return to == models.EventPublished || to == models.EventCancelled
	case models.EventPublished:
		return to == models.EventRegistrationOpen || to == models.EventCancelled
	case models.EventRegistrationOpen:
		return to == models.EventRegistrationClosed || to == models.EventCancelled
	case models.EventRegistrationClosed:
		return to == models.EventCompleted || to == models.EventCancelled
	case models.EventCompleted:
		return to == models.EventArchived
	}

	return false
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
