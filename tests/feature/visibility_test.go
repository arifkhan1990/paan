package feature_test

import (
	"testing"

	"app/models"
	"app/support/visibility"
)

// The four visibility levels form a strict ladder; private data is visible
// only to the owner (ADR-008).
func TestVisibilityAllowsOnlyTheIntendedViewers(t *testing.T) {
	owner := visibility.Viewer{Own: true}
	member := visibility.Viewer{Member: true}
	connection := visibility.Viewer{Member: true, Connected: true}
	public := visibility.Viewer{}

	levels := []models.Visibility{
		models.VisibilityPublic,
		models.VisibilityVerifiedMembers,
		models.VisibilityConnections,
		models.VisibilityPrivate,
	}
	viewers := []struct {
		name    string
		viewer  visibility.Viewer
		allowed []bool
	}{
		{"public", public, []bool{true, false, false, false}},
		{"member", member, []bool{true, true, false, false}},
		{"connection", connection, []bool{true, true, true, false}},
		{"owner", owner, []bool{true, true, true, true}},
	}

	for _, v := range viewers {
		for i, level := range levels {
			if got := visibility.Allows(level, v.viewer); got != v.allowed[i] {
				t.Errorf("%s at %s = %v, want %v", v.name, level, got, v.allowed[i])
			}
		}
	}
}

// Field-level settings override the profile default and hidden fields never
// appear in the projection at all.
func TestVisibilityProjectionDropsHiddenFields(t *testing.T) {
	headline := "Principal engineer"
	city := "Dhaka"
	profile := models.AlumniProfile{
		Headline:   &headline,
		City:       &city,
		User:       &models.User{Name: "Nusrat Jahan"},
		Visibility: models.VisibilityPublic,
	}
	settings := map[string]models.Visibility{"headline": models.VisibilityPrivate}

	payload := visibility.Apply(visibility.Viewer{}, &profile, settings)
	if _, ok := payload["headline"]; ok {
		t.Fatal("private headline leaked into the public projection")
	}
	if payload["city"] != city {
		t.Fatalf("public city missing: %v", payload)
	}
	if payload["name"] != "Nusrat Jahan" {
		t.Fatalf("public name missing: %v", payload)
	}

	owner := visibility.Apply(visibility.Viewer{Own: true}, &profile, settings)
	if owner["headline"] != headline || owner["own"] != true {
		t.Fatalf("owner projection misses private fields: %v", owner)
	}
}
