package routes

import (
	"go.laravel.com/routing"

	"app/handlers/careers"
	"app/handlers/chapters"
	"app/handlers/events"
	"app/handlers/mentorship"
)

func registerPrograms(route *routing.Router) {
	route.Get("/careers/companies", careers.Companies)
	route.Post("/careers/companies", careers.StoreCompany)
	route.Get("/careers/companies/{company}", careers.ShowCompany)

	route.Get("/careers/jobs", careers.Jobs)
	route.Post("/careers/jobs", careers.StoreJob)
	route.Get("/careers/jobs/{job}", careers.ShowJob)
	route.Put("/careers/jobs/{job}", careers.UpdateJob)
	route.Delete("/careers/jobs/{job}", careers.DestroyJob)
	route.Post("/careers/jobs/{job}/publish", careers.PublishJob)
	route.Post("/careers/jobs/{job}/close", careers.CloseJob)
	route.Get("/careers/jobs/{job}/applications", careers.Applications)
	route.Post("/careers/jobs/{job}/applications", careers.StoreApplication)
	route.Post("/careers/jobs/{job}/referral", careers.StoreReferral)

	route.Get("/careers/applications/{application}", careers.ShowApplication)
	route.Post("/careers/applications/{application}/shortlist", careers.Shortlist)
	route.Post("/careers/applications/{application}/reject", careers.Reject)
	route.Post("/careers/applications/{application}/interview", careers.Interview)
	route.Post("/careers/applications/{application}/offer", careers.Offer)
	route.Post("/careers/applications/{application}/accept", careers.Accept)
	route.Post("/careers/applications/{application}/decline", careers.Decline)
	route.Post("/careers/applications/{application}/withdraw", careers.Withdraw)

	route.Get("/careers/resources", careers.Resources)
	route.Post("/careers/resources", careers.StoreResource)

	route.Get("/mentorship/mentors", mentorship.Mentors)
	route.Get("/mentorship/mentors/{mentor}", mentorship.ShowMentor)
	route.Get("/mentorship/profile", mentorship.Profile)
	route.Put("/mentorship/profile", mentorship.SaveProfile)

	route.Get("/mentorship/requests", mentorship.Requests)
	route.Post("/mentorship/requests", mentorship.StoreRequest)
	route.Post("/mentorship/requests/{request}/accept", mentorship.AcceptRequest)
	route.Post("/mentorship/requests/{request}/decline", mentorship.DeclineRequest)

	route.Get("/mentorship/matches", mentorship.Matches)
	route.Post("/mentorship/matches/{match}/end", mentorship.EndMatch)
	route.Get("/mentorship/matches/{match}/sessions", mentorship.Sessions)
	route.Post("/mentorship/matches/{match}/sessions", mentorship.StoreSession)
	route.Post("/mentorship/sessions/{session}/complete", mentorship.CompleteSession)
	route.Post("/mentorship/sessions/{session}/feedback", mentorship.StoreFeedback)

	route.Get("/chapters", chapters.Index)
	route.Post("/chapters", chapters.Store)
	route.Get("/chapters/{chapter}", chapters.Show)
	route.Put("/chapters/{chapter}", chapters.Update)
	route.Get("/chapters/{chapter}/memberships", chapters.Memberships)
	route.Post("/chapters/{chapter}/memberships", chapters.Join)
	route.Post("/chapters/{chapter}/memberships/{membership}/approve", chapters.ApproveMembership)
	route.Post("/chapters/{chapter}/leadership", chapters.StoreLeadership)
	route.Delete("/chapters/{chapter}/leadership/{leadership}", chapters.DestroyLeadership)

	route.Get("/events", events.Index)
	route.Post("/events", events.Store)
	route.Get("/events/{event}", events.Show)
	route.Patch("/events/{event}", events.Update)
	route.Post("/events/{event}/publish", events.Publish)
	route.Post("/events/{event}/open-registration", events.OpenRegistration)
	route.Post("/events/{event}/close-registration", events.CloseRegistration)
	route.Post("/events/{event}/complete", events.Complete)
	route.Post("/events/{event}/cancel", events.Cancel)
	route.Post("/events/{event}/archive", events.Archive)
	route.Get("/events/{event}/ticket-types", events.TicketTypes)
	route.Post("/events/{event}/ticket-types", events.StoreTicket)
	route.Get("/events/{event}/registrations", events.Registrations)
	route.Post("/events/{event}/registrations", events.StoreRegistration)
	route.Get("/events/{event}/attendance", events.Attendance)
	route.Get("/events/{event}/certificates", events.Certificates)
	route.Post("/events/{event}/certificates", events.IssueCertificate)
	route.Post("/events/{event}/feedback", events.StoreFeedback)
	route.Post("/event-registrations/{registration}/cancel", events.CancelRegistration)
	route.Post("/events/check-in", events.CheckInByToken)
	route.Post("/event-registrations/{registration}/check-in", events.CheckIn)
}
