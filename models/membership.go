package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type MembershipStatus string

const (
	MembershipActive    MembershipStatus = "active"
	MembershipExpired   MembershipStatus = "expired"
	MembershipSuspended MembershipStatus = "suspended"
	MembershipCancelled MembershipStatus = "cancelled"
)

type MembershipCardStatus string

const (
	MembershipCardActive  MembershipCardStatus = "active"
	MembershipCardExpired MembershipCardStatus = "expired"
	MembershipCardRevoked MembershipCardStatus = "revoked"
)

type VerificationStatus string

const (
	VerificationDraft       VerificationStatus = "draft"
	VerificationSubmitted   VerificationStatus = "submitted"
	VerificationUnderReview VerificationStatus = "under_review"
	VerificationApproved    VerificationStatus = "approved"
	VerificationRejected    VerificationStatus = "rejected"
	VerificationResubmitted VerificationStatus = "resubmitted"
	VerificationAppealed    VerificationStatus = "appealed"
)

type VerificationEvidenceKind string

const (
	EvidenceAcademicRecord VerificationEvidenceKind = "academic_record"
	EvidenceCertificate    VerificationEvidenceKind = "certificate"
	EvidenceTranscript     VerificationEvidenceKind = "transcript"
	EvidenceStudentID      VerificationEvidenceKind = "student_id"
	EvidenceOther          VerificationEvidenceKind = "other"
)

type VerificationAction string

const (
	VerificationActionNote        VerificationAction = "note"
	VerificationActionRequestInfo VerificationAction = "request_more_info"
	VerificationActionApprove     VerificationAction = "approve"
	VerificationActionReject      VerificationAction = "reject"
)

type MembershipType struct {
	ID             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	Code           string          `json:"code"`
	Description    *string         `json:"description"`
	FeeAmount      numeric.Decimal `json:"fee_amount" db:",default"`
	Currency       string          `json:"currency" db:",default"`
	DurationMonths *int64          `json:"duration_months"`
	IsActive       bool            `json:"is_active" db:",default"`
	SortOrder      int64           `json:"sort_order" db:",default"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type Membership struct {
	ID               uuid.UUID        `json:"id"`
	UserID           int64            `json:"user_id"`
	TypeID           uuid.UUID        `json:"type_id"`
	MemberNumber     *string          `json:"member_number"`
	Status           MembershipStatus `json:"status" db:",default"`
	StartsAt         *time.Time       `json:"starts_at"`
	ExpiresAt        *time.Time       `json:"expires_at"`
	SuspendedAt      *time.Time       `json:"suspended_at"`
	SuspensionReason *string          `json:"suspension_reason"`
	User             *User            `json:"user,omitzero" model:"belongs_to"`
	Type             *MembershipType  `json:"type,omitzero" model:"belongs_to"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`
}

type VerificationCase struct {
	ID            uuid.UUID          `json:"id"`
	UserID        int64              `json:"user_id"`
	Status        VerificationStatus `json:"status" db:",default"`
	AssignedTo    *int64             `json:"assigned_to"`
	DecidedBy     *int64             `json:"decided_by"`
	SubmittedAt   *time.Time         `json:"submitted_at"`
	DecidedAt     *time.Time         `json:"decided_at"`
	DecisionNotes *string            `json:"decision_notes"`
	User          *User              `json:"user,omitzero" model:"belongs_to"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

func (VerificationEvidence) TableName() string { return "verification_evidence" }

type VerificationEvidence struct {
	ID               uuid.UUID                `json:"id"`
	CaseID           uuid.UUID                `json:"case_id"`
	Kind             VerificationEvidenceKind `json:"kind"`
	DiskPath         string                   `json:"disk_path"`
	OriginalFilename string                   `json:"original_filename"`
	MimeType         string                   `json:"mime_type"`
	SizeBytes        int64                    `json:"size_bytes"`
	UploadedBy       int64                    `json:"uploaded_by"`
	Case             *VerificationCase        `json:"case,omitzero" model:"belongs_to"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

type VerificationReview struct {
	ID         uuid.UUID          `json:"id"`
	CaseID     uuid.UUID          `json:"case_id"`
	ReviewerID int64              `json:"reviewer_id"`
	Action     VerificationAction `json:"action"`
	Notes      *string            `json:"notes"`
	Case       *VerificationCase  `json:"case,omitzero" model:"belongs_to"`
	CreatedAt  time.Time          `json:"created_at"`
}

func (MembershipHistory) TableName() string { return "membership_history" }

type MembershipHistory struct {
	ID           uuid.UUID   `json:"id"`
	MembershipID uuid.UUID   `json:"membership_id"`
	ActorID      *int64      `json:"actor_id"`
	Action       string      `json:"action"`
	FromStatus   *string     `json:"from_status"`
	ToStatus     *string     `json:"to_status"`
	Notes        *string     `json:"notes"`
	Membership   *Membership `json:"membership,omitzero" model:"belongs_to"`
	CreatedAt    time.Time   `json:"created_at"`
}

type MembershipCard struct {
	ID            uuid.UUID            `json:"id"`
	MembershipID  uuid.UUID            `json:"membership_id"`
	CardNumber    string               `json:"card_number"`
	Status        MembershipCardStatus `json:"status" db:",default"`
	IssuedAt      *time.Time           `json:"issued_at"`
	ExpiresAt     *time.Time           `json:"expires_at"`
	RevokedReason *string              `json:"revoked_reason"`
	Membership    *Membership          `json:"membership,omitzero" model:"belongs_to"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}
