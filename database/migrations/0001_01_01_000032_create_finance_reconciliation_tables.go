package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanceReconciliationTables(ctx context.Context) error {
	err := schema.Create(ctx, "finance_reconciliations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.UUID("bank_account_id")
		table.Date("period_start")
		table.Date("period_end")
		table.Enum("status", "open", "matched", "closed", "reopened").Default("open")
		table.Decimal("statement_balance", 14, 2).Default(0)
		table.Decimal("ledger_balance", 14, 2).Default(0)
		table.Integer("unmatched_count").Default(0)
		table.ForeignID("closed_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_reconciliation_matches", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("reconciliation_id").References("finance_reconciliations").CascadeOnDelete()
		table.String("statement_line_reference").Length(120)
		table.UUID("ledger_entry_id")
		table.Text("note").Nullable()
		table.ForeignID("matched_by").References("users").RestrictOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Index("reconciliation_id")
	})
	if err != nil {
		return err
	}

	return nil
}
