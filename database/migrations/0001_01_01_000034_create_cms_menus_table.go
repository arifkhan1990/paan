package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createCMSMenusTable stores each named navigation menu (primary, footer, …)
// as one JSON document so a menu's items are replaced atomically with their
// audience visibility (openapi Menu / cmsMenuUpdate). It retires the flat
// cms_menu_items table, which no handler, seed, or test reads anymore.
func createCMSMenusTable(ctx context.Context) error {
	if err := schema.Create(ctx, "cms_menus", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("key").Length(40).Unique()
		table.JSONB("items")
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.DropIfExists(ctx, "cms_menu_items")
}
