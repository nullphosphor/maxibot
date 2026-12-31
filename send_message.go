package maxibot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// SendMessageOptions represents the recipient and delivery options for a message.
type SendMessageOptions struct {
	UserID             *int64
	ChatID             *int64
	DisableLinkPreview bool
}

func (opts SendMessageOptions) query() (url.Values, error) {
	if (opts.UserID == nil) == (opts.ChatID == nil) {
		return nil, errors.New("maxibot: SendMessage requires exactly one of UserID or ChatID")
	}
	query := url.Values{}
	if opts.UserID != nil {
		query.Set("user_id", strconv.FormatInt(*opts.UserID, 10))
	} else {
		query.Set("chat_id", strconv.FormatInt(*opts.ChatID, 10))
	}
	if opts.DisableLinkPreview {
		query.Set("disable_link_preview", "true")
	}

	return query, nil
}

// SendMessage sends body to exactly one recipient, either a user or a chat.
func (b *Bot) SendMessage(ctx context.Context, opts SendMessageOptions, body NewMessageBody) (*Message, error) {
	query, err := opts.query()
	if err != nil {
		return nil, err
	}
	if err := body.Validate(); err != nil {
		return nil, err
	}
	var response struct {
		Message *Message `json:"message"`
	}
	if err := b.request(ctx, http.MethodPost, "/messages", query, body, &response); err != nil {
		return nil, fmt.Errorf("maxibot: execute SendMessage: %w", err)
	}
	if response.Message == nil {
		return nil, errors.New("maxibot: SendMessage response missing message")
	}
	return response.Message, nil
}
