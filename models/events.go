package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type EventStatus string

const (
	EventDraft              EventStatus = "draft"
	EventPublished          EventStatus = "published"
	EventRegistrationOpen   EventStatus = "registration_open"
	EventRegistrationClosed EventStatus = "registration_closed"
	EventCompleted          EventStatus = "completed"
	EventCancelled          EventStatus = "cancelled"
	EventArchived           EventStatus = "archived"
)

type RegistrationStatus string

const (
	RegistrationConfirmed  RegistrationStatus = "confirmed"
	RegistrationWaitlisted RegistrationStatus = "waitlisted"
	RegistrationCancelled  RegistrationStatus = "cancelled"
	RegistrationCheckedIn  RegistrationStatus = "checked_in"
	RegistrationAttended   RegistrationStatus = "attended"
)

type Event struct {
	ID          uuid.UUID         `json:"id"`
	ChapterID   *uuid.UUID        `json:"chapter_id"`
	CreatedBy   int64             `json:"created_by"`
	Title       string            `json:"title"`
	Slug        string            `json:"slug"`
	Description string            `json:"description"`
	Type        string            `json:"type" db:",default"`
	StartsAt    time.Time         `json:"starts_at"`
	EndsAt      *time.Time        `json:"ends_at"`
	Timezone    string            `json:"timezone" db:",default"`
	Venue       *string           `json:"venue"`
	IsOnline    bool              `json:"is_online" db:",default"`
	Capacity    *int64            `json:"capacity"`
	Status      EventStatus       `json:"status" db:",default"`
	Chapter     *Chapter          `json:"chapter,omitzero" model:"belongs_to"`
	TicketTypes []EventTicketType `json:"ticket_types,omitzero" model:"has_many"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type EventTicketType struct {
	ID        uuid.UUID       `json:"id"`
	EventID   uuid.UUID       `json:"event_id"`
	Name      string          `json:"name"`
	Price     numeric.Decimal `json:"price" db:",default"`
	Currency  string          `json:"currency" db:",default"`
	Quantity  *int64          `json:"quantity"`
	Sold      int64           `json:"sold" db:",default"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type EventRegistration struct {
	ID           uuid.UUID          `json:"id"`
	EventID      uuid.UUID          `json:"event_id"`
	UserID       int64              `json:"user_id"`
	TicketTypeID *uuid.UUID         `json:"ticket_type_id"`
	Status       RegistrationStatus `json:"status" db:",default"`
	QRToken      string             `json:"qr_token"`
	CheckedInAt  *time.Time         `json:"checked_in_at"`
	Event        *Event             `json:"event,omitzero" model:"belongs_to"`
	User         *User              `json:"user,omitzero" model:"belongs_to"`
	TicketType   *EventTicketType   `json:"ticket_type,omitzero" model:"belongs_to"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

func (EventFeedback) TableName() string { return "event_feedback" }

type EventFeedback struct {
	ID        uuid.UUID `json:"id"`
	EventID   uuid.UUID `json:"event_id"`
	UserID    int64     `json:"user_id"`
	Rating    int64     `json:"rating"`
	Comments  *string   `json:"comments"`
	CreatedAt time.Time `json:"created_at"`
}

type EventCertificate struct {
	ID                uuid.UUID `json:"id"`
	EventID           uuid.UUID `json:"event_id"`
	UserID            int64     `json:"user_id"`
	CertificateNumber string    `json:"certificate_number"`
	IssuedAt          time.Time `json:"issued_at"`
}
