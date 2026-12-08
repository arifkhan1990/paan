// Package directory implements privacy-aware alumni discovery: members find
// each other by name, batch, department, country, industry, and company, and
// every result respects the member's visibility choices (PA-07).
package directory

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q              string `json:"q"`
	Country        string `json:"country"`
	City           string `json:"city"`
	Industry       string `json:"industry"`
	Company        string `json:"company"`
	DepartmentID   string `json:"department_id"`
	GraduationYear *int64 `json:"graduation_year"`
}

// Index returns one page of directory-visible alumni. Visibility is enforced
// in the query, not after loading: a private profile never reaches the
// response (PA-07, privacy requirements §4).
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	ids, err := visibleIDs(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	if len(ids) == 0 {
		return web.JSON(map[string]any{"data": []any{}, "total": 0})
	}

	profiles, err := model.Query[models.AlumniProfile]().
		WhereIn("id", ids).
		With("user", "employments", "skills").
		OrderByDesc("featured").
		OrderBy("updated_at").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())

	return web.JSON(profiles.Map(func(profile models.AlumniProfile) map[string]any {
		return Projection(&profile, user)
	}))
}

func Show(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.AlumniProfile](r, "profile")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if !canView(r, &profile, user) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Profile not found.")})
	}

	loaded, err := model.Query[models.AlumniProfile]().
		Where("id", "=", profile.ID).
		With("user", "employments", "educations", "skills", "links").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(Projection(&loaded, user))
}

// Search is an alias for Index kept as its own endpoint so clients can use a
// dedicated search surface without changing the browse experience.
func Search(r *web.Request) *web.Response {
	return Index(r)
}

func Facets(r *web.Request) *web.Response {
	countries, err := facet(r, "country")
	if err != nil {
		return web.Fail(err)
	}
	industries, err := facet(r, "industry")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"countries":  countries,
		"industries": industries,
	})
}

type SavedRequest struct {
	ProfileID string `json:"profile_id"`
}

func (f *SavedRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProfileID, rule.Required, rule.UUID),
	)
}

func Saved(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errors.New("Unauthenticated.")})
	}

	profiles, err := model.Query[models.AlumniProfile]().
		Join("saved_members", "saved_members.profile_id", "=", "alumni_profiles.id").
		Where("saved_members.user_id", "=", user.ID).
		With("user", "employments", "skills", "links").
		OrderBy("saved_members.created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, 0, len(profiles))
	for i := range profiles {
		rows = append(rows, Projection(&profiles[i], user))
	}

	return web.JSON(rows)
}

func StoreSaved(r *web.Request) *web.Response {
	form, err := r.Validate[SavedRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errors.New("Unauthenticated.")})
	}

	_, _, err = model.FirstOrCreate[models.SavedMember](r,
		db.Values{"user_id": user.ID, "profile_id": form.ProfileID},
		db.Values{},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"message": "Alumnus saved."})
}

func DestroySaved(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errors.New("Unauthenticated.")})
	}

	_, err := model.Query[models.SavedMember]().
		Where("user_id", "=", user.ID).
		Where("profile_id", "=", r.PathValue("profile")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func visibleIDs(r *web.Request, filters Filters) ([]string, error) {
	query := db.Table("alumni_profiles").
		Join("users", "users.id", "=", "alumni_profiles.user_id").
		Select("alumni_profiles.id").
		Where("alumni_profiles.is_directory_visible", "=", true).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.Where("alumni_profiles.visibility", "=", "public").
				OrWhere("alumni_profiles.visibility", "=", "verified_members")
		})

	if filters.Q != "" {
		like := "%" + strings.TrimSpace(filters.Q) + "%"
		query = query.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("users.name", like, false).
				OrWhereLike("alumni_profiles.headline", like, false).
				OrWhereLike("alumni_profiles.current_company", like, false).
				OrWhereLike("alumni_profiles.job_title", like, false)
		})
	}
	if filters.Country != "" {
		query = query.Where("alumni_profiles.country", "=", strings.ToUpper(filters.Country))
	}
	if filters.City != "" {
		query = query.WhereLike("alumni_profiles.city", "%"+filters.City+"%", false)
	}
	if filters.Industry != "" {
		query = query.Where("alumni_profiles.industry", "=", filters.Industry)
	}
	if filters.Company != "" {
		query = query.WhereLike("alumni_profiles.current_company", "%"+filters.Company+"%", false)
	}
	if filters.DepartmentID != "" {
		query = query.WhereExists(
			db.Table("academic_records").
				Select("1").
				WhereColumn("academic_records.user_id", "=", "alumni_profiles.user_id").
				Where("academic_records.department_id", "=", filters.DepartmentID),
		)
	}
	if filters.GraduationYear != nil {
		query = query.WhereExists(
			db.Table("academic_records").
				Join("academic_cohorts", "academic_cohorts.id", "=", "academic_records.cohort_id").
				Select("1").
				WhereColumn("academic_records.user_id", "=", "alumni_profiles.user_id").
				Where("academic_cohorts.graduation_year", "=", *filters.GraduationYear),
		)
	}

	ids, err := query.OrderByDesc("alumni_profiles.featured").OrderBy("alumni_profiles.id").Pluck[string](r, "alumni_profiles.id")
	if err != nil {
		return nil, err
	}

	return ids, nil
}

type facetRow struct {
	Value string `json:"value"`
	Total int64  `json:"total"`
}

func facet(r *web.Request, column string) ([]facetRow, error) {
	rows, err := db.Table("alumni_profiles").
		Select(column).
		SelectRaw("count(*) as total").
		Where("is_directory_visible", "=", true).
		WhereNotNull(column).
		GroupBy(column).
		OrderByDesc("total").
		Limit(50).
		Get[facetRow](r)
	if err != nil {
		return nil, err
	}

	return rows, nil
}

func canView(_ *web.Request, profile *models.AlumniProfile, user *models.User) bool {
	if user != nil && profile.UserID == user.ID {
		return true
	}
	if !profile.IsDirectoryVisible {
		return false
	}

	switch profile.Visibility {
	case models.VisibilityPublic, models.VisibilityVerifiedMembers:
		return true
	default:
		return false
	}
}

// Projection is the allow-listed directory payload. It never includes the
// member's account row, so contact data such as email cannot leak through a
// directory listing (PA-06-002, PA-07-002).
func Projection(profile *models.AlumniProfile, user *models.User) map[string]any {
	payload := map[string]any{
		"id":                   profile.ID,
		"headline":             profile.Headline,
		"bio":                  profile.Bio,
		"photo_path":           profile.PhotoPath,
		"country":              profile.Country,
		"city":                 profile.City,
		"industry":             profile.Industry,
		"current_company":      profile.CurrentCompany,
		"job_title":            profile.JobTitle,
		"expertise":            profile.Expertise,
		"is_directory_visible": profile.IsDirectoryVisible,
		"featured":             profile.Featured,
		"employments":          profile.Employments,
		"educations":           profile.Educations,
		"skills":               profile.Skills,
		"links":                profile.Links,
	}
	if profile.User != nil {
		payload["name"] = profile.User.Name
	}
	if user != nil && profile.UserID == user.ID {
		payload["own"] = true
	}

	return payload
}
