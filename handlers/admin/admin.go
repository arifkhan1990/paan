// Package admin implements platform administration: user accounts, roles and
// permissions, system settings, audit history, and security events (PA-23,
// RBAC specification).
package admin

import (
	"bytes"
	"encoding/csv"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

type UserFilters struct {
	Q string `json:"q"`
}

type InquiryFilters struct {
	Status string `json:"status"`
}

func ContactInquiries(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[InquiryFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.ContactInquiry]().OrderByDesc("created_at")
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}

	inquiries, err := query.Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(inquiries)
}

type InquiryStatusRequest struct {
	Status string `json:"status"`
}

func (f *InquiryStatusRequest) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("new", "read", "closed")))
}

func UpdateContactInquiry(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[InquiryStatusRequest]()
	if err != nil {
		return web.Fail(err)
	}
	inquiry, err := model.FromRoute[models.ContactInquiry](r, "inquiry")
	if err != nil {
		return web.Fail(err)
	}

	inquiry.Status = form.Status
	if err := model.Save(r, &inquiry); err != nil {
		return web.Fail(err)
	}

	return web.JSON(inquiry)
}

func Users(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[UserFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]().OrderByDesc("created_at")
	if filters.Q != "" {
		like := "%" + strings.TrimSpace(filters.Q) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false)
		})
	}

	users, err := query.Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(users)
}

func ShowUser(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := model.Query[models.RoleAssignment]().
		Where("user_id", "=", user.ID).
		With("role").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"user": user, "roles": assignments})
}

// AdminUserRequest is the contract payload for inviting or updating an
// account (openapi adminUserStore/adminUserUpdate). The users table has no
// phone or status column: suspended and deactivated both disable sign-in
// through suspended_at, and phone is accepted for contract compatibility.
type AdminUserRequest struct {
	Name           string  `json:"name"`
	Email          string  `json:"email" transform:"lowercase"`
	Phone          *string `json:"phone"`
	Status         string  `json:"status"`
	SendInvitation bool    `json:"send_invitation"`
}

func (f *AdminUserRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.Status, rule.In("invited", "active", "suspended", "deactivated")),
	)
}

type AdminUserUpdateRequest struct {
	Name           string  `json:"name"`
	Email          string  `json:"email" transform:"lowercase"`
	Phone          *string `json:"phone"`
	Status         string  `json:"status"`
	SendInvitation bool    `json:"send_invitation"`
}

func (f *AdminUserUpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.Email, rule.Email, rule.Max(254)),
		rule.Field(&f.Status, rule.In("invited", "active", "suspended", "deactivated")),
	)
}

func StoreUser(r *web.Request) *web.Response {
	if err := requireSuperAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AdminUserRequest]()
	if err != nil {
		return web.Fail(err)
	}

	count, err := db.Table("users").Where("email", "=", form.Email).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count > 0 {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("An account with this email already exists.")})
	}

	// An invited account has no chosen password yet; the random secret is
	// hashed and discarded, so sign-in happens through the invite/reset flow.
	hashed, err := hash.Make(r, uuid.New().String())
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if form.Status == "suspended" || form.Status == "deactivated" {
		now := date.Now(r)
		user.SuspendedAt = &now
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	audit(r, "user.created", "user", strconv.FormatInt(user.ID, 10), map[string]any{"email": user.Email})

	return web.Created(user)
}

func UpdateUser(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AdminUserUpdateRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Status == "suspended" && user.ID == models.CurrentUser(r.Context()).ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot suspend your own account.")})
	}
	if form.Email != "" && form.Email != user.Email {
		taken, err := model.Query[models.User]().
			Where("email", "=", form.Email).
			Where("id", "!=", user.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("An account with this email already exists.")})
		}
		user.Email = form.Email
	}
	if form.Name != "" {
		user.Name = form.Name
	}
	switch form.Status {
	case "suspended", "deactivated":
		now := date.Now(r)
		user.SuspendedAt = &now
	case "active":
		user.SuspendedAt = nil
	}
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	audit(r, "user.updated", "user", strconv.FormatInt(user.ID, 10), map[string]any{"email": user.Email})

	return web.JSON(user)
}

func UserRoles(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	assignments, err := model.Query[models.RoleAssignment]().
		Where("user_id", "=", user.ID).
		With("role").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(assignments)
}

type RoleAssignmentRequest struct {
	RoleID       string `json:"role_id"`
	ScopeType    string `json:"scope_type"`
	DepartmentID string `json:"department_id"`
	ExpiresAt    string `json:"expires_at"`
}

func (f *RoleAssignmentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RoleID, rule.Required, rule.UUID),
		rule.Field(&f.ScopeType, rule.In("global", "department")),
	)
}

