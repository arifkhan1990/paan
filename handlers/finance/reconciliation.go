package finance

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ReconciliationRequest struct {
	BankAccountID    string `json:"bank_account_id"`
	PeriodStart      string `json:"period_start"`
	PeriodEnd        string `json:"period_end"`
	StatementBalance string `json:"statement_balance"`
}

func (f *ReconciliationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.BankAccountID, rule.Required, rule.UUID),
		rule.Field(&f.PeriodStart, rule.Required),
		rule.Field(&f.PeriodEnd, rule.Required),
		rule.Field(&f.StatementBalance, rule.Required),
	)
}

type ReconciliationMatchRequest struct {
	StatementLineReference string  `json:"statement_line_reference"`
	LedgerEntryID          string  `json:"ledger_entry_id"`
	Note                   *string `json:"note"`
}

func (f *ReconciliationMatchRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StatementLineReference, rule.Required, rule.Max(120)),
		rule.Field(&f.LedgerEntryID, rule.Required, rule.UUID),
	)
}

func ReconciliationIndex(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	recs, err := model.Query[models.FinanceReconciliation]().OrderByDesc("created_at").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(recs)
}

func ReconciliationStore(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReconciliationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	ps, err := time.Parse("2006-01-02", form.PeriodStart)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("period_start must be YYYY-MM-DD")})
	}
	pe, err := time.Parse("2006-01-02", form.PeriodEnd)
	if err != nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("period_end must be YYYY-MM-DD")})
	}

	rec := models.FinanceReconciliation{
		BankAccountID:    uuid.MustParse(form.BankAccountID),
		PeriodStart:      ps,
		PeriodEnd:        pe,
		Status:           "open",
		StatementBalance: form.StatementBalance,
		LedgerBalance:    "0.00",
		UnmatchedCount:   0,
	}
	if err := model.Create(r, &rec); err != nil {
		return web.Fail(err)
	}

	return web.Created(rec)
}

func ReconciliationMatch(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	reconID := r.PathValue("reconciliation")
	recs, err := model.Query[models.FinanceReconciliation]().Where("id", "=", reconID).Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(recs) == 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Reconciliation not found.")})
	}
	rec := recs[0]
	if rec.Status == "closed" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Cannot match on a closed reconciliation.")})
	}

	form, err := r.Validate[ReconciliationMatchRequest]()
	if err != nil {
		return web.Fail(err)
	}

	match := models.FinanceReconciliationMatch{
		ReconciliationID:       rec.ID,
		StatementLineReference: form.StatementLineReference,
		LedgerEntryID:          uuid.MustParse(form.LedgerEntryID),
		Note:                   form.Note,
		MatchedBy:              models.CurrentUser(r.Context()).ID,
	}
	if err := model.Create(r, &match); err != nil {
		return web.Fail(err)
	}

	rec.Status = "matched"
	if rec.UnmatchedCount > 0 {
		rec.UnmatchedCount = rec.UnmatchedCount - 1
	}
	if err := model.Save(r, &rec); err != nil {
		return web.Fail(err)
	}

	return web.JSON(rec)
}

func ReconciliationClose(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	reconID := r.PathValue("reconciliation")
	recs, err := model.Query[models.FinanceReconciliation]().Where("id", "=", reconID).Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(recs) == 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Reconciliation not found.")})
	}
	rec := recs[0]
	if rec.Status == "closed" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Reconciliation already closed.")})
	}

	now := date.Now(r)
	user := models.CurrentUser(r.Context())
	rec.Status = "closed"
	rec.ClosedBy = &user.ID
	rec.ClosedAt = &now
	if err := model.Save(r, &rec); err != nil {
		return web.Fail(err)
	}

	return web.JSON(rec)
}
