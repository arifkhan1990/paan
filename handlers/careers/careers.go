// Package careers implements the alumni job board: companies, vacancies,
// applications and their state machine, referrals, and career resources
// (PA-10).
package careers

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

type CompanyRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Website     string `json:"website"`
	Industry    string `json:"industry"`
	LogoPath    string `json:"logo_path"`
}

func (f *CompanyRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Description, rule.Max(4000)),
		rule.Field(&f.Website, rule.URL, rule.Max(2048)),
		rule.Field(&f.Industry, rule.Max(120)),
	)
}

type JobRequest struct {
	CompanyID      string           `json:"company_id"`
	Title          string           `json:"title"`
	Description    string           `json:"description"`
	Category       string           `json:"category"`
	EmploymentType string           `json:"employment_type"`
	Location       string           `json:"location"`
	IsRemote       bool             `json:"is_remote"`
	SalaryMin      *numeric.Decimal `json:"salary_min"`
	SalaryMax      *numeric.Decimal `json:"salary_max"`
	Currency       string           `json:"currency" transform:"uppercase"`
	ClosesAt       string           `json:"closes_at"`
}

func (f *JobRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(20000)),
		rule.Field(&f.Category, rule.Max(120)),
		rule.Field(&f.EmploymentType, rule.In("full_time", "part_time", "contract", "internship", "volunteer")),
		rule.Field(&f.Location, rule.Max(200)),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func Companies(r *web.Request) *web.Response {
	companies, err := model.Query[models.Company]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(companies)
}

func ShowCompany(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}

	jobs, err := model.Query[models.Job]().
		Where("company_id", "=", company.ID).
		Where("status", "=", string(models.JobPublished)).
		OrderByDesc("published_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"company": company, "jobs": jobs})
}

func StoreCompany(r *web.Request) *web.Response {
	form, err := r.Validate[CompanyRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	company := models.Company{
		Name:        form.Name,
		Slug:        support.Slug(form.Name) + "-" + shortID(),
		Description: optional(form.Description),
		Website:     optional(form.Website),
		Industry:    optional(form.Industry),
		LogoPath:    optional(form.LogoPath),
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &company); err != nil {
		return web.Fail(err)
	}

	return web.Created(company)
}

type JobFilters struct {
	Q              string `json:"q"`
	Location       string `json:"location"`
	Category       string `json:"category"`
	Remote         string `json:"remote"`
	EmploymentType string `json:"employment_type"`
}

func Jobs(r *web.Request) *web.Response {
	filters, err := r.Query[JobFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Job]().
		Where("status", "=", string(models.JobPublished)).
		With("company", "poster")

	if q := strings.TrimSpace(filters.Q); q != "" {
		like := "%" + q + "%"
		query = query.WhereGroup(func(x *model.Builder[models.Job]) *model.Builder[models.Job] {
			return x.WhereLike("title", like, false).OrWhereLike("description", like, false)
		})
	}
	if filters.Location != "" {
		query = query.WhereLike("location", "%"+filters.Location+"%", false)
	}
	if filters.Category != "" {
		query = query.Where("category", "=", filters.Category)
	}
	if filters.Remote == "true" || filters.Remote == "1" {
		query = query.Where("is_remote", "=", true)
	}
	if filters.EmploymentType != "" {
		query = query.Where("employment_type", "=", filters.EmploymentType)
	}

	jobs, err := query.OrderByDesc("published_at").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(jobs)
}

func ShowJob(r *web.Request) *web.Response {
	job, err := model.FromRoute[models.Job](r, "job")
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Job]().
		Where("id", "=", job.ID).
		With("company", "poster").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func StoreJob(r *web.Request) *web.Response {
	form, err := r.Validate[JobRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	company, err := model.Query[models.Company]().Where("id", "=", form.CompanyID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if company.CreatedBy != user.ID && !hasCareerRole(r) {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("You can only post for your own company.")})
	}

	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}
	kind := form.EmploymentType
	if kind == "" {
		kind = "full_time"
	}

	job := models.Job{
		CompanyID:      company.ID,
		PostedBy:       user.ID,
		Title:          form.Title,
		Slug:           support.Slug(form.Title) + "-" + shortID(),
		Description:    form.Description,
		Category:       optional(form.Category),
		EmploymentType: kind,
		Location:       optional(form.Location),
		IsRemote:       form.IsRemote,
		SalaryMin:      form.SalaryMin,
		SalaryMax:      form.SalaryMax,
		Currency:       currency,
	}
	if closes, err := time.Parse(time.RFC3339, form.ClosesAt); err == nil {
		job.ClosesAt = &closes
	}

	if err := model.Create(r, &job); err != nil {
		return web.Fail(err)
	}

	return web.Created(job)
}

