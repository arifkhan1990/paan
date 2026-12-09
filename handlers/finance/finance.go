// Package finance implements the association's books: chart of accounts,
// funds, double-entry journals with maker-checker approval, budgets, expenses,
// and financial statements. Posted journals are immutable; corrections are
// reversals (PA-14, finance domain spec).
package finance

import (
	"errors"
	"net/http"
	"strings"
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
)

type AccountRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Currency string `json:"currency" transform:"uppercase"`
}

func (f *AccountRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Type, rule.Required, rule.In("asset", "liability", "equity", "income", "expense")),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func Accounts(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	accounts, err := model.Query[models.FinanceAccount]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(accounts)
}

func StoreAccount(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AccountRequest]()
	if err != nil {
		return web.Fail(err)
	}
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}

	account := models.FinanceAccount{Code: form.Code, Name: form.Name, Type: form.Type, Currency: currency}
	if err := model.Create(r, &account); err != nil {
		return web.Fail(err)
	}

	return web.Created(account)
}

func ShowAccount(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	account, err := model.FromRoute[models.FinanceAccount](r, "account")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(account)
}

func UpdateAccount(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	account, err := model.FromRoute[models.FinanceAccount](r, "account")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AccountRequest]()
	if err != nil {
		return web.Fail(err)
	}
	account.Code = form.Code
	account.Name = form.Name
	account.Type = form.Type
	if form.Currency != "" {
		account.Currency = form.Currency
	}
	if err := model.Save(r, &account); err != nil {
		return web.Fail(err)
	}

	return web.JSON(account)
}

type FundRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Purpose      string `json:"purpose"`
	IsRestricted bool   `json:"is_restricted"`
}

func (f *FundRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(30)),
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Purpose, rule.Max(2000)),
	)
}

func Funds(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	funds, err := model.Query[models.FinanceFund]().OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(funds)
}

func StoreFund(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FundRequest]()
	if err != nil {
		return web.Fail(err)
	}

	fund := models.FinanceFund{
		Code:         form.Code,
		Name:         form.Name,
		Purpose:      optional(form.Purpose),
		IsRestricted: form.IsRestricted,
	}
	if err := model.Create(r, &fund); err != nil {
		return web.Fail(err)
	}

	return web.Created(fund)
}

func ShowFund(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	fund, err := model.FromRoute[models.FinanceFund](r, "fund")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(fund)
}

func UpdateFund(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	fund, err := model.FromRoute[models.FinanceFund](r, "fund")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FundRequest]()
	if err != nil {
		return web.Fail(err)
	}

	fund.Code = form.Code
	fund.Name = form.Name
	fund.Purpose = optional(form.Purpose)
	fund.IsRestricted = form.IsRestricted
	if err := model.Save(r, &fund); err != nil {
		return web.Fail(err)
	}

	return web.JSON(fund)
}

type JournalLineRequest struct {
	AccountID string          `json:"account_id"`
	FundID    string          `json:"fund_id"`
	Debit     numeric.Decimal `json:"debit"`
	Credit    numeric.Decimal `json:"credit"`
	Memo      string          `json:"memo"`
}

type JournalRequest struct {
	Description string               `json:"description"`
	Lines       []JournalLineRequest `json:"lines"`
}

func (f *JournalRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Required, rule.Max(2000)),
		rule.Field(&f.Lines, rule.Required, rule.Min(2)),
	)
}

func Journals(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	journals, err := model.Query[models.FinanceJournal]().
		With("lines").
		OrderByDesc("created_at").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(journals)
}

func ShowJournal(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	journal, err := model.FromRoute[models.FinanceJournal](r, "journal")
	if err != nil {
		return web.Fail(err)
	}
	lines, err := model.Query[models.JournalLine]().Where("journal_id", "=", journal.ID.String()).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	journal.Lines = lines

	return web.JSON(journal)
}

