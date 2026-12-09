package feature_test

import (
	"context"
	"encoding/json"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func seedFinanceRoles(t *testing.T, ctx context.Context) {
	t.Helper()
	tests.New(t).Seed("roles")
	// roles already seeded in client context by tests.New? better seed once per test via client.Seed in the test
}

func giveRoleFinance(t *testing.T, ctx context.Context, user *models.User, name string) {
	t.Helper()
	role, err := model.Query[models.Role]().Where("name", "=", name).Sole(ctx)
	if err != nil {
		t.Fatalf("seed the %s role: %v", name, err)
	}
	assignment := models.RoleAssignment{UserID: user.ID, RoleID: role.ID, ScopeType: models.ScopeGlobal}
	if err := model.Create(ctx, &assignment); err != nil {
		t.Fatalf("assign the %s role: %v", name, err)
	}
}

func TestFinanceAccountsPatchAndNewEndpoints(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	u := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &u, "treasurer")

	// create account
	accResp := client.ActingAs(&u).PostJSON("/api/v1/finance/accounts", map[string]any{
		"code":     "1001",
		"name":     "Cash",
		"type":     "asset",
		"currency": "BDT",
	}).AssertCreated()
	acc := accResp.JSON[map[string]any]()
	accID, _ := acc["id"].(string)
	if accID == "" {
		t.Fatalf("no account id: %v", acc)
	}

	// PATCH update (contract: PATCH /finance/accounts/{account})
	upd := client.ActingAs(&u).PatchJSON("/api/v1/finance/accounts/"+accID, map[string]any{
		"code":     "1001",
		"name":     "Cash Box",
		"type":     "asset",
		"currency": "BDT",
	}).AssertOK()
	if upd.JSON[map[string]any]()["name"] != "Cash Box" {
		t.Fatalf("expected updated name, got %v", upd.Body)
	}

	// PUT should not exist? try PUT -> may be 405 or 404 depending; but we changed route to Patch; so PUT may fail
	client.ActingAs(&u).PutJSON("/api/v1/finance/accounts/"+accID, map[string]any{
		"code": "1001", "name": "X", "type": "asset", "currency": "BDT",
	}).AssertStatus(405)
}

func TestFinanceFundShowUpdate(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	u := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &u, "treasurer")

	fundResp := client.ActingAs(&u).PostJSON("/api/v1/finance/funds", map[string]any{
		"code":          "GEN",
		"name":          "General",
		"purpose":       "General fund",
		"is_restricted": false,
	}).AssertCreated()
	fundID, _ := fundResp.JSON[map[string]any]()["id"].(string)
	if fundID == "" {
		t.Fatalf("no fund id")
	}

	show := client.ActingAs(&u).Get("/api/v1/finance/funds/" + fundID).AssertOK()
	if show.JSON[map[string]any]()["code"] != "GEN" {
		t.Fatalf("bad show: %s", show.Body)
	}

	upd := client.ActingAs(&u).PatchJSON("/api/v1/finance/funds/"+fundID, map[string]any{
		"code":          "GEN",
		"name":          "General Fund Updated",
		"purpose":       "Updated",
		"is_restricted": false,
	}).AssertOK()
	if upd.JSON[map[string]any]()["name"] != "General Fund Updated" {
		t.Fatalf("bad update: %s", upd.Body)
	}

	// unauthorized
	u2 := client.Create(factories.User)
	client.ActingAs(&u2).Get("/api/v1/finance/funds/" + fundID).AssertStatus(403)
}

