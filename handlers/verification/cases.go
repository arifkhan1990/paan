package verification

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/models"
	"app/policies"
)

type CaseFilters struct {
	Status string `json:"status"`
}

func Cases(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	filters, err := r.Query[CaseFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.VerificationCase]().
		With("user").
		OrderByDesc("created_at")
	if !isReviewer(r) {
		query = query.Where("user_id", "=", user.ID)
	}
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}

	cases, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(cases)
}

func Queue(r *web.Request) *web.Response {
	if !isReviewer(r) {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("Only membership reviewers can see the queue.")})
	}

	cases, err := model.Query[models.VerificationCase]().
		WhereIn("status", []string{"submitted", "under_review", "resubmitted", "appealed"}).
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(cases)
}

func StoreCase(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	existing, err := model.Query[models.VerificationCase]().
		Where("user_id", "=", user.ID).
		WhereIn("status", []string{"draft", "submitted", "under_review", "appealed", "resubmitted"}).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if existing {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You already have an open verification case.")})
	}

	verificationCase := models.VerificationCase{UserID: user.ID, Status: models.VerificationDraft}
	if err := model.Create(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.Created(verificationCase)
}

func ShowCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.VerificationCase]().
		Where("id", "=", verificationCase.ID).
		With("user").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	evidence, err := model.Query[models.VerificationEvidence]().
		Where("case_id", "=", verificationCase.ID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"case": loaded, "evidence": evidence})
}

func SubmitCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SubmitVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}
	if verificationCase.Status != models.VerificationDraft && verificationCase.Status != models.VerificationResubmitted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This case cannot be submitted now.")})
	}

	evidence, err := model.Query[models.VerificationEvidence]().
		Where("case_id", "=", verificationCase.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if evidence == 0 {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Upload at least one evidence document first.")})
	}

	now := date.Now(r)
	verificationCase.Status = models.VerificationSubmitted
	verificationCase.SubmittedAt = &now
	if err := model.Save(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

func WithdrawCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SubmitVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}
	if verificationCase.Status == models.VerificationApproved {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("An approved case cannot be withdrawn.")})
	}

	verificationCase.Status = models.VerificationDraft
	if err := model.Save(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

type AssignRequest struct {
	ReviewerID int64 `json:"reviewer_id"`
}

func (f *AssignRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ReviewerID, rule.Required),
	)
}

func AssignCase(r *web.Request) *web.Response {
	if !isReviewer(r) {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("Only membership reviewers can assign cases.")})
	}

	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if verificationCase.Status != models.VerificationSubmitted && verificationCase.Status != models.VerificationResubmitted {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This case is not waiting for review.")})
	}

	form, err := r.Validate[AssignRequest]()
	if err != nil {
		return web.Fail(err)
	}

	verificationCase.AssignedTo = &form.ReviewerID
	verificationCase.Status = models.VerificationUnderReview
	if err := model.Save(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

type ReviewRequest struct {
	Action string `json:"action"`
	Notes  string `json:"notes"`
}

func (f *ReviewRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In("note", "request_more_info", "approve", "reject")),
		rule.Field(&f.Notes, rule.Max(5000)),
	)
}

func ReviewCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReviewRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	review := models.VerificationReview{
		CaseID:     verificationCase.ID,
		ReviewerID: user.ID,
		Action:     models.VerificationAction(form.Action),
		Notes:      optional(form.Notes),
	}
	if err := model.Create(r, &review); err != nil {
		return web.Fail(err)
	}

	switch review.Action {
	case models.VerificationActionApprove:
		return approve(r, &verificationCase, form.Notes)
	case models.VerificationActionReject:
		return reject(r, &verificationCase, form.Notes)
	default:
		verificationCase.Status = models.VerificationUnderReview
		if err := model.Save(r, &verificationCase); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"case": verificationCase, "review": review})
}

type DecisionRequest struct {
	Notes  string `json:"notes"`
	TypeID string `json:"type_id"`
}

func ApproveCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DecisionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	return approve(r, &verificationCase, form.Notes, form.TypeID)
}

func RejectCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ReviewVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DecisionRequest]()
	if err != nil {
		return web.Fail(err)
	}

	return reject(r, &verificationCase, form.Notes)
}

func AppealCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if verificationCase.UserID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Case not found.")})
	}
	if verificationCase.Status != models.VerificationRejected {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a rejected case can be appealed.")})
	}

	verificationCase.Status = models.VerificationAppealed
	if err := model.Save(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

func ResubmitCase(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r.Context())
	if verificationCase.UserID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Case not found.")})
	}
	if verificationCase.Status != models.VerificationAppealed && verificationCase.Status != models.VerificationRejected {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This case cannot be resubmitted.")})
	}

	now := date.Now(r)
	verificationCase.Status = models.VerificationResubmitted
	verificationCase.SubmittedAt = &now
	if err := model.Save(r, &verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

type EvidenceRequest struct {
	Kind             string      `json:"kind"`
	File             *web.Upload `json:"file"`
	DiskPath         string      `json:"disk_path"`
	OriginalFilename string      `json:"original_filename"`
	MimeType         string      `json:"mime_type"`
	SizeBytes        int64       `json:"size_bytes"`
}

func (f *EvidenceRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("academic_record", "certificate", "transcript", "student_id", "other")),
		rule.Field(&f.File, rule.File, rule.Mimes("pdf", "image/*"), rule.Max(10240)),
		rule.Field(&f.DiskPath, rule.Max(1000)),
		rule.Field(&f.OriginalFilename, rule.Max(300)),
		rule.Field(&f.MimeType, rule.Max(100)),
	)
}