func StoreJournal(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[JournalRequest]()
	if err != nil {
		return web.Fail(err)
	}

	var debit, credit numeric.Decimal
	for _, line := range form.Lines {
		debit = debit.Add(line.Debit)
		credit = credit.Add(line.Credit)
	}
	if !debit.Equal(credit) || debit.IsZero() {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Journal debits and credits must balance.")})
	}

	user := models.CurrentUser(r.Context())
	journal := models.FinanceJournal{
		Reference:   "JV-" + date.Now(r).Format("20060102-150405"),
		Description: form.Description,
		CreatedBy:   user.ID,
	}
	if err := model.Create(r, &journal); err != nil {
		return web.Fail(err)
	}

	for _, line := range form.Lines {
		entry := models.JournalLine{
			JournalID: journal.ID,
			AccountID: uuid.MustParse(line.AccountID),
			Debit:     line.Debit,
			Credit:    line.Credit,
			Memo:      optional(line.Memo),
		}
		if line.FundID != "" {
			fundID := uuid.MustParse(line.FundID)
			entry.FundID = &fundID
		}
		if err := model.Create(r, &entry); err != nil {
			return web.Fail(err)
		}
	}

	journal.Lines = nil
	return web.Created(journal)
}

func SubmitJournal(r *web.Request) *web.Response {
	journal, err := journalForMaker(r)
	if err != nil {
		return web.Fail(err)
	}
	if journal.Status != models.JournalDraft {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a draft journal can be submitted.")})
	}

	user := models.CurrentUser(r.Context())
	journal.Status = models.JournalSubmitted
	journal.SubmittedBy = &user.ID
	if err := model.Save(r, journal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(journal)
}

func ApproveJournal(r *web.Request) *web.Response {
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	journal, err := model.FromRoute[models.FinanceJournal](r, "journal")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if journal.CreatedBy == user.ID {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("You cannot approve your own journal.")})
	}
	if journal.Status != models.JournalSubmitted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a submitted journal can be approved.")})
	}

	now := date.Now(r)
	journal.Status = models.JournalPosted
	journal.ApprovedBy = &user.ID
	journal.PostedAt = &now
	if err := model.Save(r, &journal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(journal)
}

func RejectJournal(r *web.Request) *web.Response {
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	journal, err := model.FromRoute[models.FinanceJournal](r, "journal")
	if err != nil {
		return web.Fail(err)
	}
	if journal.Status != models.JournalSubmitted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a submitted journal can be rejected.")})
	}

	journal.Status = models.JournalRejected
	if err := model.Save(r, &journal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(journal)
}

func ReverseJournal(r *web.Request) *web.Response {
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	journal, err := model.FromRoute[models.FinanceJournal](r, "journal")
	if err != nil {
		return web.Fail(err)
	}
	if journal.Status != models.JournalPosted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a posted journal can be reversed.")})
	}

	lines, err := model.Query[models.JournalLine]().Where("journal_id", "=", journal.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	reversal := models.FinanceJournal{
		Reference:   "REV-" + journal.Reference,
		Description: "Reversal of " + journal.Reference,
		Status:      models.JournalPosted,
		CreatedBy:   user.ID,
		ApprovedBy:  &user.ID,
		PostedAt:    ptr(date.Now(r)),
	}
	if err := model.Create(r, &reversal); err != nil {
		return web.Fail(err)
	}

	for _, line := range lines {
		reversed := models.JournalLine{
			JournalID: reversal.ID,
			AccountID: line.AccountID,
			FundID:    line.FundID,
			Debit:     line.Credit,
			Credit:    line.Debit,
			Memo:      optional("Reversal of " + journal.Reference),
		}
		if err := model.Create(r, &reversed); err != nil {
			return web.Fail(err)
		}
	}

	journal.Status = models.JournalReversed
	if err := model.Save(r, &journal); err != nil {
		return web.Fail(err)
	}

	return web.JSON(reversal)
}

type BudgetRequest struct {
	FundID     string          `json:"fund_id"`
	Name       string          `json:"name"`
	FiscalYear int64           `json:"fiscal_year"`
	Amount     numeric.Decimal `json:"amount"`
}

func (f *BudgetRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FundID, rule.Required, rule.UUID),
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.FiscalYear, rule.Required),
		rule.Field(&f.Amount, rule.Required),
	)
}

