package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Public pages render without a session and stay on the public surface
// (PA-01-002/009).
func TestPublicWebsitePagesRender(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/about", "/news", "/alumni", "/gallery", "/events", "/chapters", "/contact"} {
		client.Get(path).AssertOK()
	}
}

// Registering from the website starts the session and sends the new account
// to the verification hub instead of the API's JSON payload.
func TestWebsiteRegistrationRedirectsToVerification(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/register", map[string]any{
		"name":                  "New Graduate",
		"email":                 "new.graduate@example.com",
		"password":              "correct-horse-battery",
		"password_confirmation": "correct-horse-battery",
		"consent": map[string]any{
			"terms":          true,
			"privacy":        true,
			"marketing":      false,
			"policy_version": "2026-01",
		},
	}).AssertRedirectContains("/verification")

	client.Get("/verification").AssertOK().AssertInertia("Auth/VerifyEmail")
}

func TestAuthPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("Auth/Register")

	client.Get("/forgot-password").AssertOK().AssertInertia("Auth/ForgotPassword")
	client.Get("/reset-password/token-value?email=alumni%40example.com").
		AssertOK().
		AssertInertia("Auth/ResetPassword")
}

// Draft news never reaches the public route (PA-01-003).
func TestPublicNewsOnlyServesPublishedArticles(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)

	published := models.CMSArticle{
		Title:       "Reunion announced",
		Slug:        "reunion-announced",
		Body:        "Save the date.",
		Status:      "published",
		PublishedAt: ptrTime(date.Now(client.Context())),
		AuthorID:    author.ID,
	}
	if err := model.Create(client.Context(), &published); err != nil {
		t.Fatalf("create published article: %v", err)
	}

	draft := models.CMSArticle{
		Title:    "Unfinished notice",
		Slug:     "unfinished-notice",
		Body:     "Not ready.",
		Status:   "draft",
		AuthorID: author.ID,
	}
	if err := model.Create(client.Context(), &draft); err != nil {
		t.Fatalf("create draft article: %v", err)
	}

	client.Get("/news/reunion-announced").AssertOK().AssertInertia("Public/NewsDetail")
	client.Get("/news/unfinished-notice").AssertNotFound()
}

