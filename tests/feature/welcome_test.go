package feature_test

import (
	"testing"

	"app/tests"
)

// The public homepage is the association's front door, not the framework
// starter page; it renders the PAAN identity and public statistics (PA-01).
func TestThePublicHomepageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Public/Home").
		AssertProp("name", "PAAN")
}
