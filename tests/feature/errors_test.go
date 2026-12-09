package feature_test

import (
	"testing"

	"app/tests"
)

// Every JSON failure uses the frozen ErrorEnvelope: clients branch on code,
// never on the human-readable message (05-api/api-conventions.md §3).
func TestApiErrorsUseTheContractEnvelope(t *testing.T) {
	client := tests.New(t)

	cases := []struct {
		name   string
		status int
		code   string
		call   func() map[string]any
	}{
		{
			name: "unauthenticated", status: 401, code: "UNAUTHENTICATED",
			call: func() map[string]any {
				return client.GetJSON("/api/v1/auth/session").AssertUnauthorized().JSON[map[string]any]()
			},
		},
		{
			name: "validation", status: 422, code: "VALIDATION_FAILED",
			call: func() map[string]any {
				return client.PostJSON("/api/v1/auth/login", map[string]any{}).AssertStatus(422).JSON[map[string]any]()
			},
		},
		{
			name: "not found", status: 404, code: "NOT_FOUND",
			call: func() map[string]any {
				return client.GetJSON("/api/v1/no-such-route").AssertNotFound().JSON[map[string]any]()
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.call()
			envelope, ok := body["error"].(map[string]any)
			if !ok {
				t.Fatalf("missing error envelope: %v", body)
			}
			if envelope["code"] != tc.code {
				t.Errorf("code = %v, want %s", envelope["code"], tc.code)
			}
			if envelope["request_id"] == "" || envelope["request_id"] == nil {
				t.Error("envelope misses request_id")
			}
			if envelope["message"] == "" || envelope["message"] == nil {
				t.Error("envelope misses message")
			}
			if envelope["details"] == nil {
				t.Error("envelope misses details")
			}
		})
	}
}

func TestValidationErrorsListFieldMessages(t *testing.T) {
	client := tests.New(t)

	body := client.PostJSON("/api/v1/auth/login", map[string]any{}).
		AssertStatus(422).JSON[map[string]any]()
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if details["errors"] == nil {
		t.Fatalf("validation details miss field errors: %v", details)
	}
}
