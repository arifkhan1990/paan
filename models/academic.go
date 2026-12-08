package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

type DegreeLevel string

const (
	DegreeLevelCertificate   DegreeLevel = "certificate"
	DegreeLevelDiploma       DegreeLevel = "diploma"
	DegreeLevelUndergraduate DegreeLevel = "undergraduate"
	DegreeLevelPostgraduate  DegreeLevel = "postgraduate"
)

type AcademicRecordStatus string

const (
	AcademicStatusEnrolled  AcademicRecordStatus = "enrolled"
	AcademicStatusGraduated AcademicRecordStatus = "graduated"
	AcademicStatusWithdrawn AcademicRecordStatus = "withdrawn"
	AcademicStatusSuspended AcademicRecordStatus = "suspended"
)

type University struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Country   string    `json:"country"`
	Website   *string   `json:"website"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Faculty struct {
	ID           uuid.UUID   `json:"id"`
	UniversityID uuid.UUID   `json:"university_id"`
	Name         string      `json:"name"`
	Slug         string      `json:"slug"`
	University   *University `json:"university,omitzero" model:"belongs_to"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type Department struct {
	ID        uuid.UUID `json:"id"`
	FacultyID uuid.UUID `json:"faculty_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Code      *string   `json:"code"`
	IsActive  bool      `json:"is_active" db:",default"`
	Faculty   *Faculty  `json:"faculty,omitzero" model:"belongs_to"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DegreeProgramme struct {
	ID            uuid.UUID   `json:"id"`
	DepartmentID  uuid.UUID   `json:"department_id"`
	Name          string      `json:"name"`
	Code          *string     `json:"code"`
	Level         DegreeLevel `json:"level"`
	DurationYears *int64      `json:"duration_years"`
	IsActive      bool        `json:"is_active" db:",default"`
	Department    *Department `json:"department,omitzero" model:"belongs_to"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
}

type AcademicCohort struct {
	ID             uuid.UUID   `json:"id"`
	DepartmentID   uuid.UUID   `json:"department_id"`
	ProgrammeID    *uuid.UUID  `json:"programme_id"`
	Label          string      `json:"label"`
	StartYear      int64       `json:"start_year"`
	GraduationYear *int64      `json:"graduation_year"`
	Department     *Department `json:"department,omitzero" model:"belongs_to"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

type AcademicRecord struct {
	ID                 uuid.UUID            `json:"id"`
	UserID             *int64               `json:"user_id"`
	DepartmentID       uuid.UUID            `json:"department_id"`
	ProgrammeID        uuid.UUID            `json:"programme_id"`
	CohortID           *uuid.UUID           `json:"cohort_id"`
	RegistrationNumber *string              `json:"registration_number"`
	EnrollmentDate     *date.Date           `json:"enrollment_date"`
	GraduationDate     *date.Date           `json:"graduation_date"`
	Status             AcademicRecordStatus `json:"status" db:",default"`
	Department         *Department          `json:"department,omitzero" model:"belongs_to"`
	Programme          *DegreeProgramme     `json:"programme,omitzero" model:"belongs_to"`
	CreatedAt          time.Time            `json:"created_at"`
	UpdatedAt          time.Time            `json:"updated_at"`
}
