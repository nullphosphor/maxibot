package maxibot

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"unicode/utf8"
)

// Chat describes a MAX chat or channel. Optional fields depend on bot permissions.
type Chat struct {
	ChatID            int64            `json:"chat_id"`
	Type              ChatType         `json:"type"`
	Status            string           `json:"status"`
	Title             *string          `json:"title"`
	Icon              *ChatIcon        `json:"icon"`
	LastEventTime     int64            `json:"last_event_time"`
	ParticipantsCount int              `json:"participants_count"`
	Participants      map[string]int64 `json:"participants"`
	OwnerID           *int64           `json:"owner_id"`
	IsPublic          bool             `json:"is_public"`
	Link              *string          `json:"link"`
	Description       *string          `json:"description"`
	DialogWithUser    *User            `json:"dialog_with_user"`
	MessagesCount     *int             `json:"messages_count"`
	ChatMessageID     *string          `json:"chat_message_id"`
	PinnedMessage     *Message         `json:"pinned_message"`
}

// ChatIcon accepts a URL, an existing image token or an upload photo map.
type ChatIcon struct {
	Photos Photos `json:"photos,omitempty"`
	URL    string `json:"url,omitempty"`
	Token  string `json:"token,omitempty"`
}

// ChatPatch changes only supplied fields. An empty description clears it.
type ChatPatch struct {
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty"`
	Icon        *ChatIcon `json:"icon,omitempty"`
	Pin         *string   `json:"pin,omitempty"`
	Notify      *bool     `json:"notify,omitempty"`
}

func chatPath(id int64) string { return "/chats/" + strconv.FormatInt(id, 10) }

// GetChat retrieves chat metadata.
func (b *Bot) GetChat(ctx context.Context, id int64) (*Chat, error) {
	return b.requestChat(ctx, http.MethodGet, id, nil)
}

func (b *Bot) requestChat(ctx context.Context, method string, id int64, body any) (*Chat, error) {
	var chat Chat
	if err := b.request(ctx, method, chatPath(id), nil, body, &chat); err != nil {
		return nil, err
	}
	if chat.ChatID == 0 || chat.ChatID != id {
		return nil, errors.New("maxibot: missing or mismatched chat ID")
	}
	return &chat, nil
}

// EditChat applies a partial update and returns the updated chat.
func (b *Bot) EditChat(ctx context.Context, id int64, p ChatPatch) (*Chat, error) {
	if p.Title == nil && p.Description == nil && p.Icon == nil && p.Pin == nil {
		return nil, errors.New("maxibot: empty chat patch")
	}
	if p.Title != nil && (*p.Title == "" || utf8.RuneCountInString(*p.Title) > 200) {
		return nil, errors.New("maxibot: chat title must contain 1–200 characters")
	}
	if p.Description != nil && utf8.RuneCountInString(*p.Description) > 16000 {
		return nil, errors.New("maxibot: chat description exceeds 16000 characters")
	}
	if p.Icon != nil {
		if p.Icon.Photos != nil {
			if p.Icon.Token != "" || p.Icon.URL != "" || !p.Icon.Photos.valid() {
				return nil, errors.New("maxibot: invalid icon photos")
			}
		} else if (p.Icon.Token == "") == (p.Icon.URL == "") {
			return nil, errors.New("maxibot: provide one icon URL or token or photo map")
		}
	}
	if p.Pin != nil && *p.Pin == "" {
		return nil, errors.New("maxibot: use UnpinMessage to clear the pin")
	}
	return b.requestChat(ctx, http.MethodPatch, id, p)
}

// GetPinnedMessage returns nil, nil when there is no pinned message.
func (b *Bot) GetPinnedMessage(ctx context.Context, id int64) (*Message, error) {
	var result struct {
		Message *Message `json:"message"`
	}
	if err := b.request(ctx, http.MethodGet, chatPath(id)+"/pin", nil, nil, &result); err != nil {
		return nil, err
	}
	return result.Message, nil
}

// PinMessage pins a message, optionally notifying chat members.
func (b *Bot) PinMessage(ctx context.Context, id int64, mid string, notify bool) error {
	if mid == "" {
		return errors.New("maxibot: missing message ID")
	}
	body := struct {
		MessageID string `json:"message_id"`
		Notify    bool   `json:"notify"`
	}{mid, notify}
	return b.action(ctx, http.MethodPut, chatPath(id)+"/pin", nil, body)
}

// UnpinMessage removes the pin without deleting the message.
func (b *Bot) UnpinMessage(ctx context.Context, id int64) error {
	return b.action(ctx, http.MethodDelete, chatPath(id)+"/pin", nil, nil)
}

// ChatAction indicates what the bot is preparing to send.
type ChatAction string

const (
	Typing       ChatAction = "typing_on"
	SendingPhoto ChatAction = "sending_photo"
	SendingVideo ChatAction = "sending_video"
	SendingAudio ChatAction = "sending_audio"
	SendingFile  ChatAction = "sending_file"
)

// SendChatAction shows a temporary activity indicator.
func (b *Bot) SendChatAction(ctx context.Context, id int64, action ChatAction) error {
	switch action {
	case Typing, SendingPhoto, SendingVideo, SendingAudio, SendingFile:
	default:
		return errors.New("maxibot: invalid chat action")
	}
	return b.action(ctx, http.MethodPost, chatPath(id)+"/actions", nil, map[string]ChatAction{"action": action})
}
