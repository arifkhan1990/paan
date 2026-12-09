package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createGivingTables backs pledges, scholarship awards, and verified payment
// webhook replay protection (PA-16, PA-17, PA-25).
func createGivingTables(ctx context.Context) error {
	err := schema.Create(ctx, "pledges", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("donor_user_id").References("users").RestrictOnDelete()
		table.ForeignUUID("campaign_id").References("donation_campaigns").RestrictOnDelete()
		table.Decimal("pledged_amount", 18, 4)
		table.Char("pledged_currency").Length(3).Default("BDT")
		table.Decimal("fulfilled_amount", 18, 4).Default(0)
		table.Char("fulfilled_currency").Length(3).Default("BDT")
		table.Enum("status", "pending", "active", "fulfilled", "partially_fulfilled", "cancelled", "overdue").Default("pending")
		table.Enum("frequency", "one_time", "monthly", "quarterly", "yearly").Default("one_time")
		table.Date("next_due_on").Nullable()
		table.Boolean("anonymous").Default(false)
		table.Boolean("reminders_enabled").Default(true)
		table.Text("note").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.String("method").Length(32).Nullable()
		table.String("payment_reference").Length(120).Nullable()
		table.Timestamps()

		table.Index("donor_user_id", "status")
		table.Index("campaign_id", "status")
		table.Index("status", "next_due_on")
		table.Check("pledges_amount_check", "pledged_amount > 0")
		table.Check("pledges_fulfilled_check", "fulfilled_amount >= 0")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "scholarship_awards", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("application_id").References("scholarship_applications").CascadeOnDelete()
		table.ForeignUUID("programme_id").References("scholarships").RestrictOnDelete()
		table.ForeignID("recipient_id").References("users").RestrictOnDelete()
		table.Decimal("award_amount", 18, 4)
		table.Char("award_currency").Length(3).Default("BDT")
		table.Enum("status", "awarded", "disbursement_pending", "disbursed", "cancelled").Default("awarded")
		table.Decimal("disbursed_amount", 18, 4).Nullable()
		table.Char("disbursed_currency").Length(3).Nullable()
		table.Timestamp("awarded_at")
		table.Timestamp("disbursed_at").Nullable()
		table.UUID("journal_id").Nullable()
		table.Timestamps()

		table.Index("application_id")
		table.Index("programme_id", "status")
		table.Index("recipient_id")
		table.Check("scholarship_awards_amount_check", "award_amount > 0")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "payment_webhook_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("provider").Length(32)
		table.String("provider_event_id").Length(191)
		table.Enum("status", "received", "processed", "ignored", "failed").Default("received")
		table.Text("payload")
		table.Timestamp("received_at")
		table.Timestamps()

		table.Unique("provider", "provider_event_id")
		table.Index("status", "received_at")
	})
}
