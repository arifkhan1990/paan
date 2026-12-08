// Package messages implements private conversations, message history,
// read receipts, attachments, and abuse reporting (PA-09).
package messages

import (
	"errors"
	"net/http"
	"strings"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ConversationRequest struct {
	Type           string  `json:"type"`
	Subject        string  `json:"subject"`
	ParticipantIDs []int64 `json:"participant_ids"`
}

func (f *ConversationRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.In("direct", "group")),
		rule.Field(&f.Subject, rule.Max(200)),
		rule.Field(&f.ParticipantIDs, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())

	conversations, err := model.Query[models.Conversation]().
		Join("conversation_members", "conversation_members.conversation_id", "=", "conversations.id").
		Where("conversation_members.user_id", "=", user.ID).
		With("members").
		OrderByDesc("last_message_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(conversations)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ConversationRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	kind := form.Type
	if kind == "" {
		kind = "direct"
	}

	conversation := models.Conversation{
		Type:      kind,
		Subject:   optional(form.Subject),
		CreatedBy: user.ID,
	}
	if err := model.Create(r, &conversation); err != nil {
		return web.Fail(err)
	}

	for _, participant := range append(form.ParticipantIDs, user.ID) {
		if participant == 0 {
			continue
		}
		if _, _, err := model.FirstOrCreate[models.ConversationMember](r,
			db.Values{"conversation_id": conversation.ID, "user_id": participant},
			db.Values{"role": memberRole(participant, user.ID)},
		); err != nil {
			return web.Fail(err)
		}
	}

	return web.Created(conversation)
}

func Show(r *web.Request) *web.Response {
	conversation, err := member(r)
	if err != nil {
		return web.Fail(err)
	}

	messages, err := model.Query[models.Message]().
		Where("conversation_id", "=", conversation.ID).
		With("sender", "attachments").
		OrderBy("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"conversation": conversation, "messages": messages})
}

type MessageRequest struct {
	Body        string   `json:"body"`
	Attachments []string `json:"attachments"`
}

func (f *MessageRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

func StoreMessage(r *web.Request) *web.Response {
	conversation, err := member(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MessageRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	message := models.Message{ConversationID: conversation.ID, SenderID: user.ID, Body: form.Body}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}

	for _, path := range form.Attachments {
		attachment := models.MessageAttachment{
			MessageID:        message.ID,
			Path:             path,
			OriginalFilename: path,
			MimeType:         "application/octet-stream",
			SizeBytes:        0,
		}
		if err := model.Create(r, &attachment); err != nil {
			return web.Fail(err)
		}
	}

	conversation.LastMessageAt = &now
	if err := model.Save(r, conversation); err != nil {
		return web.Fail(err)
	}

	return web.Created(message)
}

func Messages(r *web.Request) *web.Response {
	conversation, err := member(r)
	if err != nil {
		return web.Fail(err)
	}

	messages, err := model.Query[models.Message]().
		Where("conversation_id", "=", conversation.ID).
		With("sender", "attachments").
		OrderBy("created_at").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(messages)
}

func Read(r *web.Request) *web.Response {
	conversation, err := member(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	now := date.Now(r)
	_, err = model.Query[models.ConversationMember]().
		Where("conversation_id", "=", conversation.ID).
		Where("user_id", "=", user.ID).
		Update(r, db.Values{"last_read_at": now})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func DestroyMessage(r *web.Request) *web.Response {
	user := models.CurrentUser(r.Context())
	message, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	if message.SenderID != user.ID {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Err: errors.New("Message not found.")})
	}

	if err := model.Delete(r, &message); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type ReportRequest struct {
	Reason string `json:"reason"`
}

func (f *ReportRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(100)),
	)
}

func Report(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := memberOfConversation(r, message.ConversationID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReportRequest]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r.Context())
	report := models.MessageReport{MessageID: message.ID, ReporterID: user.ID, Reason: form.Reason}
	if err := model.Create(r, &report); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"message": "Report received."})
}

func member(r *web.Request) (*models.Conversation, error) {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return nil, err
	}

	return memberOfConversation(r, conversation.ID)
}

func memberOfConversation(r *web.Request, conversationID uuid.UUID) (*models.Conversation, error) {
	user := models.CurrentUser(r.Context())
	count, err := db.Table("conversation_members").
		Where("conversation_id", "=", conversationID).
		Where("user_id", "=", user.ID).
		Count(r)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, &web.Error{Status: http.StatusNotFound, Err: errors.New("Conversation not found.")}
	}

	conversation, err := model.Query[models.Conversation]().
		Where("id", "=", conversationID).
		With("members").
		First(r)
	if err != nil {
		return nil, err
	}

	return &conversation, nil
}

func memberRole(participant, creator int64) string {
	if participant == creator {
		return "owner"
	}

	return "member"
}

func optional(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	return &value
}