func Budgets(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	budgets, err := model.Query[models.FinanceBudget]().OrderByDesc("fiscal_year").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(budgets)
}

func StoreBudget(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[BudgetRequest]()
	if err != nil {
		return web.Fail(err)
	}

	budget := models.FinanceBudget{
		FundID:     uuid.MustParse(form.FundID),
		Name:       form.Name,
		FiscalYear: form.FiscalYear,
		Amount:     form.Amount,
	}
	if err := model.Create(r, &budget); err != nil {
		return web.Fail(err)
	}

	return web.Created(budget)
}

func ApproveBudget(r *web.Request) *web.Response {
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	budget, err := model.FromRoute[models.FinanceBudget](r, "budget")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	budget.Status = "approved"
	budget.ApprovedBy = &user.ID
	if err := model.Save(r, &budget); err != nil {
		return web.Fail(err)
	}

	return web.JSON(budget)
}

type ExpenseRequest struct {
	BudgetID    string          `json:"budget_id"`
	Payee       string          `json:"payee"`
	Amount      numeric.Decimal `json:"amount"`
	Currency    string          `json:"currency" transform:"uppercase"`
	Description string          `json:"description"`
}

func (f *ExpenseRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Payee, rule.Required, rule.Max(200)),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Currency, rule.Max(3)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Expenses(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	expenses, err := model.Query[models.FinanceExpense]().OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(expenses)
}

func ShowExpense(r *web.Request) *web.Response {
	if err := requireFinanceRead(r); err != nil {
		return web.Fail(err)
	}

	expense, err := model.FromRoute[models.FinanceExpense](r, "expense")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(expense)
}

func StoreExpense(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	currency := form.Currency
	if currency == "" {
		currency = "BDT"
	}
	expense := models.FinanceExpense{
		Payee:       form.Payee,
		Amount:      form.Amount,
		Currency:    currency,
		Description: optional(form.Description),
		RequestedBy: user.ID,
	}
	if form.BudgetID != "" {
		budgetID := uuid.MustParse(form.BudgetID)
		expense.BudgetID = &budgetID
	}
	if err := model.Create(r, &expense); err != nil {
		return web.Fail(err)
	}

	return web.Created(expense)
}

func ApproveExpense(r *web.Request) *web.Response {
	if err := requireFinance(r, "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	expense, err := model.FromRoute[models.FinanceExpense](r, "expense")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if expense.RequestedBy == user.ID {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("You cannot approve your own expense.")})
	}
	if expense.Status != "pending" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a pending expense can be approved.")})
	}

	expense.Status = "approved"
	expense.ApprovedBy = &user.ID
	if err := model.Save(r, &expense); err != nil {
		return web.Fail(err)
	}

	return web.JSON(expense)
}

func PayExpense(r *web.Request) *web.Response {
	if err := requireFinance(r, "treasurer", "finance_approver", "super_administrator"); err != nil {
		return web.Fail(err)
	}

	expense, err := model.FromRoute[models.FinanceExpense](r, "expense")
	if err != nil {
		return web.Fail(err)
	}
	if expense.Status != "approved" {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only an approved expense can be paid.")})
	}

	now := date.Now(r)
	expense.Status = "paid"
	expense.PaidAt = &now
	if err := model.Save(r, &expense); err != nil {
		return web.Fail(err)
	}

	return web.JSON(expense)
}

func requireFinance(r *web.Request, roles ...string) error {
	return auth.Authorize(r, policies.RequireAnyRole(roles...))
}

// Financial records are restricted to finance officers and auditors; ordinary
// members only see their own donations and scholarship applications.
func requireFinanceRead(r *web.Request) error {
	return requireFinance(r, "treasurer", "finance_approver", "auditor", "super_administrator", "association_president")
}

func journalForMaker(r *web.Request) (*models.FinanceJournal, error) {
	journal, err := model.FromRoute[models.FinanceJournal](r, "journal")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if journal.CreatedBy != user.ID && !hasRole(r, "treasurer", "super_administrator") {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Journal not found.")}
	}

	return &journal, nil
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

func ptr[T any](value T) *T {
	return &value
}
