// Package fundraising implements donation campaigns, donations and receipts,
// refunds, scholarship programmes, and scholarship applications (PA-15,
// PA-16).
package fundraising

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/models"
	"app/policies"
	"app/support"
)

type CampaignRequest struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	GoalAmount  numeric.Decimal `json:"goal_amount"`
	Currency    string          `json:"currency" transform:"uppercase"`
}

func (f *CampaignRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(20000)),
		rule.Field(&f.GoalAmount, rule.Required),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func Campaigns(r *web.Request) *web.Response {
	campaigns, err := model.Query[models.DonationCampaign]().
		WhereIn("status", []string{"active", "completed"}).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(campaigns)
}

func ShowCampaign(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.DonationCampaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(campaign)
}

func StoreCampaign(r *web.Request) *web.Response {
	if err := requireFinanceRole(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CampaignRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.GoalAmount.Sign() <= 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("goal_amount must be greater than zero.")})
	}

	user := models.CurrentUser(r.Context())
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}
	campaign := models.DonationCampaign{
		Title:       form.Title,
		Slug:        support.Slug(form.Title) + "-" + uuid.New().String()[:8],
		Description: form.Description,
		GoalAmount:  form.GoalAmount,
		Currency:    currency,
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &campaign); err != nil {
		return web.Fail(err)
	}

	return web.Created(campaign)
}

func PublishCampaign(r *web.Request) *web.Response {
	if err := requireFinanceRole(r); err != nil {
		return web.Fail(err)
	}

	campaign, err := model.FromRoute[models.DonationCampaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status != "draft" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a draft campaign can be published.")})
	}

	now := date.Now(r)
	campaign.Status = "active"
	campaign.StartsAt = &now
	if err := model.Save(r, &campaign); err != nil {
		return web.Fail(err)
	}

	return web.JSON(campaign)
}

type DonationRequest struct {
	CampaignID string          `json:"campaign_id"`
	Amount     numeric.Decimal `json:"amount"`
	Currency   string          `json:"currency" transform:"uppercase"`
	Provider   string          `json:"provider"`
	Reference  string          `json:"reference"`
}

func (f *DonationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CampaignID, rule.UUID),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Currency, rule.Max(3)),
		rule.Field(&f.Provider, rule.Max(50)),
		rule.Field(&f.Reference, rule.Max(200)),
	)
}

func Donations(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	donations, err := model.Query[models.Donation]().
		Where("donor_id", "=", user.ID).
		With("campaign").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(donations)
}

func ShowDonation(r *web.Request) *web.Response {
	donation, err := model.FromRoute[models.Donation](r, "donation")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	// Allow owner; also allow finance roles (donation.view)
	if donation.DonorID == nil || user == nil || (donation.DonorID != nil && *donation.DonorID != user.ID) {
		if requireFinanceRole(r) != nil {
			return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Donation not found.")})
		}
	}
	// load campaign if desired
	loaded, err := model.Query[models.Donation]().
		Where("id", "=", donation.ID).
		With("campaign").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(loaded)
}

func StoreDonation(r *web.Request) *web.Response {
	form, err := r.Validate[DonationRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Amount.Sign() <= 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("amount must be greater than zero.")})
	}

	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}
	donation := models.Donation{
		DonorID:           &user.ID,
		Amount:            form.Amount,
		Currency:          currency,
		Status:            "succeeded",
		Provider:          optional(form.Provider),
		ProviderReference: optional(form.Reference),
		DonatedAt:         &now,
	}
	if form.CampaignID != "" {
		campaignID := uuid.MustParse(form.CampaignID)
		donation.CampaignID = &campaignID

		duplicate, err := model.Query[models.Donation]().
			Where("provider_reference", "=", form.Reference).
			Where("provider_reference", "!=", "").
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if form.Reference != "" && duplicate {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This payment has already been recorded.")})
		}

		campaign, err := model.Query[models.DonationCampaign]().Where("id", "=", campaignID).First(r)
		if err != nil {
			return web.Fail(err)
		}
		if campaign.Status != "active" {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This campaign is not accepting donations.")})
		}

		campaign.RaisedAmount = campaign.RaisedAmount.Add(form.Amount)
		if campaign.RaisedAmount.Cmp(campaign.GoalAmount) >= 0 {
			campaign.Status = "completed"
		}
		if err := model.Save(r, &campaign); err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Create(r, &donation); err != nil {
		return web.Fail(err)
	}

	receipt := "PAAN-DON-" + uuid.New().String()[:12]
	donation.ReceiptNumber = &receipt
	if err := model.Save(r, &donation); err != nil {
		return web.Fail(err)
	}

	return web.Created(donation)
}

