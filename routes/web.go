package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/governance"
	"app/handlers/pages"
	"app/handlers/passwords"
	"app/handlers/verification"
	appMiddleware "app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", pages.Home)
	route.Get("/about", pages.About)
	route.Get("/news", pages.News)
	route.Get("/news/{slug}", pages.NewsShow)
	route.Get("/alumni", pages.Alumni)
	route.Get("/gallery", pages.Gallery)
	route.Get("/events", pages.PublicEvents)
	route.Get("/events/{slug}", pages.PublicEventShow)
	route.Get("/chapters", pages.PublicChapters)
	route.Get("/chapters/{slug}", pages.PublicChapterShow)
	route.Get("/contact", pages.ContactPage)
	route.Post("/contact", pages.ContactSubmit)

	route.Get("/register", pages.RegisterPage)
	route.Post("/register", pages.RegisterSubmit)

	route.Get("/login", pages.LoginPage).Name("login")
	route.Post("/login", pages.Login)

	route.Get("/forgot-password", pages.ForgotPasswordPage)
	route.Post("/forgot-password", pages.ForgotPasswordSubmit)
	route.Get("/reset-password/{token}", pages.ResetPasswordPage).Name("password.reset")
	route.Post("/reset-password", pages.ResetPasswordSubmit)

	route.Middleware(laravelauth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/admin", pages.Admin)
		route.Get("/admin/audit-logs", pages.AuditLogs)
		route.Post("/logout", pages.Logout)
		route.Get("/verification", pages.Verification).Name("verification.notice")
		route.Post("/verification/resend", pages.ResendVerification)
		route.Post("/verification/cases", pages.StartVerification).Middleware(appMiddleware.Audited{})
		route.Post("/verification/cases/{case}/evidence", pages.UploadVerificationEvidence).Middleware(appMiddleware.Audited{})
		route.Post("/verification/cases/{case}/submit", pages.SubmitVerificationCase).Middleware(appMiddleware.Audited{})

		// The member portal is closed to unverified accounts and to users who
		// have not completed alumni verification (PA-02-002, PA-05-006).
		route.Middleware(laravelauth.RequireVerifiedEmail{}, appMiddleware.Member{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", pages.Dashboard)
			route.Get("/dashboard/passes/{registration}", pages.EventPass)
			route.Post("/events/{slug}/register", pages.RegisterForEvent).Middleware(appMiddleware.Audited{})
			route.Get("/directory", pages.Directory)
			route.Get("/profile", pages.Profile)
			route.Get("/feed", pages.Feed)
			route.Get("/careers", pages.Careers)
			route.Get("/mentorship", pages.Mentorship)
		})
	})

	// The auth endpoints answer under /api/v1 but live in the web group so
	// the session guard has StartSession (docs/05-api/authentication.md §2).
	route.Prefix("/api/v1/auth").Group(func(route *routing.Router) {
		route.Post("/register", auth.Register).Name("auth.register")
		route.Post("/login", auth.Login).Name("auth.login")
		route.Post("/password/forgot", passwords.Forgot).Name("auth.password.forgot")
		route.Post("/password/reset", passwords.Reset).Name("auth.password.reset")
		route.Post("/mfa/challenge", auth.ChallengeMfa).Name("auth.mfa.challenge")
		// Enrolment accepts either a signed-in user or the enrolment challenge
		// issued to roles that mandate MFA at login.
		route.Post("/mfa/enroll", auth.EnrollMfa).Name("auth.mfa.enroll")
		route.Post("/mfa/enroll/confirm", auth.ConfirmEnrollment).Name("auth.mfa.confirm")

		route.Middleware(laravelauth.Authenticate{}, appMiddleware.Audited{}).Group(func(route *routing.Router) {
			route.Post("/logout", auth.Logout).Name("auth.logout")
			route.Get("/session", auth.Session).Name("auth.session")
			route.Get("/sessions", auth.ListSessions).Name("auth.sessions.list")
			route.Post("/sessions/revoke-others", auth.RevokeOthers).Name("auth.sessions.revoke-others")
			route.Delete("/sessions/{session}", auth.RevokeSession).Name("auth.sessions.revoke")
			route.Put("/password", passwords.Change).Name("auth.password.change")

			route.Delete("/mfa", auth.DisableMfa).Name("auth.mfa.disable")
			route.Post("/mfa/recovery-codes", auth.RegenerateRecoveryCodes).Name("auth.mfa.recovery-codes")

			route.Get("/email/verify", verification.Notice)

			route.Post("/email/verification-notification", verification.Resend).
				Name("verification.resend").
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))

			route.Get("/email/verify/{id}/{hash}", verification.Verify).
				Name("verification.verify").
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		})
	})

	route.Prefix("/api/v1").Middleware(laravelauth.Authenticate{}, appMiddleware.Audited{}).Group(func(route *routing.Router) {
		// Member-only domains also require a verified email and an active
		// membership; staff domains keep their own role checks below.
		route.Middleware(laravelauth.RequireVerifiedEmail{}, appMiddleware.Member{}).Group(func(route *routing.Router) {
			registerProfiles(route)
			registerDirectory(route)
			registerConnections(route)
			registerCommunity(route)
			registerMessaging(route)
		})

		registerPrograms(route)
		registerFinance(route)
		registerGovernance(route)
		registerRecognition(route)
		registerNotifications(route)
		registerAdmin(route)
		registerAccount(route)
		registerRegistry(route)
	})

	registerPublic(route)
	registerGiving(route)

	// Public CMS reads live outside the session guard (openapi security: []);
	// registerCMS adds Authenticate + Audited to the staff-only surface.
	route.Prefix("/api/v1").Group(registerCMS)

	// Public committee roster (openapi committeeMemberIndex, security: []).
	route.Get("/api/v1/governance/committees/{committee}/members", governance.CommitteeMembers)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