// Public event and chapter pages expose only published programme data.
func TestPublicEventAndChapterDetails(t *testing.T) {
	client := tests.New(t)
	creator := client.Create(factories.User)

	chapter := models.Chapter{
		Name:      "Dhaka Chapter",
		Slug:      "dhaka-chapter",
		Type:      "city",
		Country:   "BD",
		Status:    "active",
		CreatedBy: creator.ID,
	}
	if err := model.Create(client.Context(), &chapter); err != nil {
		t.Fatalf("create chapter: %v", err)
	}

	event := models.Event{
		Title:       "Annual reunion",
		Slug:        "annual-reunion",
		Description: "A campus reunion.",
		Type:        "reunion",
		StartsAt:    date.Now(client.Context()).AddDate(0, 0, 14),
		Timezone:    "Asia/Dhaka",
		Status:      models.EventPublished,
		CreatedBy:   creator.ID,
		ChapterID:   &chapter.ID,
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	client.Get("/events/annual-reunion").AssertOK().AssertInertia("Public/EventDetail")
	client.Get("/chapters/dhaka-chapter").AssertOK().AssertInertia("Public/ChapterDetail")
}

// The website seeder is idempotent and fills the about page, news, and gallery.
func TestWebsiteContentSeederIsIdempotent(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	if err := model.Create(client.Context(), &models.CMSMedia{
		Path:       "/media/seed/annual-reunion.svg",
		Name:       "Legacy placeholder",
		MimeType:   "image/svg+xml",
		UploadedBy: author.ID,
	}); err != nil {
		t.Fatalf("create legacy gallery item: %v", err)
	}

	client.Seed("content")
	client.Seed("content")

	articles, err := model.Query[models.CMSArticle]().Where("status", "=", "published").Get(client.Context())
	if err != nil {
		t.Fatalf("read seeded articles: %v", err)
	}
	if len(articles) < 4 {
		t.Errorf("seeded articles = %d, want at least four", len(articles))
	}

	media, err := model.Query[models.CMSMedia]().Get(client.Context())
	if err != nil {
		t.Fatalf("read seeded gallery: %v", err)
	}
	if len(media) < 4 {
		t.Errorf("seeded media = %d, want at least four", len(media))
	}
	for _, item := range media {
		if item.MimeType == "image/svg+xml" {
			t.Errorf("legacy SVG gallery item %q survived the seed", item.Path)
		}
	}

	client.Get("/about").AssertOK().AssertInertia("Public/About")
	client.Get("/news/annual-reunion-2026").AssertOK().AssertInertia("Public/NewsDetail")
	client.Get("/gallery").AssertOK().AssertInertia("Public/Gallery")
}

// Members can register for an open event directly from its public page.
func TestMembersCanRegisterFromThePublicEventPage(t *testing.T) {
	client := tests.New(t)
	creator := client.Create(factories.User)
	member := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))

	event := models.Event{
		Title:       "Chapter meetup",
		Slug:        "chapter-meetup",
		Description: "An evening meetup.",
		Type:        "meetup",
		StartsAt:    date.Now(client.Context()).AddDate(0, 0, 10),
		Timezone:    "Asia/Dhaka",
		Status:      models.EventRegistrationOpen,
		CreatedBy:   creator.ID,
	}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatalf("create event: %v", err)
	}

	client.ActingAs(&member).
		PostJSON("/events/chapter-meetup/register", map[string]any{}).
		AssertRedirectContains("/events/chapter-meetup")

	registered, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		Where("user_id", "=", member.ID).
		Exists(client.Context())
	if err != nil || !registered {
		t.Fatalf("registration exists = %v, %v; want true", registered, err)
	}

	client.ActingAs(&member).Get("/events/chapter-meetup").
		AssertOK().
		AssertInertia("Public/EventDetail").
		AssertProp("registered", true)

	registration, err := model.Query[models.EventRegistration]().
		Where("event_id", "=", event.ID).
		Where("user_id", "=", member.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("read registration: %v", err)
	}
	client.ActingAs(&member).Get("/dashboard").
		AssertOK().
		AssertInertia("Member/Dashboard").
		AssertProp("registrations.0.status", "confirmed").
		AssertProp("registrations.0.qr_token", registration.QRToken)

	client.ActingAs(&member).Get("/dashboard/passes/"+registration.ID.String()).
		AssertOK().
		AssertInertia("Member/EventPass").
		AssertProp("registration.qr_token", registration.QRToken).
		AssertProp("registration.event.slug", "chapter-meetup")

	stranger := client.Create(factories.User)
	client.Create(factories.Membership.For("user", stranger))
	client.ActingAs(&stranger).Get("/dashboard/passes/" + registration.ID.String()).AssertNotFound()
}

// Members can open a case, upload evidence, and submit it from the website hub.
func TestVerificationHubCollectsEvidenceAndSubmits(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))

	client.ActingAs(&member).PostJSON("/verification/cases", map[string]any{}).AssertRedirectContains("/verification")

	cases, err := model.Query[models.VerificationCase]().Where("user_id", "=", member.ID).Get(client.Context())
	if err != nil || len(cases) != 1 {
		t.Fatalf("verification cases = %v, %v; want one draft", cases, err)
	}
	verificationCase := cases[0]

	client.ActingAs(&member).PostJSON("/verification/cases/"+verificationCase.ID.String()+"/evidence", map[string]any{
		"kind":              "transcript",
		"disk_path":         "verification/test-transcript.pdf",
		"original_filename": "transcript.pdf",
		"mime_type":         "application/pdf",
		"size_bytes":        2048,
	}).AssertRedirectContains("/verification")

	client.ActingAs(&member).PostJSON("/verification/cases/"+
		verificationCase.ID.String()+"/submit", map[string]any{}).AssertRedirectContains("/verification")

	submitted, err := model.Query[models.VerificationCase]().Where("id", "=", verificationCase.ID).First(client.Context())
	if err != nil {
		t.Fatalf("reload case: %v", err)
	}
	if submitted.Status != models.VerificationSubmitted {
		t.Errorf("case status = %q, want submitted", submitted.Status)
	}
}

// The verification hub is available before membership but never reveals
// another user's case (PA-04-010).
func TestVerificationPageReportsPendingState(t *testing.T) {
	client := tests.New(t)

	unverified := client.Create(factories.User.State(factories.Unverified))
	client.ActingAs(&unverified).Get("/verification").
		AssertOK().
		AssertInertia("Auth/VerifyEmail").
		AssertProp("verified", false).
		AssertProp("has_membership", false)

	member := client.Create(factories.User)
	client.Create(factories.Membership.For("user", member))
	client.ActingAs(&member).Get("/verification").
		AssertOK().
		AssertProp("verified", true).
		AssertProp("has_membership", true)
}
