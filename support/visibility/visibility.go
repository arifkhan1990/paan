// Package visibility is the single field-level projection boundary for
// personal data (ADR-008). Every directory, profile, export, and search payload
// uses it so public and member views cannot disagree about what is disclosed.
package visibility

import (
	"context"

	"go.laravel.com/model"
	"uuid"

	"app/models"
)

type Viewer struct {
	UserID    int64
	Member    bool
	Connected bool
	Own       bool
}

func ViewerFor(user *models.User, profile *models.AlumniProfile) Viewer {
	viewer := Viewer{}
	if user != nil {
		viewer.UserID = user.ID
		viewer.Member = user.EmailVerifiedAt != nil
		viewer.Own = profile != nil && profile.UserID == user.ID
	}

	return viewer
}

// Allows reports whether a viewer may see a field at the given level.
func Allows(level models.Visibility, viewer Viewer) bool {
	switch level {
	case models.VisibilityPublic:
		return true
	case models.VisibilityVerifiedMembers:
		return viewer.Member || viewer.Own
	case models.VisibilityConnections:
		return viewer.Connected || viewer.Own
	case models.VisibilityPrivate:
		return viewer.Own
	default:
		return false
	}
}

// SettingsFor loads the per-field overrides stored for a profile.
func SettingsFor(ctx context.Context, profileID uuid.UUID) (map[string]models.Visibility, error) {
	rows, err := model.Query[models.ProfileVisibilitySetting]().Where("profile_id", "=", profileID).Get(ctx)
	if err != nil {
		return nil, err
	}

	settings := make(map[string]models.Visibility, len(rows))
	for _, row := range rows {
		settings[row.Field] = row.Visibility
	}

	return settings, nil
}

func levelFor(field string, settings map[string]models.Visibility, fallback models.Visibility) models.Visibility {
	if level, ok := settings[field]; ok {
		return level
	}

	return fallback
}

// Apply returns an allow-listed payload: a field whose level is not visible to
// this viewer is omitted entirely, never blanked with a placeholder.
func Apply(viewer Viewer, profile *models.AlumniProfile, settings map[string]models.Visibility) map[string]any {
	payload := map[string]any{"id": profile.ID}
	fields := []struct {
		name  string
		value *string
	}{
		{"headline", profile.Headline},
		{"bio", profile.Bio},
		{"photo_path", profile.PhotoPath},
		{"country", profile.Country},
		{"city", profile.City},
		{"industry", profile.Industry},
		{"current_company", profile.CurrentCompany},
		{"job_title", profile.JobTitle},
		{"expertise", profile.Expertise},
	}
	for _, field := range fields {
		if !Allows(levelFor(field.name, settings, profile.Visibility), viewer) {
			continue
		}
		if field.value != nil {
			payload[field.name] = *field.value
		}
	}

	payload["is_directory_visible"] = profile.IsDirectoryVisible
	payload["featured"] = profile.Featured
	if profile.User != nil && Allows(levelFor("name", settings, models.VisibilityPublic), viewer) {
		payload["name"] = profile.User.Name
	}
	if viewer.Own {
		payload["own"] = true
	}
	for _, section := range []struct {
		name  string
		value any
	}{
		{"employments", profile.Employments},
		{"educations", profile.Educations},
		{"skills", profile.Skills},
		{"links", profile.Links},
	} {
		if Allows(levelFor(section.name, settings, profile.Visibility), viewer) && section.value != nil {
			payload[section.name] = section.value
		}
	}

	return payload
}
