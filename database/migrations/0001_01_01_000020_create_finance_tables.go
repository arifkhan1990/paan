package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanceTables(ctx context.Context) error {
	err := schema.Create(ctx, "finance_accounts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("code").Unique()
		table.String("name")
		table.Enum("type", "asset", "liability", "equity", "income", "expense")
		table.Char("currency").Length(3).Default("BDT")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_funds", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("code").Unique()
		table.String("name")
		table.Text("purpose").Nullable()
		table.Boolean("is_restricted").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_journals", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("reference").Unique()
		table.Text("description")
		table.Enum("status", "draft", "submitted", "approved", "rejected", "posted", "reversed").Default("draft")
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.ForeignID("submitted_by").Nullable().References("users").NullOnDelete()
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("posted_at").Nullable()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_journal_lines", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("journal_id").References("finance_journals").CascadeOnDelete()
		table.ForeignUUID("account_id").References("finance_accounts").RestrictOnDelete()
		table.ForeignUUID("fund_id").Nullable().References("finance_funds").NullOnDelete()
		table.Decimal("debit", 14, 2).Default(0)
		table.Decimal("credit", 14, 2).Default(0)
		table.Text("memo").Nullable()
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_budgets", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("fund_id").References("finance_funds").RestrictOnDelete()
		table.String("name")
		table.Integer("fiscal_year")
		table.Decimal("amount", 14, 2)
		table.Enum("status", "draft", "approved", "rejected").Default("draft")
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamps()
		table.Unique("fund_id", "fiscal_year")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "finance_expenses", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("budget_id").Nullable().References("finance_budgets").NullOnDelete()
		table.String("payee")
		table.Decimal("amount", 14, 2)
		table.Char("currency").Length(3).Default("BDT")
		table.Text("description").Nullable()
		table.Enum("status", "pending", "approved", "paid", "rejected").Default("pending")
		table.ForeignID("requested_by").References("users").RestrictOnDelete()
		table.ForeignID("approved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	return nil
}