func TestFinanceJournalShow(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	u := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &u, "treasurer")

	// create accounts
	acc1 := client.ActingAs(&u).PostJSON("/api/v1/finance/accounts", map[string]any{"code": "A1", "name": "Cash", "type": "asset", "currency": "BDT"}).AssertCreated().JSON[map[string]any]()
	acc2 := client.ActingAs(&u).PostJSON("/api/v1/finance/accounts", map[string]any{"code": "A2", "name": "Income", "type": "income", "currency": "BDT"}).AssertCreated().JSON[map[string]any]()
	id1, _ := acc1["id"].(string)
	id2, _ := acc2["id"].(string)

	jResp := client.ActingAs(&u).PostJSON("/api/v1/finance/journals", map[string]any{
		"description": "Test journal",
		"lines": []map[string]any{
			{"account_id": id1, "debit": "10.00", "credit": "0.00", "memo": ""},
			{"account_id": id2, "debit": "0.00", "credit": "10.00", "memo": ""},
		},
	}).AssertCreated()
	jID, _ := jResp.JSON[map[string]any]()["id"].(string)
	if jID == "" {
		t.Fatalf("no journal id")
	}
	show := client.ActingAs(&u).Get("/api/v1/finance/journals/" + jID).AssertOK()
	if show.JSON[map[string]any]()["id"] != jID {
		t.Fatalf("bad show journal")
	}
}

func TestFinanceExpenseShow(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	u := client.Create(factories.User)
	expResp := client.ActingAs(&u).PostJSON("/api/v1/finance/expenses", map[string]any{
		"payee":       "Vendor A",
		"amount":      "100.00",
		"currency":    "BDT",
		"description": "Office supplies",
	}).AssertCreated()
	expID, _ := expResp.JSON[map[string]any]()["id"].(string)

	viewer := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &viewer, "treasurer")
	show := client.ActingAs(&viewer).Get("/api/v1/finance/expenses/" + expID).AssertOK()
	if show.JSON[map[string]any]()["payee"] != "Vendor A" {
		t.Fatalf("bad expense show: %s", show.Body)
	}

	// 403 for role without permission
	none := client.Create(factories.User)
	client.ActingAs(&none).Get("/api/v1/finance/expenses/" + expID).AssertStatus(403)
}

func TestFinanceReportsAndReconciliation(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	u := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &u, "treasurer")

	// reports require finance read permission; treasurer has it
	tr := client.ActingAs(&u).Get("/api/v1/finance/reports/trial-balance").AssertOK()
	var trObj map[string]any
	_ = json.Unmarshal([]byte(tr.Body), &trObj)
	if _, ok := trObj["total_debit"]; !ok {
		t.Fatalf("trial balance missing total_debit: %s", tr.Body)
	}

	is := client.ActingAs(&u).Get("/api/v1/finance/reports/income-statement").AssertOK()
	if len(is.Body) == 0 {
		t.Fatalf("empty income statement")
	}
	bs := client.ActingAs(&u).Get("/api/v1/finance/reports/balance-sheet?to=2026-12-31").AssertOK()
	if len(bs.Body) == 0 {
		t.Fatalf("empty balance sheet")
	}

	// reconciliation lifecycle
	recResp := client.ActingAs(&u).PostJSON("/api/v1/finance/reconciliation", map[string]any{
		"bank_account_id":   "00000000-0000-0000-0000-000000000001",
		"period_start":      "2026-01-01",
		"period_end":        "2026-01-31",
		"statement_balance": "100.00",
	}).AssertCreated()
	recID, _ := recResp.JSON[map[string]any]()["id"].(string)
	if recID == "" {
		t.Fatalf("no rec id")
	}
	// match
	_ = client.ActingAs(&u).PostJSON("/api/v1/finance/reconciliation/"+recID+"/match", map[string]any{
		"statement_line_reference": "REF-1",
		"ledger_entry_id":          "00000000-0000-0000-0000-000000000002",
	}).AssertOK()
	// close requires finance_approver or super_administrator
	approver := client.Create(factories.User)
	giveRoleFinance(t, client.Context(), &approver, "finance_approver")
	client.ActingAs(&approver).PostJSON("/api/v1/finance/reconciliation/"+recID+"/close", map[string]any{}).AssertOK()
	// double close -> conflict
	client.ActingAs(&approver).PostJSON("/api/v1/finance/reconciliation/"+recID+"/close", map[string]any{}).AssertStatus(409)
}

func TestFinanceReconciliationForbiddenForNonPrivileged(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	u := client.Create(factories.User) // no finance roles
	client.ActingAs(&u).Get("/api/v1/finance/reports/trial-balance").AssertStatus(403)
}
