package routes

import (
	"go.laravel.com/routing"

	"app/handlers/finance"
	"app/handlers/fundraising"
)

func registerFinance(route *routing.Router) {
	route.Get("/finance/accounts", finance.Accounts)
	route.Post("/finance/accounts", finance.StoreAccount)
	route.Get("/finance/accounts/{account}", finance.ShowAccount)
	route.Patch("/finance/accounts/{account}", finance.UpdateAccount)

	route.Get("/finance/funds", finance.Funds)
	route.Post("/finance/funds", finance.StoreFund)
	route.Get("/finance/funds/{fund}", finance.ShowFund)
	route.Patch("/finance/funds/{fund}", finance.UpdateFund)

	route.Get("/finance/journals", finance.Journals)
	route.Post("/finance/journals", finance.StoreJournal)
	route.Get("/finance/journals/{journal}", finance.ShowJournal)
	route.Post("/finance/journals/{journal}/submit", finance.SubmitJournal)
	route.Post("/finance/journals/{journal}/approve", finance.ApproveJournal)
	route.Post("/finance/journals/{journal}/reject", finance.RejectJournal)
	route.Post("/finance/journals/{journal}/reverse", finance.ReverseJournal)

	route.Get("/finance/budgets", finance.Budgets)
	route.Post("/finance/budgets", finance.StoreBudget)
	route.Post("/finance/budgets/{budget}/approve", finance.ApproveBudget)

	route.Get("/finance/expenses", finance.Expenses)
	route.Post("/finance/expenses", finance.StoreExpense)
	route.Get("/finance/expenses/{expense}", finance.ShowExpense)
	route.Post("/finance/expenses/{expense}/approve", finance.ApproveExpense)
	route.Post("/finance/expenses/{expense}/pay", finance.PayExpense)

	route.Get("/finance/reconciliation", finance.ReconciliationIndex)
	route.Post("/finance/reconciliation", finance.ReconciliationStore)
	route.Post("/finance/reconciliation/{reconciliation}/match", finance.ReconciliationMatch)
	route.Post("/finance/reconciliation/{reconciliation}/close", finance.ReconciliationClose)

	route.Get("/finance/reports/trial-balance", finance.TrialBalance)
	route.Get("/finance/reports/income-statement", finance.IncomeStatement)
	route.Get("/finance/reports/balance-sheet", finance.BalanceSheet)

	route.Get("/fundraising/campaigns", fundraising.Campaigns)
	route.Post("/fundraising/campaigns", fundraising.StoreCampaign)
	route.Get("/fundraising/campaigns/{campaign}", fundraising.ShowCampaign)
	route.Post("/fundraising/campaigns/{campaign}/publish", fundraising.PublishCampaign)

	route.Get("/donations", fundraising.Donations)
	route.Post("/donations", fundraising.StoreDonation)
	route.Get("/donations/{donation}/receipt", fundraising.Receipt)
	route.Post("/donations/{donation}/refund", fundraising.Refund)

	route.Get("/scholarships/programmes", fundraising.Scholarships)
	route.Post("/scholarships/programmes", fundraising.StoreScholarship)
	route.Get("/scholarships/programmes/{programme}", fundraising.ShowScholarship)
	route.Get("/scholarships/programmes/{programme}/applications", fundraising.Applications)
	route.Post("/scholarships/programmes/{programme}/applications", fundraising.StoreApplication)
	route.Post("/scholarships/applications/{application}/review", fundraising.ReviewApplication)
	route.Post("/scholarships/applications/{application}/award", fundraising.AwardApplication)
	route.Post("/scholarships/applications/{application}/reject", fundraising.RejectApplication)
}
