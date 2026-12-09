package support

import (
	"errors"
	"net/http"

	"go.laravel.com/web"
)

// APIError lets application code choose the contract's error code and machine
// readable details while still letting the central renderer set the envelope.
// Handlers return it through web.Fail like any other error.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
	Cause   error
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}

	return http.StatusText(e.Status)
}

func (e *APIError) Unwrap() error { return e.Cause }

func (e *APIError) StatusCode() int { return e.Status }

// RenderError is installed once in bootstrap.Options().Errors.Render so every
// JSON error uses the frozen ErrorEnvelope (05-api/api-conventions.md §3).
// Browser requests keep Laravel's default HTML/redirect rendering.
func RenderError(r *web.Request, err error) *web.Response {
	if err == nil || !r.ExpectsJSON() {
		return nil
	}

	status := web.StatusOf(err)
	if status < 400 {
		status = http.StatusInternalServerError
	}

	code := codeForStatus(status)
	message := safeMessage(err, status)
	details := map[string]any{}

	var api *APIError
	if errors.As(err, &api) {
		if api.Code != "" {
			code = api.Code
		}
		if api.Message != "" {
			message = api.Message
		}
		if api.Details != nil {
			details = api.Details
		}
	}

	var input *web.InputError
	if errors.As(err, &input) {
		details["errors"] = input.Fields
	}

	return web.JSON(map[string]any{
		"error": map[string]any{
			"code":       code,
			"message":    message,
			"request_id": r.ID(),
			"details":    details,
		},
	}).WithStatus(status)
}

func codeForStatus(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return "UNAUTHENTICATED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusMethodNotAllowed:
		return "METHOD_NOT_ALLOWED"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusUnprocessableEntity, http.StatusBadRequest:
		return "VALIDATION_FAILED"
	case http.StatusTooManyRequests:
		return "RATE_LIMITED"
	case http.StatusServiceUnavailable:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_ERROR"
	}
}

func safeMessage(err error, status int) string {
	if status >= 500 {
		return http.StatusText(status)
	}

	var public *web.Error
	if errors.As(err, &public) && public.Message != "" {
		return public.Message
	}

	return err.Error()
}
