package fundraising

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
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

type amountRequest struct {
	Amount   numeric.Decimal `json:"amount"`
	Currency string          `json:"currency" transform:"uppercase"`
}

func (f *amountRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Decimal(2), rule.Min(0)),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

type pledgeRequest struct {
	CampaignID string        `json:"campaign_id"`
	Amount     amountRequest `json:"amount"`
	Schedule   string        `json:"schedule"`
	DueOn      string        `json:"due_on"`
	Anonymous  bool          `json:"anonymous"`
	Note       *string       `json:"note"`
}

func (f *pledgeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CampaignID, rule.Required, rule.UUID),
		rule.Field(&f.Amount.Amount, rule.Required, rule.Decimal(2), rule.Min(0)),
		rule.Field(&f.Amount.Currency, rule.Max(3)),
		rule.Field(&f.Schedule, rule.Required, rule.In("one_time", "monthly", "quarterly", "yearly")),
		rule.Field(&f.DueOn, rule.Date),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func PledgeIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("pledge.view")); err != nil {
		if !hasPermission(r, "pledge.create") {
			return web.Fail(err)
		}
	}

	var filters struct {
		Status   string `json:"status"`
		Campaign string `json:"campaign"`
	}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Pledge]()
	if !hasPermission(r, "pledge.view") {
		query = query.Where("donor_user_id", "=", models.CurrentUser(r).ID)
	}
	if filters.Status != "" {
		query = query.WhereIn("status", strings.Split(filters.Status, ","))
	}
	if filters.Campaign != "" {
		query = query.Where("campaign_id", "=", filters.Campaign)
	}

	pledges, err := query.OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	names := pledgorNames(r, pledges)
	for i := range pledges {
		pledges[i].PledgorName = names[pledges[i].DonorUserID]
		if pledges[i].Anonymous {
			pledges[i].PledgorName = "Anonymous"
		}
	}

	return web.JSON(pledges)
}

func PledgeStore(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("pledge.create")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[pledgeRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Amount.Amount.Sign() <= 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("amount must be greater than zero.")})
	}

	campaignID, err := uuid.Parse(form.CampaignID)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.DonationCampaign]().Where("id", "=", campaignID).First(r); err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Campaign not found.")})
	}

	user := models.CurrentUser(r)
	pledge := models.Pledge{
		CampaignID:       campaignID,
		DonorUserID:      user.ID,
		Status:           "active",
		Amount:           models.Money{Amount: form.Amount.Amount, Currency: currencyOrDefault(form.Amount.Currency)},
		Fulfilled:        models.Money{Amount: numeric.Decimal{}, Currency: currencyOrDefault(form.Amount.Currency)},
		Schedule:         form.Schedule,
		Anonymous:        form.Anonymous,
		RemindersEnabled: true,
		Note:             form.Note,
		PledgorName:      pledgorName(user, form.Anonymous),
	}
	if form.DueOn != "" {
		due, err := date.Parse(form.DueOn)
		if err != nil {
			return web.Fail(err)
		}
		pledge.DueOn = &due
	}
	if err := model.Create(r, &pledge); err != nil {
		return web.Fail(err)
	}

	return web.Created(pledge)
}

func PledgeShow(r *web.Request) *web.Response {
	pledge, err := ownPledge(r)
	if err != nil {
		return web.Fail(err)
	}
	for id, name := range pledgorNames(r, []models.Pledge{pledge}) {
		if id == pledge.DonorUserID {
			pledge.PledgorName = name
		}
	}

	return web.JSON(pledge)
}

func PledgeUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("pledge.update")); err != nil {
		return web.Fail(err)
	}

	pledge, err := model.FromRoute[models.Pledge](r, "pledge")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[pledgeRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Amount.Amount.Sign() <= 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("amount must be greater than zero.")})
	}
	if form.Amount.Amount.Cmp(pledge.Fulfilled.Amount) < 0 {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("A pledge cannot be reduced below the amount already fulfilled.")})
	}

	campaignID, err := uuid.Parse(form.CampaignID)
	if err != nil {
		return web.Fail(err)
	}
	pledge.CampaignID = campaignID
	pledge.Amount = models.Money{Amount: form.Amount.Amount, Currency: currencyOrDefault(form.Amount.Currency)}
	pledge.Schedule = form.Schedule
	pledge.Anonymous = form.Anonymous
	pledge.Note = form.Note
	if form.DueOn != "" {
		due, err := date.Parse(form.DueOn)
		if err != nil {
			return web.Fail(err)
		}
		pledge.DueOn = &due
	}
	pledge.PledgorName = pledgorName(models.CurrentUser(r), pledge.Anonymous)
	if err := model.Save(r, &pledge); err != nil {
		return web.Fail(err)
	}

	return web.JSON(pledge)
}

