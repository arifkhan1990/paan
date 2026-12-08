// Package profiles implements the member's own professional profile and the
// per-field privacy controls from PA-06 and PA-07. Directory discovery lives
// in handlers/directory.
package profiles

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateRequest struct {
	Headline           string `json:"headline"`
	Bio                string `json:"bio"`
	Country            string `json:"country" transform:"uppercase"`
	City               string `json:"city"`
	Industry           string `json:"industry"`
	CurrentCompany     string `json:"current_company"`
	JobTitle           string `json:"job_title"`
	Expertise          string `json:"expertise"`
	IsDirectoryVisible *bool  `json:"is_directory_visible"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Headline, rule.Max(160)),
		rule.Field(&f.Bio, rule.Max(2000)),
		rule.Field(&f.Country, rule.Max(2)),
		rule.Field(&f.City, rule.Max(120)),
		rule.Field(&f.Industry, rule.Max(120)),
		rule.Field(&f.CurrentCompany, rule.Max(160)),
		rule.Field(&f.JobTitle, rule.Max(160)),
		rule.Field(&f.Expertise, rule.Max(1000)),
	)
}

// Me returns the signed-in member's profile, creating an empty one on first
// visit so every member has a stable identity (PA-06).
func Me(r *web.Request) *web.Response {
	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}

func UpdateMe(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	profile.Headline = optional(form.Headline)
	profile.Bio = optional(form.Bio)
	profile.Country = optional(form.Country)
	profile.City = optional(form.City)
	profile.Industry = optional(form.Industry)
	profile.CurrentCompany = optional(form.CurrentCompany)
	profile.JobTitle = optional(form.JobTitle)
	profile.Expertise = optional(form.Expertise)
	if form.IsDirectoryVisible != nil {
		profile.IsDirectoryVisible = *form.IsDirectoryVisible
	}
	profile.Completeness = completeness(profile)

	if err := model.Save(r, profile); err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}

type PhotoRequest struct {
	Photo *web.Upload `json:"photo"`
}

func (f *PhotoRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rule.Required, rule.Image, rule.Max(5120)),
	)
}

// StorePhoto keeps the member's portrait on the public disk; the old file is
// deliberately left for the storage lifecycle policy rather than deleted
// synchronously.
func StorePhoto(r *web.Request) *web.Response {
	form, err := r.Validate[PhotoRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Photo.Store(r, storage.Use("public"), "avatars")
	if err != nil {
		return web.Fail(err)
	}
	profile.PhotoPath = &path
	if err := model.Save(r, profile); err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}

func Completeness(r *web.Request) *web.Response {
	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	missing := []string{}
	for field, value := range map[string]*string{
		"headline":        profile.Headline,
		"bio":             profile.Bio,
		"country":         profile.Country,
		"city":            profile.City,
		"industry":        profile.Industry,
		"current_company": profile.CurrentCompany,
		"job_title":       profile.JobTitle,
		"expertise":       profile.Expertise,
	} {
		if value == nil || strings.TrimSpace(*value) == "" {
			missing = append(missing, field)
		}
	}

	return web.JSON(map[string]any{
		"completeness": profile.Completeness,
		"missing":      missing,
	})
}

type VisibilityRequest struct {
	Field      string            `json:"field"`
	Visibility models.Visibility `json:"visibility"`
}

func (f *VisibilityRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Field, rule.Required, rule.Max(100)),
		rule.Field(&f.Visibility, rule.Required, rule.In(
			models.VisibilityPublic,
			models.VisibilityVerifiedMembers,
			models.VisibilityConnections,
			models.VisibilityPrivate,
		)),
	)
}

func UpdateVisibility(r *web.Request) *web.Response {
	form, err := r.Validate[VisibilityRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	setting, _, err := model.FirstOrCreate[models.ProfileVisibilitySetting](r,
		db.Values{"profile_id": profile.ID, "field": form.Field},
		db.Values{"visibility": form.Visibility},
	)
	if err != nil {
		return web.Fail(err)
	}

	if setting.Visibility != form.Visibility {
		setting.Visibility = form.Visibility
		if err := model.Save(r, &setting); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(setting)
}

func Visibility(r *web.Request) *web.Response {
	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	settings, err := model.Query[models.ProfileVisibilitySetting]().
		Where("profile_id", "=", profile.ID).
		OrderBy("field").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}

type EmploymentRequest struct {
	Company     string `json:"company"`
	Title       string `json:"title"`
	Industry    string `json:"industry"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date"`
	IsCurrent   bool   `json:"is_current"`
	Description string `json:"description"`
}

