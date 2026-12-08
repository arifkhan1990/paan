package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

type DonationCampaign struct {
	ID           uuid.UUID       `json:"id"`
	Title        string          `json:"title"`
	Slug         string          `json:"slug"`
	Description  string          `json:"description"`
	GoalAmount   numeric.Decimal `json:"goal_amount"`
	RaisedAmount numeric.Decimal `json:"raised_amount" db:",default"`
	Currency     string          `json:"currency" db:",default"`
	Status       string          `json:"status" db:",default"`
	StartsAt     *time.Time      `json:"starts_at"`
	EndsAt       *time.Time      `json:"ends_at"`
	CreatedBy    int64           `json:"created_by"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type Donation struct {
	ID                uuid.UUID         `json:"id"`
	CampaignID        *uuid.UUID        `json:"campaign_id"`
	DonorID           *int64            `json:"donor_id"`
	Amount            numeric.Decimal   `json:"amount"`
	Currency          string            `json:"currency" db:",default"`
	Status            string            `json:"status" db:",default"`
	Provider          *string           `json:"provider"`
	ProviderReference *string           `json:"provider_reference"`
	ReceiptNumber     *string           `json:"receipt_number"`
	DonatedAt         *time.Time        `json:"donated_at"`
	Campaign          *DonationCampaign `json:"campaign,omitzero" model:"belongs_to"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

type Scholarship struct {
	ID          uuid.UUID       `json:"id"`
	Title       string          `json:"title"`
	Slug        string          `json:"slug"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Status      string          `json:"status" db:",default"`
	Deadline    *date.Date      `json:"deadline"`
	CreatedBy   int64           `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ScholarshipApplication struct {
	ID            uuid.UUID `json:"id"`
	ScholarshipID uuid.UUID `json:"scholarship_id"`
	ApplicantID   int64     `json:"applicant_id"`
	Statement     string    `json:"statement"`
	Status        string    `json:"status" db:",default"`
	ReviewedBy    *int64    `json:"reviewed_by"`
	Applicant     *User     `json:"applicant,omitzero" model:"belongs_to"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