type pledgeFulfilmentRequest struct {
	Amount    amountRequest `json:"amount"`
	PaidAt    time.Time     `json:"paid_at"`
	Method    string        `json:"method"`
	Reference *string       `json:"reference"`
}

func (f *pledgeFulfilmentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount.Amount, rule.Required, rule.Decimal(2), rule.Min(0)),
		rule.Field(&f.Amount.Currency, rule.Max(3)),
		rule.Field(&f.PaidAt, rule.Required, rule.DateTime),
		rule.Field(&f.Method, rule.Required, rule.In("bank_transfer", "cash", "cheque", "card", "mobile_wallet")),
		rule.Field(&f.Reference, rule.Max(120)),
	)
}

func PledgeFulfil(r *web.Request) *web.Response {
	return support.Idempotent(r, func() *web.Response {
		if err := auth.Authorize(r, policies.RequirePermission("pledge.fulfil")); err != nil {
			return web.Fail(err)
		}

		pledge, err := model.FromRoute[models.Pledge](r, "pledge")
		if err != nil {
			return web.Fail(err)
		}
		if pledge.Status == "fulfilled" || pledge.Status == "cancelled" {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This pledge is already closed.")})
		}
		form, err := r.Validate[pledgeFulfilmentRequest]()
		if err != nil {
			return web.Fail(err)
		}
		if form.Amount.Amount.Sign() <= 0 {
			return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("amount must be greater than zero.")})
		}

		currency := currencyOrDefault(form.Amount.Currency)
		pledge.Fulfilled.Amount = pledge.Fulfilled.Amount.Add(form.Amount.Amount)
		pledge.Fulfilled.Currency = currency
		pledge.Status = "partially_fulfilled"
		if pledge.Fulfilled.Amount.Cmp(pledge.Amount.Amount) >= 0 {
			pledge.Status = "fulfilled"
		}
		paidAt := form.PaidAt.UTC()
		pledge.PaidAt = &paidAt
		pledge.Method = &form.Method
		pledge.PaymentReference = form.Reference
		if err := model.Save(r, &pledge); err != nil {
			return web.Fail(err)
		}

		return web.JSON(pledge)
	})
}

type awardFilters struct {
	Status    string `json:"status"`
	Programme string `json:"programme"`
}

func ScholarshipAwardIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("scholarship.award.view")); err != nil {
		return web.Fail(err)
	}

	var filters awardFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.ScholarshipAward]()
	if filters.Status != "" {
		query = query.WhereIn("status", strings.Split(filters.Status, ","))
	}
	if filters.Programme != "" {
		query = query.Where("programme_id", "=", filters.Programme)
	}
	awards, err := query.OrderByDesc("awarded_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(awards)
}

type disbursementRequest struct {
	Amount    amountRequest `json:"amount"`
	PaidAt    time.Time     `json:"paid_at"`
	Method    string        `json:"method"`
	Reference *string       `json:"reference"`
}

func (f *disbursementRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount.Amount, rule.Required, rule.Decimal(2), rule.Min(0)),
		rule.Field(&f.Amount.Currency, rule.Max(3)),
		rule.Field(&f.PaidAt, rule.Required, rule.DateTime),
		rule.Field(&f.Method, rule.Required, rule.In("bank_transfer", "cheque", "mobile_wallet")),
		rule.Field(&f.Reference, rule.Max(120)),
	)
}

func ScholarshipAwardDisburse(r *web.Request) *web.Response {
	return support.Idempotent(r, func() *web.Response {
		if err := auth.Authorize(r, policies.RequirePermission("scholarship.disburse")); err != nil {
			return web.Fail(err)
		}

		award, err := model.FromRoute[models.ScholarshipAward](r, "award")
		if err != nil {
			return web.Fail(err)
		}
		if award.Status == "disbursed" || award.Status == "cancelled" {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This award is already closed.")})
		}
		form, err := r.Validate[disbursementRequest]()
		if err != nil {
			return web.Fail(err)
		}
		if form.Amount.Amount.Sign() <= 0 {
			return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("amount must be greater than zero.")})
		}
		if form.Amount.Amount.Cmp(award.Amount.Amount.Sub(award.Disbursed.Amount)) > 0 {
			return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Disbursement exceeds the award balance.")})
		}

		paidAt := form.PaidAt.UTC()
		award.Disbursed.Amount = award.Disbursed.Amount.Add(form.Amount.Amount)
		award.Disbursed.Currency = currencyOrDefault(form.Amount.Currency)
		award.Status = "disbursement_pending"
		if award.Disbursed.Amount.Cmp(award.Amount.Amount) >= 0 {
			award.Status = "disbursed"
			award.DisbursedAt = &paidAt
		}
		if err := model.Save(r, &award); err != nil {
			return web.Fail(err)
		}

		return web.JSON(award)
	})
}

