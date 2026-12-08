package models

import (
	"time"
	"uuid"

	"go.laravel.com/numeric"
)

type JobStatus string

const (
	JobDraft     JobStatus = "draft"
	JobPublished JobStatus = "published"
	JobClosed    JobStatus = "closed"
)

type ApplicationStatus string

const (
	ApplicationSubmitted   ApplicationStatus = "submitted"
	ApplicationShortlisted ApplicationStatus = "shortlisted"
	ApplicationInterview   ApplicationStatus = "interview"
	ApplicationOffer       ApplicationStatus = "offer"
	ApplicationAccepted    ApplicationStatus = "accepted"
	ApplicationDeclined    ApplicationStatus = "declined"
	ApplicationRejected    ApplicationStatus = "rejected"
	ApplicationWithdrawn   ApplicationStatus = "withdrawn"
)

type Company struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	Website     *string   `json:"website"`
	Industry    *string   `json:"industry"`
	LogoPath    *string   `json:"logo_path"`
	CreatedBy   int64     `json:"created_by"`
	Jobs        []Job     `json:"jobs,omitzero" model:"has_many"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName keeps vacancies away from the framework's queue "jobs" table.
func (Job) TableName() string { return "career_jobs" }

type Job struct {
	ID             uuid.UUID        `json:"id"`
	CompanyID      uuid.UUID        `json:"company_id"`
	PostedBy       int64            `json:"posted_by"`
	Title          string           `json:"title"`
	Slug           string           `json:"slug"`
	Description    string           `json:"description"`
	Category       *string          `json:"category"`
	EmploymentType string           `json:"employment_type" db:",default"`
	Location       *string          `json:"location"`
	IsRemote       bool             `json:"is_remote" db:",default"`
	SalaryMin      *numeric.Decimal `json:"salary_min"`
	SalaryMax      *numeric.Decimal `json:"salary_max"`
	Currency       string           `json:"currency" db:",default"`
	Status         JobStatus        `json:"status" db:",default"`
	PublishedAt    *time.Time       `json:"published_at"`
	ClosesAt       *time.Time       `json:"closes_at"`
	Company        *Company         `json:"company,omitzero" model:"belongs_to"`
	Poster         *User            `json:"poster,omitzero" model:"belongs_to"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

type JobApplication struct {
	ID          uuid.UUID         `json:"id"`
	JobID       uuid.UUID         `json:"job_id"`
	ApplicantID int64             `json:"applicant_id"`
	Status      ApplicationStatus `json:"status" db:",default"`
	CoverLetter *string           `json:"cover_letter"`
	ResumePath  *string           `json:"resume_path"`
	Job         *Job              `json:"job,omitzero" model:"belongs_to"`
	Applicant   *User             `json:"applicant,omitzero" model:"belongs_to"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type JobApplicationEvent struct {
	ID            uuid.UUID `json:"id"`
	ApplicationID uuid.UUID `json:"application_id"`
	ActorID       *int64    `json:"actor_id"`
	FromStatus    *string   `json:"from_status"`
	ToStatus      string    `json:"to_status"`
	Notes         *string   `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

type Referral struct {
	ID          uuid.UUID `json:"id"`
	JobID       uuid.UUID `json:"job_id"`
	ReferrerID  int64     `json:"referrer_id"`
	CandidateID *int64    `json:"candidate_id"`
	Note        *string   `json:"note"`
	Status      string    `json:"status" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CareerResource struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Body      *string   `json:"body"`
	Link      *string   `json:"link"`
	CreatedBy int64     `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
