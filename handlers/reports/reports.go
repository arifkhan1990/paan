// Package reports implements leadership analytics and export requests
// (PA-22). Every endpoint here requires an authorized governance or finance
// role; counts never include private profile fields.
package reports

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

func Overview(r *web.Request) *web.Response {
	if err := requireLeadership(r); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	verified, err := db.Table("users").WhereNotNull("email_verified_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	memberships, err := db.Table("memberships").Where("status", "=", "active").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	profiles, err := model.Query[models.AlumniProfile]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	events, err := model.Query[models.Event]().Where("starts_at", ">", date.Now(r)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	posts, err := db.Table("posts").Where("status", "=", "published").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"users":              users,
		"verified_users":     verified,
		"active_memberships": memberships,
		"profiles":           profiles,
		"upcoming_events":    events,
		"published_posts":    posts,
		"generated_at":       date.Now(r),
	})
}

type distributionRow struct {
	Value string `json:"value"`
	Total int64  `json:"total"`
}

func Membership(r *web.Request) *web.Response {
	if err := requireLeadership(r); err != nil {
		return web.Fail(err)
	}

	statuses, err := distribution(r, "memberships", "status", nil)
	if err != nil {
		return web.Fail(err)
	}
	countries, err := distribution(r, "alumni_profiles", "country", func(q *db.Query) *db.Query {
		return q.Where("country", "!=", "")
	})
	if err != nil {
		return web.Fail(err)
	}
	industries, err := distribution(r, "alumni_profiles", "industry", func(q *db.Query) *db.Query {
		return q.Where("industry", "!=", "")
	})
	if err != nil {
		return web.Fail(err)
	}
	years, err := yearDistribution(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"statuses":         statuses,
		"countries":        countries,
		"industries":       industries,
		"graduation_years": years,
	})
}

func Engagement(r *web.Request) *web.Response {
	if err := requireLeadership(r); err != nil {
		return web.Fail(err)
	}

	posts, _ := db.Table("posts").Where("status", "=", "published").Count(r)
	comments, _ := model.Query[models.Comment]().Count(r)
	reactions, _ := model.Query[models.Reaction]().Count(r)
	connections, _ := db.Table("connections").Where("status", "=", "accepted").Count(r)
	registrations, _ := model.Query[models.EventRegistration]().Count(r)
	matches, _ := db.Table("mentorship_matches").Where("status", "=", "active").Count(r)
	applications, _ := model.Query[models.JobApplication]().Count(r)

	return web.JSON(map[string]any{
		"posts":                posts,
		"comments":             comments,
		"reactions":            reactions,
		"accepted_connections": connections,
		"event_registrations":  registrations,
		"active_mentorships":   matches,
		"job_applications":     applications,
	})
}

func Finance(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequireAnyRole("treasurer", "finance_approver", "auditor", "super_administrator", "association_president")); err != nil {
		return web.Fail(err)
	}

	donations, err := db.Table("donations").
		Where("status", "=", "succeeded").
		Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return web.Fail(err)
	}
	refunds, err := db.Table("donations").
		Where("status", "=", "refunded").
		Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return web.Fail(err)
	}
	expenses, err := db.Table("finance_expenses").
		Where("status", "=", "paid").
		Sum[numeric.Decimal](r, "amount")
	if err != nil {
		return web.Fail(err)
	}

	campaigns, err := model.Query[models.DonationCampaign]().
		OrderByDesc("created_at").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"donations_total": donations,
		"refunds_total":   refunds,
		"expenses_paid":   expenses,
		"campaigns":       campaigns,
	})
}

type ExportRequest struct {
	Report string `json:"report"`
	Format string `json:"format"`
}

func (f *ExportRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Report, rule.Required, rule.In("membership", "engagement", "finance", "overview")),
		rule.Field(&f.Format, rule.In("csv")),
	)
}

func StoreExport(r *web.Request) *web.Response {
	if err := requireLeadership(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ExportRequest]()
	if err != nil {
		return web.Fail(err)
	}
	format := form.Format
	if format == "" {
		format = "csv"
	}

	user := models.CurrentUser(r.Context())
	export := models.ReportExport{
		Report:      form.Report,
		Format:      format,
		Status:      "ready",
		RequestedBy: user.ID,
	}
	if err := model.Create(r, &export); err != nil {
		return web.Fail(err)
	}
	contents, err := buildCSV(r, form.Report)
	if err != nil {
		return web.Fail(err)
	}
	path := "exports/" + export.ID.String() + ".csv"
	if err := storage.Put(r, path, contents); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	export.Path = &path
	export.Status = "ready"
	export.CompletedAt = &now
	if err := model.Save(r, &export); err != nil {
		return web.Fail(err)
	}

	return web.Created(export)
}