type globalApplicationRequest struct {
	ProgrammeID string   `json:"programme_id"`
	Statement   string   `json:"statement"`
	CGPA        *float64 `json:"cgpa"`
	DocumentIDs []string `json:"document_ids"`
	Declaration *struct {
		Truthful bool `json:"truthful"`
	} `json:"declaration"`
}

func (f *globalApplicationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProgrammeID, rule.Required, rule.UUID),
		rule.Field(&f.Statement, rule.Required, rule.Min(100), rule.Max(5000)),
		rule.Field(&f.CGPA, rule.Required, rule.Min(0), rule.Max(4)),
		rule.Field(&f.DocumentIDs, rule.Max(10), rule.Each(rule.UUID)),
	)
}

func ScholarshipApplicationIndex(r *web.Request) *web.Response {
	var filters awardFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.ScholarshipApplication]().With("applicant")
	if !hasPermission(r, "scholarship.application.view") {
		query = query.Where("applicant_id", "=", models.CurrentUser(r).ID)
	}
	if filters.Status != "" {
		query = query.WhereIn("status", strings.Split(filters.Status, ","))
	}
	if filters.Programme != "" {
		query = query.Where("scholarship_id", "=", filters.Programme)
	}
	applications, err := query.OrderByDesc("created_at").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(applications.Map(applicationPayload))
}

func ScholarshipApplicationStore(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("scholarship.apply")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[globalApplicationRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Declaration == nil || !form.Declaration.Truthful {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("The declaration must be accepted.")})
	}

	programmeID, err := uuid.Parse(form.ProgrammeID)
	if err != nil {
		return web.Fail(err)
	}
	programme, err := model.Query[models.Scholarship]().Where("id", "=", programmeID).First(r)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Scholarship programme not found.")})
	}
	if programme.Status != "open" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This scholarship is not open.")})
	}

	user := models.CurrentUser(r)
	application := models.ScholarshipApplication{
		ScholarshipID: programmeID,
		ApplicantID:   user.ID,
		Statement:     form.Statement,
		Status:        "submitted",
		Applicant:     user,
	}
	if err := model.Create(r, &application); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You have already applied for this programme.")})
		}
		return web.Fail(err)
	}

	return web.Created(applicationPayload(application))
}

func ScholarshipApplicationShow(r *web.Request) *web.Response {
	application, err := model.FromRoute[models.ScholarshipApplication](r, "application")
	if err != nil {
		return web.Fail(err)
	}
	if !hasPermission(r, "scholarship.application.view") && application.ApplicantID != models.CurrentUser(r).ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Application not found.")})
	}

	return web.JSON(applicationPayload(application))
}

func UpdateCampaign(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("fundraising.manage")); err != nil {
		return web.Fail(err)
	}

	campaign, err := model.FromRoute[models.DonationCampaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CampaignRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.GoalAmount.Sign() <= 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("goal_amount must be greater than zero.")})
	}

	campaign.Title = form.Title
	campaign.Description = form.Description
	campaign.GoalAmount = form.GoalAmount
	campaign.Currency = currencyOrDefault(form.Currency)
	if err := model.Save(r, &campaign); err != nil {
		return web.Fail(err)
	}

	return web.JSON(campaign)
}

func UpdateScholarship(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.RequirePermission("scholarship.manage")); err != nil {
		return web.Fail(err)
	}

	programme, err := model.FromRoute[models.Scholarship](r, "programme")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ScholarshipRequest]()
	if err != nil {
		return web.Fail(err)
	}

	programme.Title = form.Title
	programme.Description = form.Description
	programme.Amount = form.Amount
	if parsed, err := date.Parse(form.Deadline); err == nil {
		programme.Deadline = &parsed
	}
	if err := model.Save(r, &programme); err != nil {
		return web.Fail(err)
	}

	return web.JSON(programme)
}

var errDuplicateWebhook = errors.New("duplicate payment webhook")

func WebhookDonation(r *web.Request) *web.Response {
	provider := r.PathValue("provider")
	if provider == "" {
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		provider = parts[len(parts)-1]
	}
	secret := webhookSecret(r, provider)
	if !validProvider(provider) || secret == "" {
		return web.Fail(&support.APIError{Status: http.StatusUnauthorized, Code: "WEBHOOK_SIGNATURE_INVALID", Message: "Webhook cannot be verified."})
	}

	body, err := r.PeekBody(10 << 20)
	if err != nil {
		return web.Fail(err)
	}
	if !validWebhookSignature(secret, body, r.Header.Get("X-Signature")) {
		return web.Fail(&support.APIError{Status: http.StatusUnauthorized, Code: "WEBHOOK_SIGNATURE_INVALID", Message: "Webhook signature is invalid."})
	}

	payload, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	eventID := payloadString(payload, "provider_event_id", "event_id", "id")
	if eventID == "" {
		return web.Fail(&support.APIError{Status: http.StatusUnprocessableEntity, Code: "VALIDATION_FAILED", Message: "Webhook event id is required."})
	}

	var duplicate bool
	err = db.Transaction(r, func(ctx context.Context) error {
		event := models.PaymentWebhookEvent{
			Provider:        provider,
			ProviderEventID: eventID,
			Status:          "processed",
			Payload:         string(body),
			ReceivedAt:      date.Now(ctx),
		}
		if err := model.Create(ctx, &event); err != nil {
			if db.IsUniqueViolation(err) {
				return errDuplicateWebhook
			}
			return err
		}

		return recordWebhookDonation(ctx, provider, eventID, payload)
	})
	if errors.Is(err, errDuplicateWebhook) {
		duplicate = true
	} else if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"data":    map[string]any{"event_id": eventID, "received": true, "duplicate": duplicate},
		"message": "Webhook accepted.",
	})
}

