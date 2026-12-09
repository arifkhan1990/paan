package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// The homepage layout is a public read and a permissioned write: anyone may
// see the section composition, only a holder of cms.homepage.manage may
// replace it (openapi cmsHomepageShow / cmsHomepageUpdate).
func TestHomepageSectionLayoutContract(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	empty := client.GetJSON("/api/v1/cms/homepage").AssertOK().JSON[map[string]any]()
	if sections, ok := empty["sections"].([]any); !ok || len(sections) != 0 {
		t.Fatalf("expected an empty section list before any save: %v", empty)
	}

	client.PutJSON("/api/v1/cms/homepage", map[string]any{}).AssertUnauthorized()

	outsider := client.Create(factories.User)
	client.ActingAs(&outsider).PutJSON("/api/v1/cms/homepage", map[string]any{
		"sections": []map[string]any{{"type": "hero", "enabled": true, "order": 0}},
	}).AssertStatus(403)

	editor := client.Create(factories.User)
	giveRole(t, client.Context(), &editor, "content_editor")

	saved := client.ActingAs(&editor).PutJSON("/api/v1/cms/homepage", map[string]any{
		"sections": []map[string]any{
			{"type": "hero", "title": "Welcome alumni", "enabled": true, "order": 0},
			{"type": "donation_cta", "enabled": false, "order": 1},
		},
	}).AssertOK().JSON[map[string]any]()
	sections, ok := saved["sections"].([]any)
	if !ok || len(sections) != 2 {
		t.Fatalf("saved layout missing its sections: %v", saved)
	}
	updatedAt, _ := saved["updated_at"].(string)
	if updatedAt < "2020" {
		t.Fatalf("save response has no usable updated_at: %v", saved)
	}

	again := client.GetJSON("/api/v1/cms/homepage").AssertOK().JSON[map[string]any]()
	if stored, ok := again["sections"].([]any); !ok || len(stored) != 2 {
		t.Fatalf("public read does not reflect the saved layout: %v", again)
	}

	bad := client.ActingAs(&editor).PutJSON("/api/v1/cms/homepage", map[string]any{
		"sections": []map[string]any{{"type": "carousel", "enabled": true, "order": 0}},
	}).AssertStatus(422).JSON[map[string]any]()
	envelope, _ := bad["error"].(map[string]any)
	if envelope["code"] != "VALIDATION_FAILED" {
		t.Fatalf("wrong error code: %v", envelope)
	}
	details, _ := envelope["details"].(map[string]any)
	fields, _ := details["errors"].(map[string]any)
	if _, ok := fields["sections[0].type"]; !ok {
		t.Fatalf("missing field error for the unknown section type: %v", fields)
	}
}

// SEO defaults are per path, stored through system_settings, with the
// Open Graph image resolved from the media library (openapi cmsSeoShow /
// cmsSeoUpdate).
func TestSeoSettingsContract(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	client.GetJSON("/api/v1/cms/seo").AssertUnauthorized()

	outsider := client.Create(factories.User)
	client.ActingAs(&outsider).GetJSON("/api/v1/cms/seo").AssertStatus(403)

	editor := client.Create(factories.User)
	giveRole(t, client.Context(), &editor, "content_editor")

	client.ActingAs(&editor).GetJSON("/api/v1/cms/seo").AssertNotFound()

	client.ActingAs(&editor).PutJSON("/api/v1/cms/seo", map[string]any{
		"canonical": "example.com",
	}).AssertStatus(422)

	media := models.CMSMedia{
		Path:       "https://cdn.example.com/og.png",
		Name:       "og.png",
		MimeType:   "image/png",
		SizeBytes:  2048,
		UploadedBy: editor.ID,
	}
	if err := model.Create(client.Context(), &media); err != nil {
		t.Fatal(err)
	}

	saved := client.ActingAs(&editor).PutJSON("/api/v1/cms/seo", map[string]any{
		"title":       "Primeasia Alumni Network",
		"description": "The alumni directory and community.",
		"robots":      "index_nofollow",
		"og_media_id": media.ID.String(),
	}).AssertOK().JSON[map[string]any]()
	if saved["og_image_url"] != media.Path {
		t.Fatalf("og image not resolved from media: %v", saved)
	}
	if saved["robots"] != "index_nofollow" {
		t.Fatalf("robots not stored: %v", saved)
	}
	if saved["sitemap_included"] != true {
		t.Fatalf("sitemap flag should default to true: %v", saved)
	}
	if saved["path"] != nil {
		t.Fatalf("global scope must have no path: %v", saved)
	}

	client.ActingAs(&editor).GetJSON("/api/v1/cms/seo?path=/about").AssertNotFound()
	client.ActingAs(&editor).PutJSON("/api/v1/cms/seo", map[string]any{
		"path":  "/about",
		"title": "About PAAN",
	}).AssertOK()
	about := client.ActingAs(&editor).GetJSON("/api/v1/cms/seo?path=/about").AssertOK().JSON[map[string]any]()
	if about["title"] != "About PAAN" || about["path"] != "/about" {
		t.Fatalf("per-path settings not stored: %v", about)
	}

	client.ActingAs(&editor).PutJSON("/api/v1/cms/seo", map[string]any{
		"og_media_id": "11111111-1111-1111-1111-111111111111",
	}).AssertStatus(422)
	client.ActingAs(&editor).PutJSON("/api/v1/cms/seo", map[string]any{
		"robots": "index-maybe",
	}).AssertStatus(422)
}

