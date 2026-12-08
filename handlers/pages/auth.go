package pages

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/passwords"
	verificationhandler "app/handlers/verification"
	"app/models"
)

func RegisterPage(r *web.Request) *web.Response {
	if models.CurrentUser(r.Context()) != nil {
		return web.Redirect("/dashboard")
	}

	return inertia.Render("Auth/Register", inertia.Props{})
}

// RegisterSubmit reuses the API registration flow (account, consents, session,
// verification link) and turns its JSON success into a page redirect.
func RegisterSubmit(r *web.Request) *web.Response {
	res := authhandlers.Register(r)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/verification")
}

func ForgotPasswordPage(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{})
}

func ForgotPasswordSubmit(r *web.Request) *web.Response {
	res := passwords.Forgot(r)
	if res.Status >= 400 {
		return res
	}

	return web.Back().With("status", "If that email has an account, we've sent it a reset link.")
}

func ResetPasswordPage(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPasswordSubmit(r *web.Request) *web.Response {
	res := passwords.Reset(r)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/login").With("status", "Your password has been reset. Sign in with the new password.")
}

// Verification is the pre-membership hub. It reports the email and membership
// state and the applicant's latest case, so every blocked account knows the
// next step (PA-04-010).
func Verification(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Redirect("/login")
	}

	membership, _ := model.Query[models.Membership]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		First(r)

	verificationCase, _ := model.Query[models.VerificationCase]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		First(r)

	hasCase := verificationCase.ID.String() != "00000000-0000-0000-0000-000000000000"
	evidence := make([]map[string]any, 0)
	if hasCase {
		rows, err := model.Query[models.VerificationEvidence]().
			Where("case_id", "=", verificationCase.ID).
			OrderByDesc("created_at").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			evidence = append(evidence, map[string]any{
				"id":                row.ID,
				"kind":              row.Kind,
				"original_filename": row.OriginalFilename,
				"size_bytes":        row.SizeBytes,
				"created_at":        row.CreatedAt,
			})
		}
	}

	props := inertia.Props{
		"email":          user.Email,
		"verified":       user.EmailVerifiedAt != nil,
		"has_case":       hasCase,
		"case_status":    verificationCase.Status,
		"case_id":        verificationCase.ID,
		"evidence":       evidence,
		"membership":     membership.Status,
		"has_membership": membership.ID.String() != "00000000-0000-0000-0000-000000000000",
	}

	return inertia.Render("Auth/VerifyEmail", props)
}

func StartVerification(r *web.Request) *web.Response {
	res := verificationhandler.StoreCase(r)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/verification").With("status", "Verification case created. Upload your supporting documents to continue.")
}

func UploadVerificationEvidence(r *web.Request) *web.Response {
	res := verificationhandler.StoreEvidence(r)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/verification").With("status", "Document uploaded.")
}

func SubmitVerificationCase(r *web.Request) *web.Response {
	res := verificationhandler.SubmitCase(r)
	if res.Status >= 400 {
		return res
	}

	return web.Redirect("/verification").With("status", "Case submitted. The membership office will review it.")
}

func ResendVerification(r *web.Request) *web.Response {
	res := verificationhandler.Resend(r)
	if res.Status >= 400 {
		return res
	}

	return web.Back().With("status", "A new verification link has been sent to your email address.")
}
