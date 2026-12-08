package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityTables(ctx context.Context) error {
	err := schema.Create(ctx, "community_groups", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Enum("visibility", "public", "members", "private").Default("members")
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "community_members", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("group_id").References("community_groups").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Enum("role", "member", "moderator", "owner").Default("member")
		table.Enum("status", "pending", "active", "rejected").Default("active")
		table.Timestamp("created_at").UseCurrent()
		table.Unique("group_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "connections", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("requester_id").References("users").CascadeOnDelete()
		table.ForeignID("addressee_id").References("users").CascadeOnDelete()
		table.Enum("status", "pending", "accepted", "declined", "withdrawn", "blocked").Default("pending")
		table.Text("message").Nullable()
		table.Timestamp("responded_at").Nullable()
		table.Timestamps()
		table.Unique("requester_id", "addressee_id")
		table.Index("addressee_id", "status")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "user_blocks", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignID("blocked_user_id").References("users").CascadeOnDelete()
		table.Text("reason").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("user_id", "blocked_user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.Unique("id")
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("group_id").Nullable().References("community_groups").NullOnDelete()
		table.ForeignUUID("shared_post_id").Nullable().References("posts").NullOnDelete()
		table.Text("body")
		table.Enum("visibility", "public", "verified_members", "connections", "group").Default("verified_members")
		table.Enum("status", "published", "hidden", "removed").Default("published")
		table.Timestamps()
		table.Index("user_id", "created_at")
		table.Index("group_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "post_media", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("post_id").References("posts").CascadeOnDelete()
		table.String("path")
		table.String("mime_type").Length(100)
		table.Integer("sort_order").Default(0)
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "hashtags", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("tag").Unique()
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "post_hashtags", func(table *schema.Blueprint) {
		table.ForeignUUID("post_id").References("posts").CascadeOnDelete()
		table.ForeignUUID("hashtag_id").References("hashtags").CascadeOnDelete()
		table.Primary("post_id", "hashtag_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "comments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.Unique("id")
		table.ForeignUUID("post_id").References("posts").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.ForeignUUID("parent_id").Nullable().References("comments").CascadeOnDelete()
		table.Text("body")
		table.Timestamps()
		table.Index("post_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "reactions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("post_id").References("posts").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.String("type").Length(30).Default("like")
		table.Timestamp("created_at").UseCurrent()
		table.Unique("post_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "content_reports", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignID("reporter_id").References("users").CascadeOnDelete()
		table.String("reportable_type").Length(50)
		table.UUID("reportable_id")
		table.String("reason").Length(100)
		table.Text("details").Nullable()
		table.Enum("status", "open", "resolved", "dismissed").Default("open")
		table.ForeignID("resolved_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamps()
		table.Index("status")
		table.Index("reportable_type", "reportable_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.Enum("type", "direct", "group").Default("direct")
		table.String("subject").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamp("last_message_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "conversation_members", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("conversation_id").References("conversations").CascadeOnDelete()
		table.ForeignID("user_id").References("users").CascadeOnDelete()
		table.Enum("role", "member", "owner").Default("member")
		table.Timestamp("last_read_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("conversation_id", "user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("conversation_id").References("conversations").CascadeOnDelete()
		table.ForeignID("sender_id").References("users").CascadeOnDelete()
		table.Text("body")
		table.Timestamps()
		table.Index("conversation_id", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "message_attachments", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("message_id").References("messages").CascadeOnDelete()
		table.String("path")
		table.String("original_filename")
		table.String("mime_type").Length(100)
		table.BigInteger("size_bytes")
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "message_reports", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("message_id").References("messages").CascadeOnDelete()
		table.ForeignID("reporter_id").References("users").CascadeOnDelete()
		table.String("reason").Length(100)
		table.Enum("status", "open", "resolved", "dismissed").Default("open")
		table.Timestamp("created_at").UseCurrent()
	})
	if err != nil {
		return err
	}

	return nil
}
