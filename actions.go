package maxibot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Callback identifies a button press and the user who triggered it.
type Callback struct {
	CallbackID string `json:"callback_id"`
	Timestamp  int64  `json:"timestamp"`
	Payload    string `json:"payload"`
	User       User   `json:"user"`
}

// CallbackAnswer can update the original message or display a notification.
type CallbackAnswer struct {
	Message      *NewMessageBody `json:"message,omitempty"`
	Notification string          `json:"notification,omitempty"`
}

// MAX may report a failed operation in an HTTP 200 response.
func (b *Bot) action(ctx context.Context, method, path string, q url.Values, body any) error {
	var result struct {
		Success json.RawMessage `json:"success"`
		Code    string          `json:"code"`
		Message string          `json:"message"`
	}
	if err := b.request(ctx, method, path, q, body, &result); err != nil {
		return err
	}
	// Some MAX endpoints encode failure as the string "false".
	if string(result.Success) != "true" {
		if result.Message == "" {
			result.Message = "operation failed: " + path
		}
		return &Error{StatusCode: http.StatusOK, Code: result.Code, Message: result.Message}
	}
	return nil
}

// AnswerCallback acknowledges a button press and optionally replaces its message.
func (b *Bot) AnswerCallback(ctx context.Context, id string, answer CallbackAnswer) error {
	if id == "" {
		return errors.New("maxibot: missing callback ID")
	}
	if answer.Message != nil {
		if err := answer.Message.Validate(); err != nil {
			return err
		}
	}
	return b.action(ctx, http.MethodPost, "/answers", url.Values{"callback_id": {id}}, answer)
}

// EditMessage replaces the content of a message by ID.
func (b *Bot) EditMessage(ctx context.Context, id string, body NewMessageBody) error {
	if id == "" {
		return errors.New("maxibot: missing message ID")
	}
	if err := body.Validate(); err != nil {
		return err
	}
	return b.action(ctx, http.MethodPut, "/messages", url.Values{"message_id": {id}}, body)
}

// DeleteMessage removes a message by ID.
func (b *Bot) DeleteMessage(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("maxibot: missing message ID")
	}
	return b.action(ctx, http.MethodDelete, "/messages", url.Values{"message_id": {id}}, nil)
}

// GetMessage fetches a single message by ID.
func (b *Bot) GetMessage(ctx context.Context, id string) (*Message, error) {
	if id == "" || id == "." || id == ".." || strings.Contains(id, "/") {
		return nil, errors.New("maxibot: invalid message ID")
	}
	var msg Message
	if err := b.request(ctx, http.MethodGet, "/messages/"+url.PathEscape(id), nil, nil, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}
