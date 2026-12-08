package middleware

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// errRollback aborts the request transaction without turning the handler's
// response into a server error.
var errRollback = errors.New("request rollback")

// Audited runs every mutating API request in one transaction and appends an
// audit row in that same transaction. A failed or refused mutation rolls back;
// a 403 is recorded as a refusal after the rollback (PA-24-001/006).
type Audited struct{}

func (Audited) Handle(r *web.Request, next web.Next) *web.Response {
	if !mutating(r.Method) {
		return next(r)
	}

	action, entityType, entityID := auditTarget(r)
	var res *web.Response

	err := db.Transaction(r, func(ctx context.Context) error {
		txr := r.WithContext(ctx)
		res = next(txr)

		if responseStatus(res) >= 400 {
			return errRollback
		}

		return record(txr, action, entityType, entityID, map[string]any{
			"method": r.Method,
			"path":   r.URL.Path,
			"status": responseStatus(res),
		})
	})

	if err != nil && !errors.Is(err, errRollback) {
		return web.Fail(err)
	}

	if responseStatus(res) == 403 {
		// A refusal changes nothing, so it is written outside the rolled-back
		// transaction and never blocks the original response.
		_ = record(r, action+".refused", entityType, entityID, map[string]any{
			"method": r.Method,
			"path":   r.URL.Path,
		})
	}

	return res
}

func record(r *web.Request, action, entityType, entityID string, after map[string]any) error {
	user := models.CurrentUser(r.Context())
	entry := models.AuditLog{
		Action:     truncate(action, 100),
		EntityType: truncate(entityType, 100),
		After:      jsonValue(after),
	}
	if user != nil {
		entry.ActorID = &user.ID
	}
	if entityID != "" {
		entry.EntityID = &entityID
	}
	if ip := r.IP(); ip != "" {
		entry.IPAddress = &ip
	}

	return model.Create(r, &entry)
}

func jsonValue(value map[string]any) *db.JSON[map[string]any] {
	if len(value) == 0 {
		return nil
	}
	encoded := db.NewJSON(value)

	return &encoded
}

func auditTarget(r *web.Request) (action, entityType, entityID string) {
	uri := strings.TrimPrefix(r.Route().URI, "/api/v1/")
	parts := strings.Split(strings.Trim(uri, "/"), "/")

	static := make([]string, 0, len(parts))
	paramName := ""
	for _, part := range parts {
		if strings.HasPrefix(part, "{") {
			name := strings.Trim(part, "{}")
			name = strings.SplitN(name, ":", 2)[0]
			if paramName == "" {
				paramName = name
				entityID = r.PathValue(name)
			}
			continue
		}
		if part != "" {
			static = append(static, part)
		}
	}

	if paramName != "" {
		entityType = singular(paramName)
	} else if len(static) > 0 {
		entityType = singular(static[len(static)-1])
	}

	action = strings.Join(static, ".")
	if len(parts) == 0 || strings.HasPrefix(parts[len(parts)-1], "{") {
		action = strings.TrimSuffix(action+"."+verb(r.Method), ".")
	}
	if action == "" {
		action = verb(r.Method)
	}

	return action, entityType, entityID
}

func mutating(method string) bool {
	switch method {
	case "POST", "PUT", "PATCH", "DELETE":
		return true
	}

	return false
}

func responseStatus(res *web.Response) int {
	if res == nil || res.Status == 0 {
		return 200
	}

	return res.Status
}

func verb(method string) string {
	switch method {
	case "POST":
		return "created"
	case "PUT", "PATCH":
		return "updated"
	case "DELETE":
		return "deleted"
	}

	return strings.ToLower(method)
}

func singular(value string) string {
	switch {
	case strings.HasSuffix(value, "ies"):
		return strings.TrimSuffix(value, "ies") + "y"
	case strings.HasSuffix(value, "sses"), strings.HasSuffix(value, "shes"), strings.HasSuffix(value, "ches"):
		return strings.TrimSuffix(value, "es")
	case strings.HasSuffix(value, "s"):
		return strings.TrimSuffix(value, "s")
	}

	return value
}

func truncate(value string, length int) string {
	if len(value) <= length {
		return value
	}

	return value[:length]
}