func Receipt(r *web.Request) *web.Response {
	donation, err := ownDonation(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"receipt_number": donation.ReceiptNumber,
		"amount":         donation.Amount,
		"currency":       donation.Currency,
		"donated_at":     donation.DonatedAt,
		"status":         donation.Status,
	})
}

func Refund(r *web.Request) *web.Response {
	if err := requireFinanceRole(r); err != nil {
		return web.Fail(err)
	}

	donation, err := model.FromRoute[models.Donation](r, "donation")
	if err != nil {
		return web.Fail(err)
	}
	if donation.Status != "succeeded" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a succeeded donation can be refunded.")})
	}

	donation.Status = "refunded"
	if err := model.Save(r, &donation); err != nil {
		return web.Fail(err)
	}

	if donation.CampaignID != nil {
		campaign, err := model.Query[models.DonationCampaign]().
			Where("id", "=", *donation.CampaignID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}
		campaign.RaisedAmount = campaign.RaisedAmount.Sub(donation.Amount)
		if err := model.Save(r, &campaign); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(donation)
}

type ScholarshipRequest struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Deadline    string          `json:"deadline"`
}

func (f *ScholarshipRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Required, rule.Max(20000)),
		rule.Field(&f.Amount, rule.Required),
	)
}

func Scholarships(r *web.Request) *web.Response {
	scholarships, err := model.Query[models.Scholarship]().
		WhereIn("status", []string{"open", "closed"}).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(scholarships)
}

func ShowScholarship(r *web.Request) *web.Response {
	scholarship, err := model.FromRoute[models.Scholarship](r, "programme")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(scholarship)
}

func StoreScholarship(r *web.Request) *web.Response {
	if err := requireProgrammeRole(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ScholarshipRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	scholarship := models.Scholarship{
		Title:       form.Title,
		Slug:        support.Slug(form.Title) + "-" + uuid.New().String()[:8],
		Description: form.Description,
		Amount:      form.Amount,
		Status:      "open",
		CreatedBy:   user.ID,
	}

	if parsed, err := date.Parse(form.Deadline); err == nil {
		scholarship.Deadline = &parsed
	}

	if err := model.Create(r, &scholarship); err != nil {
		return web.Fail(err)
	}

	return web.Created(scholarship)
}

type ApplicationRequest struct {
	Statement string `json:"statement"`
}

func (f *ApplicationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Statement, rule.Required, rule.Max(10000)),
	)
}

func Applications(r *web.Request) *web.Response {
	scholarship, err := model.FromRoute[models.Scholarship](r, "programme")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	query := model.Query[models.ScholarshipApplication]().
		Where("scholarship_id", "=", scholarship.ID).
		With("applicant")
	if !hasRole(r, "scholarship_administrator", "super_administrator", "association_president") {
		query = query.Where("applicant_id", "=", user.ID)
	}

	applications, err := query.OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(applications)
}

func StoreApplication(r *web.Request) *web.Response {
	scholarship, err := model.FromRoute[models.Scholarship](r, "programme")
	if err != nil {
		return web.Fail(err)
	}
	if scholarship.Status != "open" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This scholarship is not open.")})
	}

	form, err := r.Validate[ApplicationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	application := models.ScholarshipApplication{
		ScholarshipID: scholarship.ID,
		ApplicantID:   user.ID,
		Statement:     form.Statement,
	}
	if err := model.Create(r, &application); err != nil {
		return web.Fail(err)
	}

	return web.Created(application)
}

func ReviewApplication(r *web.Request) *web.Response {
	return decideApplication(r, "reviewing")
}

func AwardApplication(r *web.Request) *web.Response {
	return decideApplication(r, "awarded")
}

func RejectApplication(r *web.Request) *web.Response {
	return decideApplication(r, "rejected")
}

func decideApplication(r *web.Request, status string) *web.Response {
	if err := requireProgrammeRole(r); err != nil {
		return web.Fail(err)
	}

	application, err := model.FromRoute[models.ScholarshipApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}
	if application.Status == "awarded" || application.Status == "rejected" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This application is already decided.")})
	}

	user := models.CurrentUser(r.Context())
	application.Status = status
	application.ReviewedBy = &user.ID
	if err := model.Save(r, &application); err != nil {
		return web.Fail(err)
	}

	return web.JSON(application)
}

func ownDonation(r *web.Request) (*models.Donation, error) {
	donation, err := model.FromRoute[models.Donation](r, "donation")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if donation.DonorID == nil || *donation.DonorID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Donation not found.")}
	}

	return &donation, nil
}

func requireFinanceRole(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("treasurer", "finance_approver", "super_administrator", "association_president"))
}

func requireProgrammeRole(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("scholarship_administrator", "super_administrator", "association_president", "general_secretary"))
}

func hasRole(r *web.Request, roles ...string) bool {
	return auth.Authorize(r, policies.RequireAnyRole(roles...)) == nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
