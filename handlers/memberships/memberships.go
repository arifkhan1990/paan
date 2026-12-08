// Package memberships implements membership types, membership records,
// approvals, renewals, suspension and reinstatement, digital cards, and
// history (PA-05).
package memberships

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"uuid"

	"app/models"
	"app/policies"
)

type TypeRequest struct {
	Name           string `json:"name"`
	Code           string `json:"code" transform:"lowercase"`
	Description    string `json:"description"`
	DurationMonths *int64 `json:"duration_months"`
	IsActive       *bool  `json:"is_active"`
}

func (f *TypeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Code, rule.Required, rule.Max(50)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func Types(r *web.Request) *web.Response {
	types, err := model.Query[models.MembershipType]().OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(types)
}

func StoreType(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TypeRequest]()
	if err != nil {
		return web.Fail(err)
	}
	membershipType := models.MembershipType{
		Name:           form.Name,
		Code:           form.Code,
		Description:    optional(form.Description),
		DurationMonths: form.DurationMonths,
		IsActive:       true,
	}
	if form.IsActive != nil {
		membershipType.IsActive = *form.IsActive
	}
	if err := model.Create(r, &membershipType); err != nil {
		return web.Fail(err)
	}

	return web.Created(membershipType)
}

func UpdateType(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membershipType, err := model.FromRoute[models.MembershipType](r, "type")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TypeRequest]()
	if err != nil {
		return web.Fail(err)
	}
	membershipType.Name = form.Name
	membershipType.Code = form.Code
	membershipType.Description = optional(form.Description)
	membershipType.DurationMonths = form.DurationMonths
	if form.IsActive != nil {
		membershipType.IsActive = *form.IsActive
	}
	if err := model.Save(r, &membershipType); err != nil {
		return web.Fail(err)
	}

	return web.JSON(membershipType)
}