func UpdateJob(r *web.Request) *web.Response {
	job, err := managedJob(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[JobRequest]()
	if err != nil {
		return web.Fail(err)
	}

	job.Title = form.Title
	job.Description = form.Description
	job.Category = optional(form.Category)
	if form.EmploymentType != "" {
		job.EmploymentType = form.EmploymentType
	}
	job.Location = optional(form.Location)
	job.IsRemote = form.IsRemote
	job.SalaryMin = form.SalaryMin
	job.SalaryMax = form.SalaryMax
	if form.Currency != "" {
		job.Currency = form.Currency
	}

	if err := model.Save(r, job); err != nil {
		return web.Fail(err)
	}

	return web.JSON(job)
}

func DestroyJob(r *web.Request) *web.Response {
	job, err := managedJob(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, job); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func PublishJob(r *web.Request) *web.Response {
	job, err := managedJob(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	job.Status = models.JobPublished
	job.PublishedAt = &now
	if err := model.Save(r, job); err != nil {
		return web.Fail(err)
	}

	return web.JSON(job)
}

func CloseJob(r *web.Request) *web.Response {
	job, err := managedJob(r)
	if err != nil {
		return web.Fail(err)
	}

	job.Status = models.JobClosed
	if err := model.Save(r, job); err != nil {
		return web.Fail(err)
	}

	return web.JSON(job)
}

type ApplicationRequest struct {
	CoverLetter string `json:"cover_letter"`
	ResumePath  string `json:"resume_path"`
}

func (f *ApplicationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CoverLetter, rule.Max(8000)),
		rule.Field(&f.ResumePath, rule.Max(500)),
	)
}

func Applications(r *web.Request) *web.Response {
	job, err := managedJob(r)
	if err != nil {
		return web.Fail(err)
	}

	applications, err := model.Query[models.JobApplication]().
		Where("job_id", "=", job.ID).
		With("applicant").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(applications)
}

func StoreApplication(r *web.Request) *web.Response {
	job, err := model.FromRoute[models.Job](r, "job")
	if err != nil {
		return web.Fail(err)
	}
	if job.Status != models.JobPublished {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This vacancy is not open.")})
	}

	form, err := r.Validate[ApplicationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if job.PostedBy == user.ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot apply to your own vacancy.")})
	}

	exists, err := model.Query[models.JobApplication]().
		Where("job_id", "=", job.ID).
		Where("applicant_id", "=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You have already applied.")})
	}

	application := models.JobApplication{
		JobID:       job.ID,
		ApplicantID: user.ID,
		CoverLetter: optional(form.CoverLetter),
		ResumePath:  optional(form.ResumePath),
	}
	if err := model.Create(r, &application); err != nil {
		return web.Fail(err)
	}
	_ = recordEvent(r, &application, "", string(application.Status), "Application submitted")

	return web.Created(application)
}

func ShowApplication(r *web.Request) *web.Response {
	application, err := model.FromRoute[models.JobApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if application.ApplicantID != user.ID {
		if _, err := managedJobByID(r, application.JobID); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(application)
}

func Shortlist(r *web.Request) *web.Response {
	return transition(r, models.ApplicationShortlisted, "shortlisted")
}

func Reject(r *web.Request) *web.Response {
	return transition(r, models.ApplicationRejected, "rejected")
}

func Interview(r *web.Request) *web.Response {
	return transition(r, models.ApplicationInterview, "interview invited")
}

func Offer(r *web.Request) *web.Response {
	return transition(r, models.ApplicationOffer, "offer extended")
}

func Accept(r *web.Request) *web.Response {
	return applicantTransition(r, models.ApplicationOffer, models.ApplicationAccepted)
}

func Decline(r *web.Request) *web.Response {
	return applicantTransition(r, models.ApplicationOffer, models.ApplicationDeclined)
}

func Withdraw(r *web.Request) *web.Response {
	application, err := model.FromRoute[models.JobApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if application.ApplicantID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Application not found.")})
	}
	if terminal(application.Status) {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This application is already closed.")})
	}

	return saveTransition(r, &application, models.ApplicationWithdrawn, "withdrawn by applicant")
}

type ReferralRequest struct {
	CandidateID *int64 `json:"candidate_id"`
	Note        string `json:"note"`
}

func StoreReferral(r *web.Request) *web.Response {
	job, err := model.FromRoute[models.Job](r, "job")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReferralRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	referral := models.Referral{
		JobID:       job.ID,
		ReferrerID:  user.ID,
		CandidateID: form.CandidateID,
		Note:        optional(form.Note),
	}
	if err := model.Create(r, &referral); err != nil {
		return web.Fail(err)
	}

	return web.Created(referral)
}

type ResourceRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Link  string `json:"link"`
}

func (f *ResourceRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Max(20000)),
		rule.Field(&f.Link, rule.URL, rule.Max(2048)),
	)
}