func StoreUserRole(r *web.Request) *web.Response {
	if err := requireSuperAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleAssignmentRequest]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r.Context())
	scope := models.ScopeGlobal
	if form.ScopeType == "department" {
		scope = models.ScopeDepartment
	}
	assignment := models.RoleAssignment{
		UserID:    user.ID,
		RoleID:    parseUUID(form.RoleID),
		ScopeType: scope,
		GrantedBy: &actor.ID,
	}
	if form.DepartmentID != "" {
		id := parseUUID(form.DepartmentID)
		assignment.DepartmentID = &id
	}
	if expires, err := time.Parse(time.RFC3339, form.ExpiresAt); err == nil {
		assignment.ExpiresAt = &expires
	}

	if err := model.Create(r, &assignment); err != nil {
		return web.Fail(err)
	}

	audit(r, "role.assigned", "user", user.ID, map[string]any{"role_id": form.RoleID})

	return web.Created(assignment)
}

func SuspendUser(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r.Context()).ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot suspend your own account.")})
	}

	now := date.Now(r)
	user.SuspendedAt = &now
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	audit(r, "user.suspended", "user", user.ID, map[string]any{"suspended_at": now})

	return web.JSON(user)
}

func ReinstateUser(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	user.SuspendedAt = nil
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	audit(r, "user.reinstated", "user", user.ID, nil)

	return web.JSON(user)
}

func Roles(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(roles)
}

func ShowRole(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := db.Table("role_permissions").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		Where("role_permissions.role_id", "=", role.ID).
		OrderBy("permissions.name").
		Pluck[string](r, "permissions.name")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"role": role, "permissions": permissions})
}

type RoleRequest struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func (f *RoleRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.DisplayName, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

func StoreRole(r *web.Request) *web.Response {
	if err := requireSuperAdmin(r); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleRequest]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name, DisplayName: form.DisplayName, Description: optional(form.Description)}
	if err := model.Create(r, &role); err != nil {
		return web.Fail(err)
	}
	if err := syncPermissions(r, role.ID, form.Permissions); err != nil {
		return web.Fail(err)
	}

	audit(r, "role.created", "role", role.ID, map[string]any{"name": role.Name})

	return web.Created(role)
}

func UpdateRole(r *web.Request) *web.Response {
	if err := requireSuperAdmin(r); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if role.IsSystem && role.Name != form.Name {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("A system role cannot be renamed.")})
	}
	role.Name = form.Name
	role.DisplayName = form.DisplayName
	role.Description = optional(form.Description)
	if err := model.Save(r, &role); err != nil {
		return web.Fail(err)
	}
	if err := syncPermissions(r, role.ID, form.Permissions); err != nil {
		return web.Fail(err)
	}

	audit(r, "role.updated", "role", role.ID, map[string]any{"name": role.Name})

	return web.JSON(role)
}

func Permissions(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	permissions, err := model.Query[models.Permission]().OrderBy("group").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(permissions)
}

func Settings(r *web.Request) *web.Response {
	if err := requireAdmin(r); err != nil {
		return web.Fail(err)
	}

	settings, err := model.Query[models.SystemSetting]().OrderBy("key").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}

type SettingRequest struct {
	Value map[string]any `json:"value"`
}

func (f *SettingRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Value, rule.Required),
	)
}

func UpdateSetting(r *web.Request) *web.Response {
	if err := requireSuperAdmin(r); err != nil {
		return web.Fail(err)
	}

	key := r.PathValue("key")
	if key == "" {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("A setting key is required.")})
	}

	form, err := r.Validate[SettingRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	value := db.NewJSON(form.Value)
	setting, _, err := model.FirstOrCreate[models.SystemSetting](r,
		db.Values{"key": key},
		db.Values{"value": value, "updated_by": user.ID},
	)
	if err != nil {
		return web.Fail(err)
	}
	setting.Value = value
	setting.UpdatedBy = &user.ID
	if err := model.Save(r, &setting); err != nil {
		return web.Fail(err)
	}

	audit(r, "settings.updated", "setting", setting.ID, map[string]any{"key": key})

	return web.JSON(setting)
}

type AuditFilters struct {
	EntityType string `json:"entity_type"`
	Action     string `json:"action"`
	Actor      string `json:"actor"`
	From       string `json:"from"`
	To         string `json:"to"`
}