func (f *EmploymentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Company, rule.Required, rule.Max(160)),
		rule.Field(&f.Title, rule.Required, rule.Max(160)),
		rule.Field(&f.Industry, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func StoreEmployment(r *web.Request) *web.Response {
	form, err := r.Validate[EmploymentRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	employment := models.ProfileEmployment{
		ProfileID:   profile.ID,
		Company:     form.Company,
		Title:       form.Title,
		Industry:    optional(form.Industry),
		IsCurrent:   form.IsCurrent,
		Description: optional(form.Description),
	}
	applyEmploymentDates(&employment, form.StartDate, form.EndDate)

	if err := model.Create(r, &employment); err != nil {
		return web.Fail(err)
	}

	return web.Created(employment)
}

func UpdateEmployment(r *web.Request) *web.Response {
	employment, err := ownedEmployment(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EmploymentRequest]()
	if err != nil {
		return web.Fail(err)
	}

	employment.Company = form.Company
	employment.Title = form.Title
	employment.Industry = optional(form.Industry)
	employment.IsCurrent = form.IsCurrent
	employment.Description = optional(form.Description)
	applyEmploymentDates(employment, form.StartDate, form.EndDate)

	if err := model.Save(r, employment); err != nil {
		return web.Fail(err)
	}

	return web.JSON(employment)
}

func DestroyEmployment(r *web.Request) *web.Response {
	employment, err := ownedEmployment(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, employment); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type EducationRequest struct {
	Institution  string `json:"institution"`
	Degree       string `json:"degree"`
	FieldOfStudy string `json:"field_of_study"`
	StartYear    *int64 `json:"start_year"`
	EndYear      *int64 `json:"end_year"`
}

func (f *EducationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Institution, rule.Required, rule.Max(200)),
		rule.Field(&f.Degree, rule.Required, rule.Max(200)),
		rule.Field(&f.FieldOfStudy, rule.Max(200)),
	)
}

func StoreEducation(r *web.Request) *web.Response {
	form, err := r.Validate[EducationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	education := models.ProfileEducation{
		ProfileID:    profile.ID,
		Institution:  form.Institution,
		Degree:       form.Degree,
		FieldOfStudy: optional(form.FieldOfStudy),
		StartYear:    form.StartYear,
		EndYear:      form.EndYear,
	}
	if err := model.Create(r, &education); err != nil {
		return web.Fail(err)
	}

	return web.Created(education)
}

func UpdateEducation(r *web.Request) *web.Response {
	education, err := ownedEducation(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EducationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	education.Institution = form.Institution
	education.Degree = form.Degree
	education.FieldOfStudy = optional(form.FieldOfStudy)
	education.StartYear = form.StartYear
	education.EndYear = form.EndYear

	if err := model.Save(r, education); err != nil {
		return web.Fail(err)
	}

	return web.JSON(education)
}

func DestroyEducation(r *web.Request) *web.Response {
	education, err := ownedEducation(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, education); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type SkillRequest struct {
	Name            string `json:"name"`
	Level           string `json:"level"`
	YearsExperience *int64 `json:"years_experience"`
}

func (f *SkillRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Level, rule.Max(50)),
	)
}

func StoreSkill(r *web.Request) *web.Response {
	form, err := r.Validate[SkillRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	skill := models.ProfileSkill{
		ProfileID:       profile.ID,
		Name:            form.Name,
		Level:           optional(form.Level),
		YearsExperience: form.YearsExperience,
	}
	if err := model.Create(r, &skill); err != nil {
		return web.Fail(err)
	}

	return web.Created(skill)
}

func DestroySkill(r *web.Request) *web.Response {
	skill, err := ownedSkill(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, skill); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type LinkRequest struct {
	Kind string `json:"kind"`
	URL  string `json:"url"`
}

func (f *LinkRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.Max(50)),
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(2048)),
	)
}

func StoreLink(r *web.Request) *web.Response {
	form, err := r.Validate[LinkRequest]()
	if err != nil {
		return web.Fail(err)
	}

	profile, err := current(r)
	if err != nil {
		return web.Fail(err)
	}

	link := models.ProfileLink{ProfileID: profile.ID, Kind: form.Kind, URL: form.URL}
	if err := model.Create(r, &link); err != nil {
		return web.Fail(err)
	}

	return web.Created(link)
}

func DestroyLink(r *web.Request) *web.Response {
	link, err := ownedLink(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, link); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func current(r *web.Request) (*models.AlumniProfile, error) {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return nil, &web.Error{Status: http.StatusUnauthorized, Err: errors.New("Unauthenticated.")}
	}

	profile, err := model.Query[models.AlumniProfile]().
		Where("user_id", "=", user.ID).
		With("employments", "educations", "skills", "links").
		First(r)
	if err == nil {
		return &profile, nil
	}
	if _, ok := errors.AsType[*db.NotFoundError](err); !ok {
		return nil, err
	}

	created := models.AlumniProfile{UserID: user.ID}
	if err := model.Create(r, &created); err != nil {
		return nil, err
	}

	return &created, nil
}

func ownedEmployment(r *web.Request) (*models.ProfileEmployment, error) {
	profile, err := current(r)
	if err != nil {
		return nil, err
	}

	employment, err := model.FromRoute[models.ProfileEmployment](r, "employment")
	if err != nil {
		return nil, err
	}
	if employment.ProfileID != profile.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Employment not found.")}
	}

	return &employment, nil
}