func Resources(r *web.Request) *web.Response {
	resources, err := model.Query[models.CareerResource]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(resources)
}

func StoreResource(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("career_administrator", "content_editor", "super_administrator")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ResourceRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	resource := models.CareerResource{
		Title:     form.Title,
		Body:      optional(form.Body),
		Link:      optional(form.Link),
		CreatedBy: user.ID,
	}
	if err := model.Create(r, &resource); err != nil {
		return web.Fail(err)
	}

	return web.Created(resource)
}

func transition(r *web.Request, to models.ApplicationStatus, note string) *web.Response {
	application, err := model.FromRoute[models.JobApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := managedJobByID(r, application.JobID); err != nil {
		return web.Fail(err)
	}
	if !allowed(application.Status, to) {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This application cannot move to that status.")})
	}

	return saveTransition(r, &application, to, note)
}

func applicantTransition(r *web.Request, from, to models.ApplicationStatus) *web.Response {
	application, err := model.FromRoute[models.JobApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if application.ApplicantID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Application not found.")})
	}
	if application.Status != from {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This action is not available yet.")})
	}

	return saveTransition(r, &application, to, string(to))
}

func saveTransition(r *web.Request, application *models.JobApplication, to models.ApplicationStatus, note string) *web.Response {
	from := application.Status
	application.Status = to
	if err := model.Save(r, application); err != nil {
		return web.Fail(err)
	}
	_ = recordEvent(r, application, string(from), string(to), note)

	return web.JSON(application)
}

func recordEvent(r *web.Request, application *models.JobApplication, from, to, note string) error {
	user := models.CurrentUser(r.Context())
	event := models.JobApplicationEvent{
		ApplicationID: application.ID,
		ActorID:       &user.ID,
		ToStatus:      to,
		Notes:         optional(note),
	}
	if from != "" {
		event.FromStatus = &from
	}

	return model.Create(r, &event)
}

func managedJob(r *web.Request) (*models.Job, error) {
	job, err := model.FromRoute[models.Job](r, "job")
	if err != nil {
		return nil, err
	}

	return managedJobByID(r, job.ID)
}

func managedJobByID(r *web.Request, jobID uuid.UUID) (*models.Job, error) {
	job, err := model.Query[models.Job]().Where("id", "=", jobID).First(r)
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if job.PostedBy == user.ID || hasCareerRole(r) {
		return &job, nil
	}
	if job.Company != nil && job.Company.CreatedBy == user.ID {
		return &job, nil
	}

	company, err := model.Query[models.Company]().Where("id", "=", job.CompanyID).First(r)
	if err != nil {
		return nil, err
	}
	if company.CreatedBy == user.ID {
		return &job, nil
	}

	return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Vacancy not found.")}
}

func hasCareerRole(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("career_administrator", "super_administrator", "association_president")) == nil
}

func allowed(from, to models.ApplicationStatus) bool {
	switch to {
	case models.ApplicationShortlisted:
		return from == models.ApplicationSubmitted
	case models.ApplicationInterview:
		return from == models.ApplicationShortlisted
	case models.ApplicationOffer:
		return from == models.ApplicationInterview
	case models.ApplicationRejected:
		return from != models.ApplicationRejected && from != models.ApplicationWithdrawn && from != models.ApplicationAccepted
	}

	return false
}

func terminal(status models.ApplicationStatus) bool {
	return status == models.ApplicationRejected || status == models.ApplicationWithdrawn || status == models.ApplicationDeclined || status == models.ApplicationAccepted
}

func shortID() string {
	return uuid.New().String()[:8]
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