func StoreEvidence(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.SubmitVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}
	if verificationCase.Status != models.VerificationDraft && verificationCase.Status != models.VerificationResubmitted &&
		verificationCase.Status != models.VerificationRejected && verificationCase.Status != models.VerificationAppealed {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Evidence cannot be added at this stage.")})
	}

	form, err := r.Validate[EvidenceRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	diskPath := form.DiskPath
	filename := form.OriginalFilename
	mimeType := form.MimeType
	size := form.SizeBytes
	if form.File != nil {
		stored, err := form.File.Store(r, storage.From(r), "verification/"+verificationCase.ID.String())
		if err != nil {
			return web.Fail(err)
		}
		diskPath = stored
		filename = form.File.Name
		mimeType = form.File.ContentType()
		size = form.File.Size
	}
	if diskPath == "" || filename == "" {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("Attach a document to upload.")})
	}
	evidence := models.VerificationEvidence{
		CaseID:           verificationCase.ID,
		Kind:             models.VerificationEvidenceKind(form.Kind),
		DiskPath:         diskPath,
		OriginalFilename: filename,
		MimeType:         mimeType,
		SizeBytes:        size,
		UploadedBy:       user.ID,
	}
	if err := model.Create(r, &evidence); err != nil {
		return web.Fail(err)
	}

	return web.Created(evidence)
}

func DestroyEvidence(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	evidence, err := model.FromRoute[models.VerificationEvidence](r, "evidence")
	if err != nil {
		return web.Fail(err)
	}
	if evidence.UploadedBy != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Evidence not found.")})
	}

	if err := model.Delete(r, &evidence); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Timeline(r *web.Request) *web.Response {
	verificationCase, err := model.FromRoute[models.VerificationCase](r, "case")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewVerificationCase(&verificationCase)); err != nil {
		return web.Fail(err)
	}

	reviews, err := model.Query[models.VerificationReview]().
		Where("case_id", "=", verificationCase.ID).
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"case": verificationCase, "reviews": reviews})
}

func approve(r *web.Request, verificationCase *models.VerificationCase, notes string, typeIDs ...string) *web.Response {
	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	verificationCase.Status = models.VerificationApproved
	verificationCase.DecidedBy = &user.ID
	verificationCase.DecidedAt = &now
	verificationCase.DecisionNotes = optional(notes)
	if err := model.Save(r, verificationCase); err != nil {
		return web.Fail(err)
	}

	membershipID, err := grantMembership(r, verificationCase.UserID, typeIDs...)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"case":          verificationCase,
		"membership_id": membershipID,
	})
}

func reject(r *web.Request, verificationCase *models.VerificationCase, notes string) *web.Response {
	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	verificationCase.Status = models.VerificationRejected
	verificationCase.DecidedBy = &user.ID
	verificationCase.DecidedAt = &now
	verificationCase.DecisionNotes = optional(notes)
	if err := model.Save(r, verificationCase); err != nil {
		return web.Fail(err)
	}

	return web.JSON(verificationCase)
}

func grantMembership(r *web.Request, userID int64, typeIDs ...string) (string, error) {
	var membershipType models.MembershipType
	var err error
	if len(typeIDs) > 0 && typeIDs[0] != "" {
		membershipType, err = model.Query[models.MembershipType]().
			Where("id", "=", typeIDs[0]).
			First(r)
	} else {
		membershipType, err = model.Query[models.MembershipType]().
			Where("is_active", "=", true).
			OrderBy("sort_order").
			First(r)
	}
	if err != nil {
		return "", nil
	}

	exists, err := model.Query[models.Membership]().
		Where("user_id", "=", userID).
		Where("status", "=", string(models.MembershipActive)).
		Exists(r)
	if err != nil {
		return "", err
	}
	if exists {
		return "", nil
	}

	now := date.Now(r)
	memberNumber := "PAAN-" + uuid.New().String()[:8]
	membership := models.Membership{
		UserID:       userID,
		TypeID:       membershipType.ID,
		MemberNumber: &memberNumber,
		Status:       models.MembershipActive,
		StartsAt:     &now,
	}
	if membershipType.DurationMonths != nil && *membershipType.DurationMonths > 0 {
		expires := now.AddDate(0, int(*membershipType.DurationMonths), 0)
		membership.ExpiresAt = &expires
	}
	if err := model.Create(r, &membership); err != nil {
		return "", err
	}

	return membership.ID.String(), nil
}

func isReviewer(r *web.Request) bool {
	return auth.Authorize(r, policies.RequireAnyRole("membership_officer", "super_administrator", "association_president")) == nil
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