func DestroyType(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membershipType, err := model.FromRoute[models.MembershipType](r, "type")
	if err != nil {
		return web.Fail(err)
	}
	membershipType.IsActive = false
	if err := model.Save(r, &membershipType); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type StoreRequest struct {
	UserID int64  `json:"user_id"`
	TypeID string `json:"type_id"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.TypeID, rule.Required, rule.UUID),
	)
}

func Index(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	list, err := model.Query[models.Membership]().
		With("user", "type").
		OrderByDesc("created_at").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func Store(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	verified, err := model.Query[models.User]().
		Where("id", "=", form.UserID).
		WhereNotNull("email_verified_at").
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !verified {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("A verified alumnus is required.")})
	}

	existing, err := model.Query[models.Membership]().
		Where("user_id", "=", form.UserID).
		Where("status", "=", string(models.MembershipActive)).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if existing {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This alumnus already has an active membership.")})
	}

	typeID := uuid.MustParse(form.TypeID)
	membershipType, err := model.Query[models.MembershipType]().Where("id", "=", typeID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	membership := models.Membership{
		UserID:       form.UserID,
		TypeID:       typeID,
		MemberNumber: ptr("PAAN-" + uuid.New().String()[:8]),
		Status:       models.MembershipActive,
		StartsAt:     &now,
	}
	if membershipType.DurationMonths != nil && *membershipType.DurationMonths > 0 {
		expires := now.AddDate(0, int(*membershipType.DurationMonths), 0)
		membership.ExpiresAt = &expires
	}

	if err := model.Create(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "created", nil, string(membership.Status))

	return web.Created(membership)
}

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	membership, err := model.Query[models.Membership]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		First(r)
	if err != nil {
		return web.JSON(map[string]any{"membership": nil, "card": nil})
	}

	card, _ := model.Query[models.MembershipCard]().
		Where("membership_id", "=", membership.ID).
		OrderByDesc("created_at").
		First(r)

	return web.JSON(map[string]any{"membership": membership, "card": card})
}

func Show(r *web.Request) *web.Response {
	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewMembership(&membership)); err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Membership]().
		Where("id", "=", membership.ID).
		With("user", "type").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func Update(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.TypeID != "" {
		membership.TypeID = uuid.MustParse(form.TypeID)
	}
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}

	return web.JSON(membership)
}

func Approve(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.Status == models.MembershipActive {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("This membership is already active.")})
	}

	now := date.Now(r)
	previous := string(membership.Status)
	membership.Status = models.MembershipActive
	membership.StartsAt = &now
	membership.SuspendedAt = nil
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "approved", &previous, string(membership.Status))

	return web.JSON(membership)
}

type RenewRequest struct {
	Months *int64 `json:"months"`
}

func Renew(r *web.Request) *web.Response {
	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageMembership(&membership)); err != nil {
		return web.Fail(err)
	}
	if membership.Status == models.MembershipCancelled {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("A cancelled membership cannot be renewed.")})
	}

	form, err := r.Validate[RenewRequest]()
	if err != nil {
		return web.Fail(err)
	}

	months := int64(12)
	if form.Months != nil && *form.Months > 0 {
		months = *form.Months
	}

	now := date.Now(r)
	base := now
	if membership.ExpiresAt != nil && membership.ExpiresAt.After(now) {
		base = *membership.ExpiresAt
	}
	expires := base.AddDate(0, int(months), 0)
	previous := string(membership.Status)
	membership.Status = models.MembershipActive
	membership.ExpiresAt = &expires
	if membership.StartsAt == nil {
		membership.StartsAt = &now
	}
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "renewed", &previous, string(membership.Status))

	return web.JSON(membership)
}

type ReasonRequest struct {
	Reason string `json:"reason"`
}

func (f *ReasonRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(2000)),
	)
}

func Suspend(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.Status != models.MembershipActive {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only an active membership can be suspended.")})
	}

	form, err := r.Validate[ReasonRequest]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	membership.Status = models.MembershipSuspended
	membership.SuspendedAt = &now
	membership.SuspensionReason = &form.Reason
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "suspended", ptr(string(models.MembershipActive)), string(membership.Status))

	return web.JSON(membership)
}

func Reinstate(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.Status != models.MembershipSuspended {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a suspended membership can be reinstated.")})
	}

	membership.Status = models.MembershipActive
	membership.SuspendedAt = nil
	membership.SuspensionReason = nil
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "reinstated", ptr(string(models.MembershipSuspended)), string(membership.Status))

	return web.JSON(membership)
}

func Resign(r *web.Request) *web.Response {
	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageMembership(&membership)); err != nil {
		return web.Fail(err)
	}

	previous := string(membership.Status)
	membership.Status = models.MembershipCancelled
	if err := model.Save(r, &membership); err != nil {
		return web.Fail(err)
	}
	recordHistory(r, &membership, "resigned", &previous, string(membership.Status))

	return web.JSON(membership)
}

func Card(r *web.Request) *web.Response {
	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewMembership(&membership)); err != nil {
		return web.Fail(err)
	}

	card, err := model.Query[models.MembershipCard]().
		Where("membership_id", "=", membership.ID).
		OrderByDesc("created_at").
		First(r)
	if err != nil {
		return web.JSON(map[string]any{"card": nil})
	}

	return web.JSON(card)
}

func IssueCard(r *web.Request) *web.Response {
	if err := requireOfficer(r); err != nil {
		return web.Fail(err)
	}

	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if membership.Status != models.MembershipActive {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only an active membership can receive a card.")})
	}

	now := date.Now(r)
	card := models.MembershipCard{
		MembershipID: membership.ID,
		CardNumber:   "PAAN-CARD-" + uuid.New().String()[:10],
		Status:       models.MembershipCardActive,
		IssuedAt:     &now,
		ExpiresAt:    membership.ExpiresAt,
	}
	if err := model.Create(r, &card); err != nil {
		return web.Fail(err)
	}

	return web.Created(card)
}

func History(r *web.Request) *web.Response {
	membership, err := model.FromRoute[models.Membership](r, "membership")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewMembership(&membership)); err != nil {
		return web.Fail(err)
	}

	history, err := model.Query[models.MembershipHistory]().
		Where("membership_id", "=", membership.ID).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(history)
}

func recordHistory(r *web.Request, membership *models.Membership, action string, from *string, to string) {
	user := models.CurrentUser(r.Context())
	entry := models.MembershipHistory{
		MembershipID: membership.ID,
		ActorID:      &user.ID,
		Action:       action,
		FromStatus:   from,
		ToStatus:     &to,
	}
	_ = model.Create(r, &entry)
}

func requireOfficer(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("membership_officer", "super_administrator", "association_president"))
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}

func ptr[T any](value T) *T {
	return &value
}