// Menus are keyed documents replaced whole: each caller sees only the items
// their audience allows (openapi cmsMenuIndex / cmsMenuUpdate).
func TestMenuReplaceContract(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	guest := client.GetJSON("/api/v1/cms/menus").AssertOK().JSON[[]any]()
	if len(guest) != 0 {
		t.Fatalf("expected no menus before the first save: %v", guest)
	}

	client.PutJSON("/api/v1/cms/menus", map[string]any{}).AssertUnauthorized()

	editor := client.Create(factories.User)
	giveRole(t, client.Context(), &editor, "content_editor")
	member := client.Create(factories.User)

	client.ActingAs(&editor).PutJSON("/api/v1/cms/menus", map[string]any{
		"key": "primary",
		"items": []map[string]any{
			{"label": "Home", "url": "/", "visible_to": "public"},
			{"label": "Directory", "url": "/directory", "visible_to": "verified_members"},
			{
				"label": "Dashboard", "url": "/dashboard", "visible_to": "staff",
				"children": []map[string]any{{"label": "Audit log", "url": "/admin/audit-logs"}},
			},
		},
	}).AssertOK()

	publicItems := menuItems(t, client.GetJSON("/api/v1/cms/menus").AssertOK().JSON[[]map[string]any]())
	if len(publicItems) != 1 {
		t.Fatalf("guest should see only public items: %v", publicItems)
	}

	memberItems := menuItems(t, client.ActingAs(&member).GetJSON("/api/v1/cms/menus").AssertOK().JSON[[]map[string]any]())
	if len(memberItems) != 2 {
		t.Fatalf("member should see public and member-portal items: %v", memberItems)
	}

	staffMenu := client.ActingAs(&editor).GetJSON("/api/v1/cms/menus").AssertOK().JSON[[]map[string]any]()
	staffItems := menuItems(t, staffMenu)
	if len(staffItems) != 3 {
		t.Fatalf("staff should see every item: %v", staffItems)
	}
	dashboard, _ := staffItems[2].(map[string]any)
	if children, ok := dashboard["children"].([]any); !ok || len(children) != 1 {
		t.Fatalf("nested children lost in storage: %v", dashboard)
	}

	client.ActingAs(&editor).PutJSON("/api/v1/cms/menus", map[string]any{
		"key": "primary",
		"items": []map[string]any{
			{"label": "Home", "url": "/", "visible_to": "public"},
		},
	}).AssertOK()
	if replaced := menuItems(t, client.GetJSON("/api/v1/cms/menus").AssertOK().JSON[[]map[string]any]()); len(replaced) != 1 {
		t.Fatalf("a second write must replace, not append: %v", replaced)
	}

	bad := client.ActingAs(&editor).PutJSON("/api/v1/cms/menus", map[string]any{
		"key":   "footer",
		"items": []map[string]any{{"url": "/contact"}},
	}).AssertStatus(422).JSON[map[string]any]()
	envelope, _ := bad["error"].(map[string]any)
	details, _ := envelope["details"].(map[string]any)
	fields, _ := details["errors"].(map[string]any)
	if _, ok := fields["items[0].label"]; !ok {
		t.Fatalf("missing field error for a labelless item: %v", fields)
	}
}

// menuItems flattens the single menu returned by the index to its items.
func menuItems(t *testing.T, menus []map[string]any) []any {
	t.Helper()
	if len(menus) != 1 {
		t.Fatalf("expected exactly one menu: %v", menus)
	}
	items, ok := menus[0]["items"].([]any)
	if !ok {
		t.Fatalf("menu has no items: %v", menus[0])
	}
	return items
}
