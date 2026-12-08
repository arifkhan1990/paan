// Package connections implements member-to-member connection requests,
// accept/decline flows, suggestions, and blocking (PA-08).
package connections

import (
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Request struct {
	AddresseeID int64  `json:"addressee_id"`
	Message     string `json:"message"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AddresseeID, rule.Required),
		rule.Field(&f.Message, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	list, err := model.Query[models.Connection]().
		Where("status", "=", string(models.ConnectionAccepted)).
		WhereGroup(func(q *model.Builder[models.Connection]) *model.Builder[models.Connection] {
			return q.Where("requester_id", "=", user.ID).OrWhere("addressee_id", "=", user.ID)
		}).
		With("requester", "addressee").
		OrderByDesc("updated_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if form.AddresseeID == user.ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot connect with yourself.")})
	}

	blocked, err := isBlocked(r, user.ID, form.AddresseeID)
	if err != nil {
		return web.Fail(err)
	}
	if blocked {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Err: errors.New("This connection is not available.")})
	}

	existing, err := model.Query[models.Connection]().
		WhereGroup(func(q *model.Builder[models.Connection]) *model.Builder[models.Connection] {
			return q.WhereGroup(func(x *model.Builder[models.Connection]) *model.Builder[models.Connection] {
				return x.Where("requester_id", "=", user.ID).Where("addressee_id", "=", form.AddresseeID)
			}).OrWhereGroup(func(x *model.Builder[models.Connection]) *model.Builder[models.Connection] {
				return x.Where("requester_id", "=", form.AddresseeID).Where("addressee_id", "=", user.ID)
			})
		}).
		First(r)
	if err == nil {
		if existing.Status == models.ConnectionAccepted {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("You are already connected.")})
		}
		if existing.Status == models.ConnectionPending {
			return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("A connection request is already pending.")})
		}
	}

	connection := models.Connection{
		RequesterID: user.ID,
		AddresseeID: form.AddresseeID,
		Status:      models.ConnectionPending,
		Message:     optional(form.Message),
	}
	if err := model.Create(r, &connection); err != nil {
		return web.Fail(err)
	}

	return web.Created(connection)
}

func Requests(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	list, err := model.Query[models.Connection]().
		Where("addressee_id", "=", user.ID).
		Where("status", "=", string(models.ConnectionPending)).
		With("requester").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}

func Accept(r *web.Request) *web.Response {
	connection, err := incoming(r)
	if err != nil {
		return web.Fail(err)
	}

	return respond(r, connection, models.ConnectionAccepted)
}

func Decline(r *web.Request) *web.Response {
	connection, err := incoming(r)
	if err != nil {
		return web.Fail(err)
	}

	return respond(r, connection, models.ConnectionDeclined)
}

func Cancel(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	connection, err := model.FromRoute[models.Connection](r, "request")
	if err != nil {
		return web.Fail(err)
	}
	if connection.RequesterID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Connection request not found.")})
	}
	if connection.Status != models.ConnectionPending {
		return web.Fail(&web.Error{Status: http.StatusConflict, Err: errors.New("Only a pending request can be cancelled.")})
	}

	return respond(r, &connection, models.ConnectionWithdrawn)
}

func Suggestions(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	connected, err := db.Table("connections").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.Where("requester_id", "=", user.ID).OrWhere("addressee_id", "=", user.ID)
		}).
		Where("status", "=", string(models.ConnectionAccepted)).
		Pluck[int64](r, "addressee_id")
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]().
		Where("id", "!=", user.ID).
		WhereNull("suspended_at")
	if len(connected) > 0 {
		query = query.WhereNotIn("id", connected)
	}

	candidates, err := query.OrderBy("name").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(candidates)
}

type BlockRequest struct {
	UserID int64  `json:"user_id"`
	Reason string `json:"reason"`
}

func (f *BlockRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Reason, rule.Max(500)),
	)
}

func Blocks(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	blocks, err := model.Query[models.UserBlock]().
		Where("user_id", "=", user.ID).
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(blocks)
}

func StoreBlock(r *web.Request) *web.Response {
	form, err := r.Validate[BlockRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	if form.UserID == user.ID {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("You cannot block yourself.")})
	}

	block := models.UserBlock{UserID: user.ID, BlockedUserID: form.UserID, Reason: optional(form.Reason)}
	if err := model.Create(r, &block); err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Connection]().
		WhereGroup(func(q *model.Builder[models.Connection]) *model.Builder[models.Connection] {
			return q.WhereGroup(func(x *model.Builder[models.Connection]) *model.Builder[models.Connection] {
				return x.Where("requester_id", "=", user.ID).Where("addressee_id", "=", form.UserID)
			}).OrWhereGroup(func(x *model.Builder[models.Connection]) *model.Builder[models.Connection] {
				return x.Where("requester_id", "=", form.UserID).Where("addressee_id", "=", user.ID)
			})
		}).
		Update(r, db.Values{"status": string(models.ConnectionBlocked)}); err != nil {
		return web.Fail(err)
	}

	return web.Created(block)
}

func DestroyBlock(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	_, err := model.Query[models.UserBlock]().
		Where("user_id", "=", user.ID).
		Where("blocked_user_id", "=", r.PathValue("block")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func incoming(r *web.Request) (*models.Connection, error) {
	user := models.CurrentUser(r.Context())
	connection, err := model.FromRoute[models.Connection](r, "request")
	if err != nil {
		return nil, err
	}
	if connection.AddresseeID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Connection request not found.")}
	}
	if connection.Status != models.ConnectionPending {
		return nil, &web.Error{Status: http.StatusConflict, Err: errors.New("This request is no longer pending.")}
	}

	return &connection, nil
}

func respond(r *web.Request, connection *models.Connection, status models.ConnectionStatus) *web.Response {
	now := date.Now(r)
	connection.Status = status
	connection.RespondedAt = &now

	if err := model.Save(r, connection); err != nil {
		return web.Fail(err)
	}

	return web.JSON(connection)
}

func isBlocked(r *web.Request, first, second int64) (bool, error) {
	count, err := db.Table("user_blocks").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereGroup(func(x *db.Query) *db.Query {
				return x.Where("user_id", "=", first).Where("blocked_user_id", "=", second)
			}).OrWhereGroup(func(x *db.Query) *db.Query {
				return x.Where("user_id", "=", second).Where("blocked_user_id", "=", first)
			})
		}).
		Count(r)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}
