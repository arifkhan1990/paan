// Package posts implements the member activity feed: posts, comments,
// reactions, shares, reports, and hiding (PA-08).
package posts

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreRequest struct {
	Body       string            `json:"body"`
	Visibility models.Visibility `json:"visibility"`
	GroupID    *string           `json:"group_id"`
	SharedPost *string           `json:"shared_post_id"`
	Media      []string          `json:"media"`
}

func (f *StoreRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Max(5000)),
		rule.Field(&f.Visibility, rule.In(
			models.VisibilityPublic,
			models.VisibilityVerifiedMembers,
			models.VisibilityConnections,
		)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	feed, err := model.Query[models.Post]().
		Where("status", "=", string(models.PostPublished)).
		WhereGroup(func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
			return q.WhereIn("visibility", []string{
				string(models.VisibilityPublic),
				string(models.VisibilityVerifiedMembers),
			}).OrWhere("user_id", "=", user.ID)
		}).
		With("user", "comments.user", "reactions", "media", "shared_post.user").
		OrderByDesc("created_at").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(feed)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	body := strings.TrimSpace(form.Body)
	if body == "" && form.SharedPost == nil {
		return web.Fail(&web.Error{Status: http.StatusUnprocessableEntity, Err: errors.New("A post needs text or a shared post.")})
	}

	user := models.CurrentUser(r.Context())
	post := models.Post{
		UserID:     user.ID,
		Body:       body,
		Visibility: form.Visibility,
	}
	if form.Visibility == "" {
		post.Visibility = models.VisibilityVerifiedMembers
	}
	if form.GroupID != nil && *form.GroupID != "" {
		if err := requireMember(r, *form.GroupID, user.ID); err != nil {
			return web.Fail(err)
		}
		groupID := parseUUID(*form.GroupID)
		post.GroupID = &groupID
		post.Visibility = models.VisibilityConnections
	}
	if form.SharedPost != nil && *form.SharedPost != "" {
		sharedID := parseUUID(*form.SharedPost)
		post.SharedPostID = &sharedID
	}

	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	for i, path := range form.Media {
		media := models.PostMedia{PostID: post.ID, Path: path, MimeType: "application/octet-stream", SortOrder: int64(i)}
		if err := model.Create(r, &media); err != nil {
			return web.Fail(err)
		}
	}

	if err := attachHashtags(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.Created(post)
}

func Show(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := model.Query[models.Post]().
		Where("id", "=", post.ID).
		With("user", "comments.user", "reactions", "media").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded)
}

func Update(r *web.Request) *web.Response {
	post, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	post.Body = strings.TrimSpace(form.Body)
	if form.Visibility != "" {
		post.Visibility = form.Visibility
	}
	if err := model.Save(r, post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type CommentRequest struct {
	Body     string `json:"body"`
	ParentID string `json:"parent_id"`
}

func (f *CommentRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(2000)),
	)
}

func Comments(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	comments, err := model.Query[models.Comment]().
		Where("post_id", "=", post.ID).
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(comments)
}

func StoreComment(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CommentRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	comment := models.Comment{PostID: post.ID, UserID: user.ID, Body: form.Body}
	if form.ParentID != "" {
		parentID := parseUUID(form.ParentID)
		comment.ParentID = &parentID
	}

	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.Created(comment)
}

func DestroyComment(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	comment, err := model.FromRoute[models.Comment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}

	post, err := model.Query[models.Post]().Where("id", "=", comment.PostID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if comment.UserID != user.ID && post.UserID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Comment not found.")})
	}

	if err := model.Delete(r, &comment); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type ReactionRequest struct {
	Type string `json:"type"`
}

func React(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReactionRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Type == "" {
		form.Type = "like"
	}

	user := models.CurrentUser(r.Context())
	existing, err := model.Query[models.Reaction]().
		Where("post_id", "=", post.ID).
		Where("user_id", "=", user.ID).
		First(r)
	if err == nil {
		if existing.Type == form.Type {
			if err := model.Delete(r, &existing); err != nil {
				return web.Fail(err)
			}
			return web.JSON(map[string]any{"reacted": false})
		}
		existing.Type = form.Type
		if err := model.Save(r, &existing); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"reacted": true, "type": existing.Type})
	}

	reaction := models.Reaction{PostID: post.ID, UserID: user.ID, Type: form.Type}
	if err := model.Create(r, &reaction); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"reacted": true, "type": reaction.Type})
}

func Share(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	shared := models.Post{
		UserID:       user.ID,
		Body:         strings.TrimSpace(form.Body),
		Visibility:   models.VisibilityVerifiedMembers,
		SharedPostID: &post.ID,
	}
	if err := model.Create(r, &shared); err != nil {
		return web.Fail(err)
	}

	return web.Created(shared)
}

type ReportRequest struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

func (f *ReportRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(100)),
		rule.Field(&f.Details, rule.Max(2000)),
	)
}

func Report(r *web.Request) *web.Response {
	post, err := visible(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReportRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	report := models.ContentReport{
		ReporterID:     user.ID,
		ReportableType: "post",
		ReportableID:   post.ID,
		Reason:         form.Reason,
		Details:        optional(form.Details),
	}
	if err := model.Create(r, &report); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"message": "Report received."})
}

func Hide(r *web.Request) *web.Response {
	post, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	post.Status = models.PostHidden
	if err := model.Save(r, post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Restore(r *web.Request) *web.Response {
	post, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}

	post.Status = models.PostPublished
	if err := model.Save(r, post); err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

func visible(r *web.Request) (*models.Post, error) {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return nil, err
	}

	user := models.CurrentUser(r.Context())
	if post.Status == models.PostRemoved {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Post not found.")}
	}
	if post.UserID == user.ID {
		return &post, nil
	}
	if post.Status == models.PostHidden {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Post not found.")}
	}

	return &post, nil
}

func owned(r *web.Request) (*models.Post, error) {
	user := models.CurrentUser(r.Context())
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return nil, err
	}
	if post.UserID != user.ID {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Post not found.")}
	}

	return &post, nil
}

func requireMember(r *web.Request, groupID string, userID int64) error {
	count, err := db.Table("community_members").
		Where("group_id", "=", groupID).
		Where("user_id", "=", userID).
		Where("status", "=", "active").
		Count(r)
	if err != nil {
		return err
	}
	if count == 0 {
		return &web.Error{Status: http.StatusForbidden, Err: errors.New("Join the group before posting.")}
	}

	return nil
}

func attachHashtags(r *web.Request, post *models.Post) error {
	if post.GroupID != nil {
		return nil
	}

	seen := map[string]bool{}
	for _, word := range strings.Fields(post.Body) {
		tag := strings.TrimSpace(strings.TrimPrefix(word, "#"))
		if !strings.HasPrefix(word, "#") || tag == "" || seen[tag] {
			continue
		}
		seen[tag] = true

		hashtag, _, err := model.FirstOrCreate[models.Hashtag](r,
			db.Values{"tag": tag},
			db.Values{"tag": tag},
		)
		if err != nil {
			return err
		}

		if _, err := db.Table("post_hashtags").InsertOrIgnore(r, db.Values{
			"post_id":    post.ID,
			"hashtag_id": hashtag.ID,
		}); err != nil {
			return err
		}
	}

	return nil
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
