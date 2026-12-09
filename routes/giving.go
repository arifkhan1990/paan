package routes

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/fundraising"
	appMiddleware "app/middleware"
)

func registerGiving(route *routing.Router) {
	// Donation campaigns (OpenAPI: /donations/campaigns...). These aliases
	// predate the API prefix and must keep working.
	route.Get("/donations/campaigns", fundraising.Campaigns)
	route.Get("/donations/campaigns/{campaign}", fundraising.ShowCampaign)
	route.Post("/donations/campaigns/{campaign}/publish", fundraising.PublishCampaign)
	route.Get("/donations/{donation}", fundraising.ShowDonation)

	// The webhook is public: its provider signature is the only credential.
	// Static provider routes avoid a routing conflict with the donation refund
	// route's {donation}/refund pattern.
	for _, provider := range []string{"stripe", "sslcommerz", "bkash"} {
		route.Post("/api/v1/donations/webhooks/"+provider, fundraising.WebhookDonation)
	}
	route.Post("/donations/webhooks/{provider}", fundraising.WebhookDonation)

	route.Prefix("/api/v1").Middleware(laravelauth.Authenticate{}, appMiddleware.Audited{}).Group(func(route *routing.Router) {
		route.Patch("/fundraising/campaigns/{campaign}", fundraising.UpdateCampaign)
		route.Get("/fundraising/pledges", fundraising.PledgeIndex)
		route.Post("/fundraising/pledges", fundraising.PledgeStore)
		route.Get("/fundraising/pledges/{pledge}", fundraising.PledgeShow)
		route.Patch("/fundraising/pledges/{pledge}", fundraising.PledgeUpdate)
		route.Post("/fundraising/pledges/{pledge}/fulfil", fundraising.PledgeFulfil)

		route.Patch("/scholarships/programmes/{programme}", fundraising.UpdateScholarship)
		route.Get("/scholarships/applications", fundraising.ScholarshipApplicationIndex)
		route.Post("/scholarships/applications", fundraising.ScholarshipApplicationStore)
		route.Get("/scholarships/applications/{application}", fundraising.ScholarshipApplicationShow)
		route.Get("/scholarships/awards", fundraising.ScholarshipAwardIndex)
		route.Post("/scholarships/awards/{award}/disburse", fundraising.ScholarshipAwardDisburse)
	})
}
