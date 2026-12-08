package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCMSTables(ctx context.Context) error {
	err := schema.Create(ctx, "cms_pages", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.String("slug").Unique()
		table.Text("body")
		table.Enum("status", "draft", "published", "scheduled").Default("draft")
		table.Timestamp("published_at").Nullable()
		table.ForeignID("author_id").References("users").RestrictOnDelete()
		table.String("seo_title").Nullable()
		table.Text("seo_description").Nullable()
		table.Timestamps()
		table.Index("status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cms_articles", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.String("slug").Unique()
		table.Text("excerpt").Nullable()
		table.Text("body")
		table.String("category").Nullable()
		table.Enum("status", "draft", "published", "scheduled").Default("draft")
		table.Timestamp("published_at").Nullable()
		table.ForeignID("author_id").References("users").RestrictOnDelete()
		table.Timestamps()
		table.Index("status", "published_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cms_media", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("path")
		table.String("name")
		table.String("mime_type").Length(100)
		table.BigInteger("size_bytes")
		table.ForeignID("uploaded_by").References("users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cms_announcements", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("title")
		table.Text("body")
		table.String("audience").Length(50).Default("all")
		table.Enum("status", "draft", "published").Default("draft")
		table.Timestamp("published_at").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cms_menu_items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("label")
		table.String("url")
		table.String("location").Length(50).Default("header")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return nil
}
