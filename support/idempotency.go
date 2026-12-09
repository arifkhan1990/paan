package support

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const idempotencyWindow = 24 * time.Hour

// Idempotent wraps a privileged handler so a repeated (user, key) pair is
// answered from the stored response. A different payload under the same key
// is refused; the key never crosses user boundaries
// (05-api/api-conventions.md §4).
func Idempotent(r *web.Request, next func() *web.Response) *web.Response {
	user := models.CurrentUser(r.Context())
	if user == nil {
		return web.Fail(&APIError{
			Status:  http.StatusUnauthorized,
			Code:    "UNAUTHENTICATED",
			Message: "Sign in to use an idempotency key.",
		})
	}

	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		return web.Fail(&APIError{
			Status:  http.StatusUnprocessableEntity,
			Code:    "VALIDATION_FAILED",
			Message: "This operation requires an Idempotency-Key header.",
			Details: map[string]any{
				"errors": map[string]any{"idempotency_key": []string{"The idempotency key field is required."}},
			},
		})
	}

	hash, err := requestHash(r)
	if err != nil {
		return web.Fail(err)
	}

	stored, err := model.Query[models.IdempotencyKey]().
		Where("user_id", "=", user.ID).
		Where("request_key", "=", key).
		Where("created_at", ">", time.Now().UTC().Add(-idempotencyWindow)).
		First(r)
	if err == nil {
		if stored.RequestHash != hash {
			return web.Fail(&APIError{
				Status:  http.StatusConflict,
				Code:    "IDEMPOTENCY_KEY_REUSED",
				Message: "This idempotency key was used for a different request.",
			})
		}
		if len(stored.ResponseBody) == 0 {
			return web.JSON(map[string]any{})
		}

		return web.JSON(json.RawMessage(stored.ResponseBody)).WithStatus(stored.ResponseStatus)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	res := next()
	if res == nil || len(res.Body) == 0 || res.Status >= 500 {
		return res
	}

	record := models.IdempotencyKey{
		UserID:         user.ID,
		RequestKey:     key,
		RequestHash:    hash,
		ResponseStatus: res.Status,
		ResponseBody:   string(res.Body),
		CreatedAt:      time.Now().UTC(),
	}
	if err := model.Create(r, &record); err != nil {
		return web.Fail(err)
	}

	return res
}

func requestHash(r *web.Request) (string, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return "", err
	}
	if err := r.ParseInput(); err != nil {
		return "", err
	}

	sum := sha256.Sum256([]byte(r.Method + " " + r.URL.Path + "|" + string(body)))

	return hex.EncodeToString(sum[:]), nil
}