func recordWebhookDonation(ctx context.Context, provider, eventID string, payload map[string]any) error {
	var event struct {
		CampaignID string          `json:"campaign_id"`
		Amount     numeric.Decimal `json:"amount"`
		Currency   string          `json:"currency"`
		DonorID    *int64          `json:"donor_id"`
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &event); err != nil || event.CampaignID == "" || event.Amount.Sign() <= 0 {
		return nil
	}

	campaignID, err := uuid.Parse(event.CampaignID)
	if err != nil {
		return nil
	}
	campaign, err := model.Query[models.DonationCampaign]().Where("id", "=", campaignID).First(ctx)
	if err != nil {
		return nil
	}

	now := date.Now(ctx)
	currency := currencyOrDefault(event.Currency)
	reference := eventID
	donation := models.Donation{
		CampaignID:        &campaignID,
		DonorID:           event.DonorID,
		Amount:            event.Amount,
		Currency:          currency,
		Status:            "succeeded",
		Provider:          &provider,
		ProviderReference: &reference,
		DonatedAt:         &now,
	}
	if err := model.Create(ctx, &donation); err != nil {
		return err
	}

	campaign.RaisedAmount = campaign.RaisedAmount.Add(event.Amount)
	return model.Save(ctx, &campaign)
}

func validProvider(provider string) bool {
	return provider == "stripe" || provider == "sslcommerz" || provider == "bkash"
}

func webhookSecret(r *web.Request, provider string) string {
	if secret := os.Getenv("PAAN_WEBHOOK_SECRET_" + strings.ToUpper(provider)); secret != "" {
		return secret
	}
	if secret := os.Getenv("PAAN_WEBHOOK_SECRET"); secret != "" {
		return secret
	}

	return config.From(r).App.Key
}

func validWebhookSignature(secret string, body []byte, header string) bool {
	if header == "" {
		return false
	}
	_, encoded, _ := strings.Cut(header, "=")
	signature, err := hex.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)

	return hmac.Equal(mac.Sum(nil), signature)
}

func payloadString(payload map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := payload[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}

func ownPledge(r *web.Request) (models.Pledge, error) {
	pledge, err := model.FromRoute[models.Pledge](r, "pledge")
	if err != nil {
		return pledge, err
	}
	if !hasPermission(r, "pledge.view") && pledge.DonorUserID != models.CurrentUser(r).ID {
		return pledge, &web.Error{Status: http.StatusNotFound, Err: errors.New("Pledge not found.")}
	}

	return pledge, nil
}

func hasPermission(r *web.Request, name string) bool {
	return auth.Authorize(r, policies.RequirePermission(name)) == nil
}

func currencyOrDefault(currency string) string {
	if strings.TrimSpace(currency) == "" {
		return "BDT"
	}

	return strings.ToUpper(currency)
}

func pledgorName(user *models.User, anonymous bool) string {
	if anonymous || user == nil {
		return "Anonymous"
	}

	return user.Name
}

func pledgorNames(r *web.Request, pledges []models.Pledge) map[int64]string {
	names := map[int64]string{}
	var ids []int64
	for _, pledge := range pledges {
		if !pledge.Anonymous {
			ids = append(ids, pledge.DonorUserID)
		}
	}
	if len(ids) == 0 {
		return names
	}

	users, err := model.Query[models.User]().WhereIn("id", ids).Get(r)
	if err != nil {
		return names
	}
	for _, user := range users {
		names[user.ID] = user.Name
	}

	return names
}

func applicationPayload(application models.ScholarshipApplication) map[string]any {
	return map[string]any{
		"id":           application.ID,
		"programme_id": application.ScholarshipID,
		"applicant_id": application.ApplicantID,
		"status":       application.Status,
		"statement":    application.Statement,
		"submitted_at": application.CreatedAt,
		"created_at":   application.CreatedAt,
		"reviewed_by":  application.ReviewedBy,
		"applicant":    application.Applicant,
	}
}
