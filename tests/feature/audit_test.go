package feature_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// A successful privileged mutation leaves the state change and its audit row
// committed together (PA-24-001, G-11).
func TestPrivilegedMutationWritesAnAuditRow(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	admin := client.Create(factories.User)
	role := systemRole(t, client.Context(), "super_administrator")
	client.Create(factories.RoleAssignment.For("user", admin).For("role", role))
	target := client.Create(factories.User)

	client.ActingAs(&admin).
		PostJSON("/api/v1/admin/users/"+strconv.FormatInt(target.ID, 10)+"/suspend", map[string]any{}).
		AssertOK()

	rows, err := model.Query[models.AuditLog]().
		Where("action", "=", "admin.users.suspend").
		Get(client.Context())
	if err != nil {
		t.Fatalf("read audit rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("audit rows = %d, want one privileged mutation row", len(rows))
	}
	if rows[0].ActorID == nil || *rows[0].ActorID != admin.ID {
		t.Errorf("audit actor = %v, want admin %d", rows[0].ActorID, admin.ID)
	}
	if rows[0].EntityType != "user" || rows[0].EntityID == nil || *rows[0].EntityID != strconv.FormatInt(target.ID, 10) {
		t.Errorf("audit target = %q/%v, want user/%d", rows[0].EntityType, rows[0].EntityID, target.ID)
	}
}

// A denied privileged action changes nothing and records a refusal
// (PA-24-006).
func TestDeniedPrivilegedActionIsAudited(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	actor := client.Create(factories.User)
	target := client.Create(factories.User)

	client.ActingAs(&actor).
		PostJSON("/api/v1/admin/users/"+strconv.FormatInt(target.ID, 10)+"/suspend", map[string]any{}).
		AssertForbidden()

	rows, err := model.Query[models.AuditLog]().
		Where("action", "=", "admin.users.suspend.refused").
		Get(client.Context())
	if err != nil {
		t.Fatalf("read refusal audit rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("refusal rows = %d, want one", len(rows))
	}
}

// Audit history can be narrowed to one actor and a date range.
func TestAuditLogsFilterByActorAndDate(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	admin := client.Create(factories.User)
	role := systemRole(t, client.Context(), "super_administrator")
	client.Create(factories.RoleAssignment.For("user", admin).For("role", role))
	target := client.Create(factories.User)

	client.ActingAs(&admin).
		PostJSON("/api/v1/admin/users/"+strconv.FormatInt(target.ID, 10)+"/suspend", map[string]any{}).
		AssertOK()

	client.ActingAs(&admin).
		GetJSON("/api/v1/admin/audit-logs?actor=" + strconv.FormatInt(admin.ID, 10) + "&from=2020-01-01&to=2030-12-31").
		AssertOK()

	path := "/api/v1/admin/audit-logs?actor=" + strconv.FormatInt(admin.ID, 10) + "&from=2031-01-01"
	response := client.ActingAs(&admin).GetJSON(path).AssertOK()
	payload := response.JSON[map[string]any]()
	rows, _ := payload["data"].([]any)
	if len(rows) != 0 {
		t.Errorf("future audit range returned %d rows, want none", len(rows))
	}

	client.ActingAs(&admin).Get("/admin/audit-logs").AssertOK().AssertInertia("Admin/AuditLogs")

	export := client.ActingAs(&admin).
		Get("/api/v1/admin/audit-logs/export?actor="+strconv.FormatInt(admin.ID, 10)+"&from=2020-01-01&to=2030-12-31").
		AssertOK().
		AssertHeader("Content-Type", "text/csv; charset=utf-8").
		AssertHeaderContains("Content-Disposition", "attachment; filename=\"audit-log-")
	if !strings.Contains(export.Body, "user.suspended") || !strings.Contains(export.Body, admin.Email) {
		t.Errorf("CSV export missing the filtered audit row: %q", export.Body)
	}
}

// Ledger data is not member-readable; finance officers and auditors keep
// their scoped access.
func TestFinanceReadsRequireAFinanceRole(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	member := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))
	client.ActingAs(&member).GetJSON("/api/v1/finance/expenses").AssertForbidden()

	treasurer := client.Create(factories.User)
	client.Create(factories.Membership.For("user", treasurer))
	role := systemRole(t, client.Context(), "treasurer")
	client.Create(factories.RoleAssignment.For("user", treasurer).For("role", role))
	client.ActingAs(&treasurer).GetJSON("/api/v1/finance/expenses").AssertOK()
}
