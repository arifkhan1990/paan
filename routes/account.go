package routes

import (
	"go.laravel.com/routing"

	"app/handlers/account"
)

func registerAccount(route *routing.Router) {
	route.Get("/account/mfa", account.MfaStatus)
	route.Post("/account/mfa/enroll", account.MfaEnroll)
	route.Post("/account/mfa/confirm", account.MfaConfirm)
	route.Post("/account/mfa/disable", account.MfaDisable)

	route.Get("/account/exports", account.Exports)
	route.Post("/account/exports", account.StoreExport)
	route.Get("/account/exports/{export}/download", account.DownloadExport)

	route.Post("/account/deletion", account.RequestDeletion)
}
