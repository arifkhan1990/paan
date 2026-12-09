package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Money spans two database columns and serialises as the nested amount object
// required by the fundraising and scholarship response schemas.
type Money struct {
	Amount   numeric.Decimal `json:"amount"`
	Currency string          `json:"currency"`
}

type Pledge struct {
	ID               uuid.UUID  `json:"id"`
	DonorUserID      int64      `json:"pledgor_id" db:"donor_user_id"`
	PledgorName      string     `json:"pledgor_name" db:"-"`
	CampaignID       uuid.UUID  `json:"campaign_id"`
	Status           string     `json:"status" db:",default"`
	Amount           Money      `json:"amount" db:"pledged,embed"`
	Fulfilled        Money      `json:"fulfilled_amount" db:"fulfilled,embed"`
	Schedule         string     `json:"schedule" db:"frequency,default"`
	DueOn            *date.Date `json:"due_on" db:"next_due_on"`
	Anonymous        bool       `json:"anonymous" db:",default"`
	RemindersEnabled bool       `json:"reminders_enabled" db:",default"`
	Note             *string    `json:"note,omitempty"`
	PaidAt           *time.Time `json:"paid_at,omitempty"`
	Method           *string    `json:"method,omitempty"`
	PaymentReference *string    `json:"reference,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type ScholarshipAward struct {
	ID            uuid.UUID  `json:"id"`
	ApplicationID uuid.UUID  `json:"application_id"`
	ProgrammeID   uuid.UUID  `json:"programme_id"`
	RecipientID   int64      `json:"recipient_id"`
	Amount        Money      `json:"amount" db:"award,embed"`
	Status        string     `json:"status" db:",default"`
	Disbursed     Money      `json:"disbursed_amount,omitzero" db:"disbursed,embed"`
	AwardedAt     time.Time  `json:"awarded_at"`
	DisbursedAt   *time.Time `json:"disbursed_at"`
	JournalID     *uuid.UUID `json:"journal_id"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// PaymentWebhookEvent is the durable replay guard for verified provider
// callbacks. The unique (provider, provider_event_id) pair is the dedupe key.
type PaymentWebhookEvent struct {
	ID              uuid.UUID `json:"id"`
	Provider        string    `json:"provider"`
	ProviderEventID string    `json:"provider_event_id"`
	Status          string    `json:"status" db:",default"`
	Payload         string    `json:"payload"`
	ReceivedAt      time.Time `json:"received_at"`
	CreatedAt       time.Time `json:"created_at"`
}
