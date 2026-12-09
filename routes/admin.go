package routes

import (
	"go.laravel.com/routing"

	"app/handlers/account"
	"app/handlers/admin"
	"app/handlers/reports"
)

func registerAdmin(route *routing.Router) {
	route.Get("/admin/users", admin.Users)
	route.Post("/admin/users", admin.StoreUser)
	route.Get("/admin/users/{user}", admin.ShowUser)
	route.Patch("/admin/users/{user}", admin.UpdateUser)
	route.Get("/admin/users/{user}/roles", admin.UserRoles)
	route.Post("/admin/users/{user}/roles", admin.StoreUserRole)
	route.Post("/admin/users/{user}/suspend", admin.SuspendUser)
	route.Post("/admin/users/{user}/reinstate", admin.ReinstateUser)

	route.Get("/admin/roles", admin.Roles)
	route.Post("/admin/roles", admin.StoreRole)
	route.Get("/admin/roles/{role}", admin.ShowRole)
	route.Patch("/admin/roles/{role}", admin.UpdateRole)
	route.Get("/admin/permissions", admin.Permissions)

	route.Get("/admin/settings", admin.Settings)
	route.Put("/admin/settings/{key}", admin.UpdateSetting)

	route.Get("/admin/audit-logs", admin.AuditLogs)
	route.Get("/admin/audit-logs/export", admin.ExportAuditLogs)
	route.Get("/admin/audit-logs/{entry}", admin.ShowAuditLog)
	route.Get("/admin/security-events", admin.SecurityEvents)
	route.Get("/admin/contact-inquiries", admin.ContactInquiries)
	route.Put("/admin/contact-inquiries/{inquiry}", admin.UpdateContactInquiry)

	route.Get("/reports/overview", reports.Overview)
	route.Get("/reports/membership", reports.Membership)
	route.Get("/reports/engagement", reports.Engagement)
	route.Get("/reports/finance", reports.Finance)
	route.Get("/reports/exports", reports.Exports)
	route.Post("/reports/exports", reports.StoreExport)
	route.Get("/reports/exports/{export}", reports.ShowExport)
	route.Get("/reports/exports/{export}/download", reports.DownloadExport)

	route.Get("/admin/account-deletions", account.DeletionRequests)
	route.Post("/admin/account-deletions/{request}/approve", account.ApproveDeletion)
	route.Post("/admin/account-deletions/{request}/reject", account.RejectDeletion)
}
