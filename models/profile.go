package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

// Field visibility is the privacy boundary for every profile value. Only
// fields explicitly marked public may appear on the public website.
type Visibility string

const (
	VisibilityPublic          Visibility = "public"
	VisibilityVerifiedMembers Visibility = "verified_members"
	VisibilityConnections     Visibility = "connections"
	VisibilityPrivate         Visibility = "private"
)

type AlumniProfile struct {
	ID                 uuid.UUID           `json:"id"`
	UserID             int64               `json:"user_id"`
	Headline           *string             `json:"headline"`
	Bio                *string             `json:"bio"`
	PhotoPath          *string             `json:"photo_path"`
	Country            *string             `json:"country"`
	City               *string             `json:"city"`
	Industry           *string             `json:"industry"`
	CurrentCompany     *string             `json:"current_company"`
	JobTitle           *string             `json:"job_title"`
	Expertise          *string             `json:"expertise"`
	Visibility         Visibility          `json:"visibility" db:",default"`
	IsDirectoryVisible bool                `json:"is_directory_visible" db:",default"`
	Featured           bool                `json:"featured" db:",default"`
	Completeness       int64               `json:"completeness" db:",default"`
	User               *User               `json:"user,omitzero" model:"belongs_to"`
	Employments        []ProfileEmployment `json:"employments,omitzero" model:"has_many,foreign_key=profile_id"`
	Educations         []ProfileEducation  `json:"educations,omitzero" model:"has_many,foreign_key=profile_id"`
	Skills             []ProfileSkill      `json:"skills,omitzero" model:"has_many,foreign_key=profile_id"`
	Links              []ProfileLink       `json:"links,omitzero" model:"has_many,foreign_key=profile_id"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

type ProfileEmployment struct {
	ID          uuid.UUID  `json:"id"`
	ProfileID   uuid.UUID  `json:"profile_id"`
	Company     string     `json:"company"`
	Title       string     `json:"title"`
	Industry    *string    `json:"industry"`
	StartDate   *date.Date `json:"start_date"`
	EndDate     *date.Date `json:"end_date"`
	IsCurrent   bool       `json:"is_current" db:",default"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ProfileEducation struct {
	ID           uuid.UUID `json:"id"`
	ProfileID    uuid.UUID `json:"profile_id"`
	Institution  string    `json:"institution"`
	Degree       string    `json:"degree"`
	FieldOfStudy *string   `json:"field_of_study"`
	StartYear    *int64    `json:"start_year"`
	EndYear      *int64    `json:"end_year"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ProfileSkill struct {
	ID              uuid.UUID `json:"id"`
	ProfileID       uuid.UUID `json:"profile_id"`
	Name            string    `json:"name"`
	Level           *string   `json:"level"`
	YearsExperience *int64    `json:"years_experience"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ProfileLink struct {
	ID        uuid.UUID `json:"id"`
	ProfileID uuid.UUID `json:"profile_id"`
	Kind      string    `json:"kind"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ProfileVisibilitySetting struct {
	ID         uuid.UUID  `json:"id"`
	ProfileID  uuid.UUID  `json:"profile_id"`
	Field      string     `json:"field"`
	Visibility Visibility `json:"visibility" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type SavedMember struct {
	ID        uuid.UUID `json:"id"`
	UserID    int64     `json:"user_id"`
	ProfileID uuid.UUID `json:"profile_id"`
	CreatedAt time.Time `json:"created_at"`
}