func AuditLogs(r *web.Request) *web.Response {
	if err := requireAuditor(r); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[AuditFilters]()
	if err != nil {
		return web.Fail(err)
	}

	query, err := auditLogQuery(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	logs, err := query.Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(logs)
}

func ExportAuditLogs(r *web.Request) *web.Response {
	if err := requireAuditor(r); err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[AuditFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query, err := auditLogQuery(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	logs, err := query.Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{"id", "created_at", "actor_id", "actor_name", "actor_email", "action", "entity_type", "entity_id", "ip_address"}); err != nil {
		return web.Fail(err)
	}
	for _, entry := range logs {
		actorID, actorName, actorEmail := "", "", ""
		if entry.Actor != nil {
			actorID = strconv.FormatInt(entry.Actor.ID, 10)
			actorName = entry.Actor.Name
			actorEmail = entry.Actor.Email
		}
		entityID, ip := "", ""
		if entry.EntityID != nil {
			entityID = *entry.EntityID
		}
		if entry.IPAddress != nil {
			ip = *entry.IPAddress
		}
		if err := writer.Write([]string{
			entry.ID.String(),
			entry.CreatedAt.Format(time.RFC3339),
			actorID,
			actorName,
			actorEmail,
			entry.Action,
			entry.EntityType,
			entityID,
			ip,
		}); err != nil {
			return web.Fail(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return web.Fail(err)
	}

	filename := "audit-log-" + date.Now(r).Format("20060102-150405") + ".csv"
	return web.Text(buffer.String()).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="`+filename+`"`)
}

func auditLogQuery(r *web.Request, filters AuditFilters) (*model.Builder[models.AuditLog], error) {
	query := model.Query[models.AuditLog]().With("actor").OrderByDesc("created_at")
	if filters.EntityType != "" {
		query = query.Where("entity_type", "=", filters.EntityType)
	}
	if filters.Action != "" {
		query = query.Where("action", "=", filters.Action)
	}
	query, err := FilterAuditActor(r, query, filters.Actor)
	if err != nil {
		return nil, err
	}
	if from, err := time.Parse("2006-01-02", filters.From); err == nil {
		query = query.Where("created_at", ">=", from)
	}
	if to, err := time.Parse("2006-01-02", filters.To); err == nil {
		query = query.Where("created_at", "<", to.AddDate(0, 0, 1))
	}

	return query, nil
}

func ShowAuditLog(r *web.Request) *web.Response {
	if err := requireAuditor(r); err != nil {
		return web.Fail(err)
	}

	entry, err := model.FromRoute[models.AuditLog](r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(entry)
}

func SecurityEvents(r *web.Request) *web.Response {
	if err := requireAuditor(r); err != nil {
		return web.Fail(err)
	}

	events, err := model.Query[models.UserSecurityEvent]().
		OrderByDesc("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(events)
}

func syncPermissions(r *web.Request, roleID uuid.UUID, names []string) error {
	if names == nil {
		return nil
	}

	if _, err := db.Table("role_permissions").Where("role_id", "=", roleID).Delete(r); err != nil {
		return err
	}
	for _, name := range names {
		permissions, err := model.Query[models.Permission]().Where("name", "=", name).Get(r)
		if err != nil {
			return err
		}
		if len(permissions) == 0 {
			continue
		}
		if _, err := db.Table("role_permissions").InsertOrIgnore(r, db.Values{
			"role_id":       roleID,
			"permission_id": permissions[0].ID,
		}); err != nil {
			return err
		}
	}

	return nil
}

func audit(r *web.Request, action, entityType string, entityID any, after map[string]any) {
	user := models.CurrentUser(r.Context())
	ip := r.IP()
	entry := models.AuditLog{
		ActorID:    &user.ID,
		Action:     action,
		EntityType: entityType,
		IPAddress:  &ip,
	}
	if entityID != nil {
		id := strings.TrimSpace(strings.ReplaceAll(strings.TrimSpace(toText(entityID)), "\"", ""))
		entry.EntityID = &id
	}
	if after != nil {
		value := db.NewJSON(after)
		entry.After = &value
	}
	_ = model.Create(r, &entry)
}

func toText(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case uuid.UUID:
		return typed.String()
	default:
		return ""
	}
}

// FilterAuditActor accepts a numeric user id or a name/email fragment, so an
// administrator can find an actor without knowing their id first.
func FilterAuditActor(r *web.Request, query *model.Builder[models.AuditLog], actor string) (*model.Builder[models.AuditLog], error) {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return query, nil
	}
	if id, err := strconv.ParseInt(actor, 10, 64); err == nil {
		return query.Where("actor_id", "=", id), nil
	}

	like := "%" + actor + "%"
	users, err := model.Query[models.User]().
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", like, false).OrWhereLike("email", like, false)
		}).
		Limit(25).
		Get(r)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	if len(ids) == 0 {
		return query.Where("actor_id", "=", int64(-1)), nil
	}

	return query.WhereIn("actor_id", ids), nil
}

func requireAdmin(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("super_administrator", "platform_owner", "association_president", "general_secretary"))
}

func requireSuperAdmin(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("super_administrator", "platform_owner"))
}

func requireAuditor(r *web.Request) error {
	return auth.Authorize(r, policies.RequireAnyRole("auditor", "super_administrator", "platform_owner", "association_president"))
}

func parseUUID(value string) uuid.UUID {
	parsed, _ := uuid.Parse(value)
	return parsed
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
