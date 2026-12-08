// Package academic implements the academic registry: universities, faculties,
// departments, degree programmes, cohorts, and alumni academic records
// (PA-03). Reads are available to members; writes belong to academic and
// membership administrators.
package academic

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/support"
)

type UniversityRequest struct {
	Name    string `json:"name"`
	Slug    string `json:"slug" transform:"lowercase"`
	Country string `json:"country" transform:"uppercase"`
	Website string `json:"website"`
}

func (f *UniversityRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Slug, rule.Max(200)),
		rule.Field(&f.Country, rule.Required, rule.Max(2)),
		rule.Field(&f.Website, rule.URL, rule.Max(2048)),
	)
}

type FacultyRequest struct {
	UniversityID string `json:"university_id"`
	Name         string `json:"name"`
	Slug         string `json:"slug" transform:"lowercase"`
}

func (f *FacultyRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UniversityID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
	)
}

type DepartmentRequest struct {
	FacultyID string `json:"faculty_id"`
	Name      string `json:"name"`
	Slug      string `json:"slug" transform:"lowercase"`
	Code      string `json:"code"`
	IsActive  *bool  `json:"is_active"`
}

func (f *DepartmentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FacultyID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Code, rule.Max(20)),
	)
}

type ProgrammeRequest struct {
	DepartmentID  string `json:"department_id"`
	Name          string `json:"name"`
	Code          string `json:"code"`
	Level         string `json:"level"`
	DurationYears *int64 `json:"duration_years"`
}

func (f *ProgrammeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DepartmentID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Code, rule.Max(20)),
		rule.Field(&f.Level, rule.Required, rule.In("certificate", "diploma", "undergraduate", "postgraduate")),
	)
}

type CohortRequest struct {
	DepartmentID   string `json:"department_id"`
	ProgrammeID    string `json:"programme_id"`
	Label          string `json:"label"`
	StartYear      int64  `json:"start_year"`
	GraduationYear *int64 `json:"graduation_year"`
}

func (f *CohortRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DepartmentID, rule.Required, rule.UUID),
		rule.Field(&f.Label, rule.Required, rule.Max(100)),
		rule.Field(&f.StartYear, rule.Required),
	)
}

type RecordRequest struct {
	UserID             *int64 `json:"user_id"`
	DepartmentID       string `json:"department_id"`
	ProgrammeID        string `json:"programme_id"`
	CohortID           string `json:"cohort_id"`
	RegistrationNumber string `json:"registration_number"`
	EnrollmentDate     string `json:"enrollment_date"`
	GraduationDate     string `json:"graduation_date"`
	Status             string `json:"status"`
}

func (f *RecordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DepartmentID, rule.Required, rule.UUID),
		rule.Field(&f.ProgrammeID, rule.Required, rule.UUID),
		rule.Field(&f.RegistrationNumber, rule.Max(50)),
		rule.Field(&f.Status, rule.In("enrolled", "graduated", "withdrawn", "suspended")),
	)
}

func Universities(r *web.Request) *web.Response {
	items, err := model.Query[models.University]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func ShowUniversity(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.University](r, "university")
	if err != nil {
		return web.Fail(err)
	}

	faculties, err := model.Query[models.Faculty]().Where("university_id", "=", item.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"university": item, "faculties": faculties})
}

func StoreUniversity(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UniversityRequest]()
	if err != nil {
		return web.Fail(err)
	}
	slug := form.Slug
	if slug == "" {
		slug = support.Slug(form.Name)
	}

	item := models.University{Name: form.Name, Slug: slug, Country: form.Country, Website: optional(form.Website)}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func Faculties(r *web.Request) *web.Response {
	items, err := model.Query[models.Faculty]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func ShowFaculty(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Faculty](r, "faculty")
	if err != nil {
		return web.Fail(err)
	}

	departments, err := model.Query[models.Department]().Where("faculty_id", "=", item.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"faculty": item, "departments": departments})
}

func StoreFaculty(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FacultyRequest]()
	if err != nil {
		return web.Fail(err)
	}
	slug := form.Slug
	if slug == "" {
		slug = support.Slug(form.Name)
	}

	item := models.Faculty{UniversityID: parseUUID(form.UniversityID), Name: form.Name, Slug: slug}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func Departments(r *web.Request) *web.Response {
	items, err := model.Query[models.Department]().Where("is_active", "=", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func ShowDepartment(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Department](r, "department")
	if err != nil {
		return web.Fail(err)
	}

	programmes, err := model.Query[models.DegreeProgramme]().Where("department_id", "=", item.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"department": item, "programmes": programmes})
}

