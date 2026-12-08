package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "roles", Run: roles},
	{Name: "content", Run: content},
}

func database(ctx context.Context) error {
	// _, err := factories.User.CreateMany(ctx, 10)

	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}

// roles seeds the system roles from the baseline (section 4.1). It is
// idempotent so dev re-seeds and test SeedOnce runs stay safe; permission
// grants follow the access-control specification separately.
func roles(ctx context.Context) error {
	for _, role := range systemRoles {
		if _, _, err := model.FirstOrCreate[models.Role](ctx,
			db.Values{"name": role.name},
			db.Values{"display_name": role.display, "is_system": true},
		); err != nil {
			return err
		}
	}

	for _, permission := range systemPermissions {
		if _, _, err := model.FirstOrCreate[models.Permission](ctx,
			db.Values{"name": permission.name},
			db.Values{"display_name": permission.display, "group": permission.group},
		); err != nil {
			return err
		}
	}

	for roleName, permissionNames := range rolePermissions {
		roles, err := model.Query[models.Role]().Where("name", "=", roleName).Get(ctx)
		if err != nil {
			return err
		}
		if len(roles) == 0 {
			continue
		}

		for _, permissionName := range permissionNames {
			permissions, err := model.Query[models.Permission]().Where("name", "=", permissionName).Get(ctx)
			if err != nil {
				return err
			}
			if len(permissions) == 0 {
				continue
			}
			if _, err := db.Table("role_permissions").InsertOrIgnore(ctx, db.Values{
				"role_id":       roles[0].ID,
				"permission_id": permissions[0].ID,
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

var systemRoles = []struct{ name, display string }{
	{"platform_owner", "Platform Owner"},
	{"super_administrator", "Super Administrator"},
	{"association_president", "Association President"},
	{"general_secretary", "General Secretary"},
	{"treasurer", "Treasurer"},
	{"membership_officer", "Membership Officer"},
	{"department_coordinator", "Department Coordinator"},
	{"chapter_coordinator", "Chapter Coordinator"},
	{"event_manager", "Event Manager"},
	{"finance_reviewer", "Finance Reviewer"},
	{"finance_approver", "Finance Approver"},
	{"content_editor", "Content Editor"},
	{"community_moderator", "Community Moderator"},
	{"academic_administrator", "Academic Administrator"},
	{"career_administrator", "Career Administrator"},
	{"scholarship_administrator", "Scholarship Administrator"},
	{"content_administrator", "Content Administrator"},
	{"auditor", "Auditor"},
	{"verified_alumni", "Verified Alumni"},
	{"public_visitor", "Public Visitor"},
}

var systemPermissions = []struct{ name, display, group string }{
	{"membership.verify", "Verify alumni membership", "membership"},
	{"membership.manage", "Manage memberships", "membership"},
	{"academic.manage", "Manage academic records", "academic"},
	{"profile.moderate", "Moderate profiles", "community"},
	{"community.moderate", "Moderate community content", "community"},
	{"career.manage", "Manage career programmes", "career"},
	{"events.manage", "Manage events", "events"},
	{"chapters.manage", "Manage chapters", "chapters"},
	{"finance.post", "Record financial entries", "finance"},
	{"finance.approve", "Approve financial entries", "finance"},
	{"content.manage", "Manage website content", "content"},
	{"governance.manage", "Manage association governance", "governance"},
	{"scholarships.manage", "Manage scholarships", "scholarships"},
	{"reports.view", "View reports and analytics", "reports"},
	{"admin.users", "Manage user accounts", "admin"},
	{"notifications.manage", "Manage notification templates", "notifications"},
	{"audit.view", "View audit history", "audit"},
}

var rolePermissions = map[string][]string{
	"platform_owner":            allPermissions(),
	"super_administrator":       allPermissions(),
	"association_president":     allPermissions(),
	"general_secretary":         {"governance.manage", "content.manage", "reports.view", "notifications.manage", "events.manage"},
	"treasurer":                 {"finance.post", "reports.view"},
	"membership_officer":        {"membership.verify", "membership.manage", "academic.manage"},
	"department_coordinator":    {"membership.verify", "reports.view"},
	"chapter_coordinator":       {"chapters.manage", "events.manage", "reports.view"},
	"event_manager":             {"events.manage", "reports.view"},
	"finance_reviewer":          {"finance.post", "reports.view"},
	"finance_approver":          {"finance.approve", "reports.view"},
	"content_editor":            {"content.manage"},
	"content_administrator":     {"content.manage", "notifications.manage"},
	"community_moderator":       {"community.moderate", "profile.moderate"},
	"academic_administrator":    {"academic.manage", "membership.verify"},
	"career_administrator":      {"career.manage", "reports.view"},
	"scholarship_administrator": {"scholarships.manage", "reports.view"},
	"auditor":                   {"reports.view", "audit.view"},
}

func allPermissions() []string {
	names := make([]string, 0, len(systemPermissions))
	for _, permission := range systemPermissions {
		names = append(names, permission.name)
	}
	return names
}