func Exports(r *web.Request) *web.Response {
	if err := requireLeadership(r); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	query := model.Query[models.ReportExport]().OrderByDesc("created_at")
	if !isLeadership(r) {
		query = query.Where("requested_by", "=", user.ID)
	}

	exports, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(exports)
}

func DownloadExport(r *web.Request) *web.Response {
	export, err := model.FromRoute[models.ReportExport](r, "export")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if export.RequestedBy != user.ID && !isLeadership(r) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Export not found.")})
	}
	if export.Path == nil || export.Status != "ready" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This export is not ready.")})
	}

	return web.DiskDownload(storage.From(r), *export.Path, "paan-"+export.Report+".csv")
}

func buildCSV(r *web.Request, report string) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	write := func(rows ...[]string) error {
		for _, row := range rows {
			if err := writer.Write(row); err != nil {
				return err
			}
		}

		return nil
	}

	switch report {
	case "membership":
		if err := write([]string{"dimension", "value", "total"}); err != nil {
			return nil, err
		}
		statuses, err := distribution(r, "memberships", "status", nil)
		if err != nil {
			return nil, err
		}
		for _, row := range statuses {
			_ = write([]string{"status", row.Value, fmt.Sprint(row.Total)})
		}
		countries, err := distribution(r, "alumni_profiles", "country", func(q *db.Query) *db.Query {
			return q.Where("country", "!=", "")
		})
		if err != nil {
			return nil, err
		}
		for _, row := range countries {
			_ = write([]string{"country", row.Value, fmt.Sprint(row.Total)})
		}
		years, err := yearDistribution(r)
		if err != nil {
			return nil, err
		}
		for _, row := range years {
			_ = write([]string{"graduation_year", fmt.Sprint(row.Value), fmt.Sprint(row.Total)})
		}
	case "finance":
		if err := write([]string{"metric", "amount"}); err != nil {
			return nil, err
		}
		donations, _ := db.Table("donations").Where("status", "=", "succeeded").Sum[numeric.Decimal](r, "amount")
		refunds, _ := db.Table("donations").Where("status", "=", "refunded").Sum[numeric.Decimal](r, "amount")
		expenses, _ := db.Table("finance_expenses").Where("status", "=", "paid").Sum[numeric.Decimal](r, "amount")
		_ = write([]string{"donations_succeeded", donations.String()})
		_ = write([]string{"donations_refunded", refunds.String()})
		_ = write([]string{"expenses_paid", expenses.String()})
	case "engagement":
		if err := write([]string{"metric", "total"}); err != nil {
			return nil, err
		}
		posts, _ := db.Table("posts").Where("status", "=", "published").Count(r)
		comments, _ := model.Query[models.Comment]().Count(r)
		connections, _ := db.Table("connections").Where("status", "=", "accepted").Count(r)
		registrations, _ := model.Query[models.EventRegistration]().Count(r)
		_ = write([]string{"published_posts", fmt.Sprint(posts)})
		_ = write([]string{"comments", fmt.Sprint(comments)})
		_ = write([]string{"accepted_connections", fmt.Sprint(connections)})
		_ = write([]string{"event_registrations", fmt.Sprint(registrations)})
	default:
		if err := write([]string{"metric", "value"}); err != nil {
			return nil, err
		}
		users, _ := model.Query[models.User]().Count(r)
		memberships, _ := db.Table("memberships").Where("status", "=", "active").Count(r)
		profiles, _ := model.Query[models.AlumniProfile]().Count(r)
		_ = write([]string{"users", fmt.Sprint(users)})
		_ = write([]string{"active_memberships", fmt.Sprint(memberships)})
		_ = write([]string{"profiles", fmt.Sprint(profiles)})
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func ShowExport(r *web.Request) *web.Response {
	export, err := model.FromRoute[models.ReportExport](r, "export")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if export.RequestedBy != user.ID && !isLeadership(r) {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Export not found.")})
	}

	return web.JSON(export)
}

type yearRow struct {
	Value int64 `json:"value"`
	Total int64 `json:"total"`
}

func yearDistribution(r *web.Request) ([]yearRow, error) {
	return db.Table("academic_cohorts").
		Select("graduation_year").
		SelectRaw("count(*) as total").
		WhereNotNull("graduation_year").
		GroupBy("graduation_year").
		OrderByDesc("total").
		Limit(50).
		Get[yearRow](r)
}

func distribution(r *web.Request, table, column string, scope func(*db.Query) *db.Query) ([]distributionRow, error) {
	query := db.Table(table).
		Select(column).
		SelectRaw("count(*) as total").
		WhereNotNull(column).
		GroupBy(column).
		OrderByDesc("total").
		Limit(50)
	if scope != nil {
		query = scope(query)
	}

	return query.Get[distributionRow](r)
}

func requireLeadership(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole(
		"association_president", "general_secretary", "super_administrator", "auditor",
	))
}

func isLeadership(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole(
		"association_president", "general_secretary", "super_administrator", "auditor",
	)) == nil
}