func ownedEducation(r *web.Request) (*models.ProfileEducation, error) {
	profile, err := current(r)
	if err != nil {
		return nil, err
	}

	education, err := model.FromRoute[models.ProfileEducation](r, "education")
	if err != nil {
		return nil, err
	}
	if education.ProfileID != profile.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Education not found.")}
	}

	return &education, nil
}

func ownedSkill(r *web.Request) (*models.ProfileSkill, error) {
	profile, err := current(r)
	if err != nil {
		return nil, err
	}

	skill, err := model.FromRoute[models.ProfileSkill](r, "skill")
	if err != nil {
		return nil, err
	}
	if skill.ProfileID != profile.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Skill not found.")}
	}

	return &skill, nil
}

func ownedLink(r *web.Request) (*models.ProfileLink, error) {
	profile, err := current(r)
	if err != nil {
		return nil, err
	}

	link, err := model.FromRoute[models.ProfileLink](r, "link")
	if err != nil {
		return nil, err
	}
	if link.ProfileID != profile.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Link not found.")}
	}

	return &link, nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}

func completeness(profile *models.AlumniProfile) int64 {
	filled := 0
	for _, value := range []*string{
		profile.Headline, profile.Bio, profile.Country, profile.City,
		profile.Industry, profile.CurrentCompany, profile.JobTitle, profile.Expertise,
	} {
		if value != nil && strings.TrimSpace(*value) != "" {
			filled++
		}
	}

	return int64(filled * 100 / 8)
}

func applyEmploymentDates(employment *models.ProfileEmployment, start, end string) {
	employment.StartDate = nil
	employment.EndDate = nil
	if parsed, err := date.Parse(start); err == nil {
		employment.StartDate = &parsed
	}
	if parsed, err := date.Parse(end); err == nil {
		employment.EndDate = &parsed
	}
}
