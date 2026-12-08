package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type FinanceAccount struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Currency  string    `json:"currency" db:",default"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FinanceFund struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Purpose      *string   `json:"purpose"`
	IsRestricted bool      `json:"is_restricted" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type JournalStatus string

const (
	JournalDraft     JournalStatus = "draft"
	JournalSubmitted JournalStatus = "submitted"
	JournalApproved  JournalStatus = "approved"
	JournalRejected  JournalStatus = "rejected"
	JournalPosted    JournalStatus = "posted"
	JournalReversed  JournalStatus = "reversed"
)

type FinanceJournal struct {
	ID          uuid.UUID     `json:"id"`
	Reference   string        `json:"reference"`
	Description string        `json:"description"`
	Status      JournalStatus `json:"status" db:",default"`
	CreatedBy   int64         `json:"created_by"`
	SubmittedBy *int64        `json:"submitted_by"`
	ApprovedBy  *int64        `json:"approved_by"`
	PostedAt    *time.Time    `json:"posted_at"`
	Lines       []JournalLine `json:"lines,omitzero" model:"has_many"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

func (JournalLine) TableName() string { return "finance_journal_lines" }

type JournalLine struct {
	ID        uuid.UUID       `json:"id"`
	JournalID uuid.UUID       `json:"journal_id"`
	AccountID uuid.UUID       `json:"account_id"`
	FundID    *uuid.UUID      `json:"fund_id"`
	Debit     numeric.Decimal `json:"debit" db:",default"`
	Credit    numeric.Decimal `json:"credit" db:",default"`
	Memo      *string         `json:"memo"`
	CreatedAt time.Time       `json:"created_at"`
}

type FinanceBudget struct {
	ID         uuid.UUID       `json:"id"`
	FundID     uuid.UUID       `json:"fund_id"`
	Name       string          `json:"name"`
	FiscalYear int64           `json:"fiscal_year"`
	Amount     numeric.Decimal `json:"amount"`
	Status     string          `json:"status" db:",default"`
	ApprovedBy *int64          `json:"approved_by"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

type FinanceExpense struct {
	ID          uuid.UUID       `json:"id"`
	BudgetID    *uuid.UUID      `json:"budget_id"`
	Payee       string          `json:"payee"`
	Amount      numeric.Decimal `json:"amount"`
	Currency    string          `json:"currency" db:",default"`
	Description *string         `json:"description"`
	Status      string          `json:"status" db:",default"`
	RequestedBy int64           `json:"requested_by"`
	ApprovedBy  *int64          `json:"approved_by"`
	PaidAt      *time.Time      `json:"paid_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