func StoreDepartment(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DepartmentRequest]()
	if err != nil {
		return web.Fail(err)
	}
	slug := form.Slug
	if slug == "" {
		slug = support.Slug(form.Name)
	}

	item := models.Department{FacultyID: parseUUID(form.FacultyID), Name: form.Name, Slug: slug, Code: optional(form.Code), IsActive: true}
	if form.IsActive != nil {
		item.IsActive = *form.IsActive
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func UpdateDepartment(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.Department](r, "department")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DepartmentRequest]()
	if err != nil {
		return web.Fail(err)
	}
	item.Name = form.Name
	if form.Slug != "" {
		item.Slug = form.Slug
	}
	item.Code = optional(form.Code)
	if form.IsActive != nil {
		item.IsActive = *form.IsActive
	}
	if err := model.Save(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.JSON(item)
}

func Programmes(r *web.Request) *web.Response {
	items, err := model.Query[models.DegreeProgramme]().Where("is_active", "=", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func ShowProgramme(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.DegreeProgramme](r, "programme")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(item)
}

func StoreProgramme(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProgrammeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.DegreeProgramme{
		DepartmentID:  parseUUID(form.DepartmentID),
		Name:          form.Name,
		Code:          optional(form.Code),
		Level:         models.DegreeLevel(form.Level),
		DurationYears: form.DurationYears,
		IsActive:      true,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func Cohorts(r *web.Request) *web.Response {
	items, err := model.Query[models.AcademicCohort]().OrderByDesc("start_year").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(items)
}

func ShowCohort(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.AcademicCohort](r, "cohort")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(item)
}

func StoreCohort(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CohortRequest]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.AcademicCohort{
		DepartmentID:   parseUUID(form.DepartmentID),
		Label:          form.Label,
		StartYear:      form.StartYear,
		GraduationYear: form.GraduationYear,
	}
	if form.ProgrammeID != "" {
		id := parseUUID(form.ProgrammeID)
		item.ProgrammeID = &id
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.Created(item)
}

func Records(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	query := model.Query[models.AcademicRecord]().
		With("department", "programme").
		OrderByDesc("created_at")
	if !canManage(r) {
		query = query.Where("user_id", "=", user.ID)
	}

	records, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(records)
}

func ShowRecord(r *web.Request) *web.Response {
	record, err := model.FromRoute[models.AcademicRecord](r, "record")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage(r) && (record.UserID == nil || *record.UserID != models.CurrentUser(r.Context()).ID) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Record not found.")})
	}

	return web.JSON(record)
}

func StoreRecord(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RecordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	record := models.AcademicRecord{
		UserID:             form.UserID,
		DepartmentID:       parseUUID(form.DepartmentID),
		ProgrammeID:        parseUUID(form.ProgrammeID),
		RegistrationNumber: optional(form.RegistrationNumber),
		Status:             models.AcademicRecordStatus(form.Status),
	}
	if record.Status == "" {
		record.Status = models.AcademicStatusEnrolled
	}
	if form.CohortID != "" {
		id := parseUUID(form.CohortID)
		record.CohortID = &id
	}
	applyRecordDates(&record, form.EnrollmentDate, form.GraduationDate)

	if err := model.Create(r, &record); err != nil {
		return web.Fail(err)
	}

	return web.Created(record)
}

func UpdateRecord(r *web.Request) *web.Response {
	if err := requireAcademicAdmin(r); err != nil {
		return web.Fail(err)
	}

	record, err := model.FromRoute[models.AcademicRecord](r, "record")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RecordRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.UserID != nil {
		record.UserID = form.UserID
	}
	if form.Status != "" {
		record.Status = models.AcademicRecordStatus(form.Status)
	}
	record.RegistrationNumber = optional(form.RegistrationNumber)
	applyRecordDates(&record, form.EnrollmentDate, form.GraduationDate)

	if err := model.Save(r, &record); err != nil {
		return web.Fail(err)
	}

	return web.JSON(record)
}

func requireAcademicAdmin(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("academic_administrator", "membership_officer", "super_administrator", "association_president"))
}

func canManage(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("academic_administrator", "membership_officer", "super_administrator", "association_president")) == nil
}

func applyRecordDates(record *models.AcademicRecord, enrollment, graduation string) {
	record.EnrollmentDate = nil
	record.GraduationDate = nil
	if parsed, err := date.Parse(enrollment); err == nil {
		record.EnrollmentDate = &parsed
	}
	if parsed, err := date.Parse(graduation); err == nil {
		record.GraduationDate = &parsed
	}
}

func parseUUID(value string) uuid.UUID {
	parsed, _ := uuid.Parse(value)
	return parsed
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
