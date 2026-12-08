package routes

import (
	"go.laravel.com/routing"

	"app/handlers/academic"
	"app/handlers/memberships"
	"app/handlers/publicsite"
	"app/handlers/verification"
)

func registerRegistry(route *routing.Router) {
	route.Get("/academic/universities", academic.Universities)
	route.Post("/academic/universities", academic.StoreUniversity)
	route.Get("/academic/universities/{university}", academic.ShowUniversity)

	route.Get("/academic/faculties", academic.Faculties)
	route.Post("/academic/faculties", academic.StoreFaculty)
	route.Get("/academic/faculties/{faculty}", academic.ShowFaculty)

	route.Get("/academic/departments", academic.Departments)
	route.Post("/academic/departments", academic.StoreDepartment)
	route.Get("/academic/departments/{department}", academic.ShowDepartment)
	route.Put("/academic/departments/{department}", academic.UpdateDepartment)

	route.Get("/academic/programmes", academic.Programmes)
	route.Post("/academic/programmes", academic.StoreProgramme)
	route.Get("/academic/programmes/{programme}", academic.ShowProgramme)

	route.Get("/academic/cohorts", academic.Cohorts)
	route.Post("/academic/cohorts", academic.StoreCohort)
	route.Get("/academic/cohorts/{cohort}", academic.ShowCohort)

	route.Get("/academic/records", academic.Records)
	route.Post("/academic/records", academic.StoreRecord)
	route.Get("/academic/records/{record}", academic.ShowRecord)
	route.Put("/academic/records/{record}", academic.UpdateRecord)

	route.Get("/memberships", memberships.Index)
	route.Post("/memberships", memberships.Store)
	route.Get("/memberships/me", memberships.Me)
	route.Get("/membership-types", memberships.Types)
	route.Post("/membership-types", memberships.StoreType)
	route.Put("/membership-types/{type}", memberships.UpdateType)
	route.Delete("/membership-types/{type}", memberships.DestroyType)
	route.Get("/memberships/{membership}", memberships.Show)
	route.Put("/memberships/{membership}", memberships.Update)
	route.Post("/memberships/{membership}/approve", memberships.Approve)
	route.Post("/memberships/{membership}/renew", memberships.Renew)
	route.Post("/memberships/{membership}/suspend", memberships.Suspend)
	route.Post("/memberships/{membership}/reinstate", memberships.Reinstate)
	route.Post("/memberships/{membership}/resign", memberships.Resign)
	route.Get("/memberships/{membership}/card", memberships.Card)
	route.Post("/memberships/{membership}/card", memberships.IssueCard)
	route.Get("/memberships/{membership}/history", memberships.History)

	route.Get("/verification/cases", verification.Cases)
	route.Post("/verification/cases", verification.StoreCase)
	route.Get("/verification/queue", verification.Queue)
	route.Get("/verification/cases/{case}", verification.ShowCase)
	route.Post("/verification/cases/{case}/submit", verification.SubmitCase)
	route.Post("/verification/cases/{case}/withdraw", verification.WithdrawCase)
	route.Post("/verification/cases/{case}/assign", verification.AssignCase)
	route.Post("/verification/cases/{case}/review", verification.ReviewCase)
	route.Post("/verification/cases/{case}/approve", verification.ApproveCase)
	route.Post("/verification/cases/{case}/reject", verification.RejectCase)
	route.Post("/verification/cases/{case}/appeal", verification.AppealCase)
	route.Post("/verification/cases/{case}/resubmit", verification.ResubmitCase)
	route.Get("/verification/cases/{case}/timeline", verification.Timeline)
	route.Post("/verification/cases/{case}/evidence", verification.StoreEvidence)
	route.Delete("/verification/evidence/{evidence}", verification.DestroyEvidence)
}

func registerPublic(route *routing.Router) {
	route.Prefix("/api/v1/public").Group(func(route *routing.Router) {
		route.Get("/home", publicsite.Home)
		route.Get("/events", publicsite.Events)
		route.Get("/events/{event}", publicsite.ShowEvent)
		route.Get("/articles", publicsite.Articles)
		route.Get("/articles/{slug}", publicsite.ShowArticle)
		route.Get("/pages/{slug}", publicsite.Page)
		route.Get("/chapters", publicsite.Chapters)
		route.Get("/directory", publicsite.Directory)
		route.Get("/membership-types", publicsite.MembershipTypes)
		route.Post("/contact", publicsite.Contact)
	})
}
