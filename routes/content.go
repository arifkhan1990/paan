package routes

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/cms"
	"app/handlers/governance"
	"app/handlers/notifications"
	"app/handlers/recognition"
	appMiddleware "app/middleware"
)

func registerGovernance(route *routing.Router) {
	route.Get("/governance/committees", governance.Committees)
	route.Post("/governance/committees", governance.StoreCommittee)
	route.Get("/governance/committees/{committee}", governance.ShowCommittee)
	route.Post("/governance/committees/{committee}/members", governance.StoreCommitteeMember)

	route.Get("/governance/meetings", governance.Meetings)
	route.Post("/governance/meetings", governance.StoreMeeting)
	route.Get("/governance/meetings/{meeting}", governance.ShowMeeting)
	route.Post("/governance/meetings/{meeting}/minutes", governance.StoreMinutes)

	route.Get("/governance/resolutions", governance.Resolutions)
	route.Post("/governance/resolutions", governance.StoreResolution)

	route.Get("/governance/elections", governance.Elections)
	route.Post("/governance/elections", governance.StoreElection)
	route.Get("/governance/elections/{election}", governance.ShowElection)
	route.Post("/governance/elections/{election}/open", governance.OpenElection)
	route.Post("/governance/elections/{election}/close", governance.CloseElection)
	route.Post("/governance/elections/{election}/candidates", governance.StoreCandidate)
	route.Post("/governance/elections/{election}/ballots", governance.StoreBallot)
	route.Get("/governance/elections/{election}/results", governance.Results)

	route.Get("/governance/complaints", governance.Complaints)
	route.Post("/governance/complaints", governance.StoreComplaint)
	route.Post("/governance/complaints/{complaint}/resolve", governance.ResolveComplaint)
}

func registerCMS(route *routing.Router) {
	// Public reads (openapi security: []): guests get published articles,
	// the homepage layout, and only the menu items marked public; the
	// handlers filter by caller.
	route.Get("/cms/articles", cms.Articles)
	route.Get("/cms/articles/{article}", cms.ShowArticle)
	route.Get("/cms/menus", cms.Menus)
	route.Get("/cms/homepage", cms.Homepage)

	route.Middleware(laravelauth.Authenticate{}, appMiddleware.Audited{}).Group(func(route *routing.Router) {
		route.Get("/cms/pages", cms.Pages)
		route.Post("/cms/pages", cms.StorePage)
		route.Get("/cms/pages/{page}", cms.ShowPage)
		route.Patch("/cms/pages/{page}", cms.UpdatePage)
		route.Delete("/cms/pages/{page}", cms.DestroyPage)
		route.Post("/cms/pages/{page}/publish", cms.PublishPage)

		route.Post("/cms/articles", cms.StoreArticle)
		route.Patch("/cms/articles/{article}", cms.UpdateArticle)
		route.Post("/cms/articles/{article}/publish", cms.PublishArticle)

		route.Get("/cms/media", cms.Media)
		route.Post("/cms/media", cms.StoreMedia)
		route.Delete("/cms/media/{media}", cms.DestroyMedia)

		route.Get("/cms/announcements", cms.Announcements)
		route.Post("/cms/announcements", cms.StoreAnnouncement)
		route.Post("/cms/announcements/{announcement}/publish", cms.PublishAnnouncement)

		route.Put("/cms/menus", cms.UpdateMenus)
		route.Put("/cms/homepage", cms.UpdateHomepage)
		route.Get("/cms/seo", cms.SeoShow)
		route.Put("/cms/seo", cms.SeoUpdate)
	})
}

func registerRecognition(route *routing.Router) {
	route.Get("/recognition/achievements", recognition.Achievements)
	route.Post("/recognition/achievements", recognition.StoreAchievement)
	route.Post("/recognition/achievements/{achievement}/approve", recognition.ApproveAchievement)
	route.Post("/recognition/achievements/{achievement}/reject", recognition.RejectAchievement)

	route.Get("/recognition/awards", recognition.Awards)
	route.Post("/recognition/awards", recognition.StoreAward)
	route.Get("/recognition/nominations", recognition.Nominations)
	route.Post("/recognition/nominations", recognition.StoreNomination)
	route.Post("/recognition/nominations/{nomination}/decide", recognition.DecideNomination)
}

func registerNotifications(route *routing.Router) {
	route.Get("/notifications", notifications.Index)
	route.Post("/notifications/{notification}/read", notifications.Read)
	route.Post("/notifications/read-all", notifications.ReadAll)
	route.Get("/notifications/preferences", notifications.Preferences)
	route.Put("/notifications/preferences", notifications.UpdatePreferences)
	route.Get("/notifications/templates", notifications.Templates)
	route.Post("/notifications/templates", notifications.StoreTemplate)
	route.Get("/notifications/deliveries", notifications.Deliveries)
	route.Post("/notifications/deliveries/{delivery}/retry", notifications.RetryDelivery)
}
