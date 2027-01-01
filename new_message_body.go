package maxibot

import (
	"errors"
	"unicode/utf8"
)

// TextFormat represents the formatting mode of a message.
type TextFormat string

const (
	// TextFormatMarkdown enables Markdown formatting.
	TextFormatMarkdown TextFormat = "markdown"

	// TextFormatHTML enables HTML formatting.
	TextFormatHTML TextFormat = "html"
)

// NewMessageBody represents the content and options of a new message.
type NewMessageBody struct {
	// Nil preserves attachments on edit. An empty slice removes all of them.
	Attachments []Attachment    `json:"attachments,omitzero"`
	Text        *string         `json:"text,omitempty"`
	Link        *NewMessageLink `json:"link,omitempty"`
	Notify      *bool           `json:"notify,omitempty"`
	Format      TextFormat      `json:"format,omitempty"`
}

// MessageLinkType represents the type of a linked message.
type MessageLinkType string

const (
	// MessageLinkTypeForward represents a forwarded message.
	MessageLinkTypeForward MessageLinkType = "forward"

	// MessageLinkTypeReply represents a reply to a message.
	MessageLinkTypeReply MessageLinkType = "reply"
)

// NewMessageLink represents a reference to an existing message.
type NewMessageLink struct {
	Type MessageLinkType `json:"type"`
	MID  string          `json:"mid"` // Original message ID.
}

// Validate checks local message limits. MAX validates attachment-specific payloads.
func (m NewMessageBody) Validate() error {
	if m.Text != nil && utf8.RuneCountInString(*m.Text) > 4000 {
		return errors.New("maxibot: message exceeds 4000 characters")
	}
	if len(m.Attachments) > 12 {
		return errors.New("maxibot: maximum 12 attachments")
	}
	keyboard := false
	contacts := 0
	files := 0
	for _, a := range m.Attachments {
		switch a.Type {
		case "inline_keyboard":
			if keyboard {
				return errors.New("maxibot: only one keyboard per message")
			}
			keyboard = true
		case "location":
			if _, _, ok := a.Coordinates(); !ok {
				return errors.New("maxibot: invalid location")
			}
		case "file":
			files++
		case "contact":
			contacts++
		case "sticker":
			if len(m.Attachments) != 1 {
				return errors.New("maxibot: sticker must be the only attachment")
			}
		}
	}
	if files > 0 && (files != 1 || len(m.Attachments) > 2 || len(m.Attachments) == 2 && !keyboard) {
		return errors.New("maxibot: send one file with at most one keyboard")
	}
	if contacts > 0 && (contacts != 1 || len(m.Attachments) > 2 || len(m.Attachments) == 2 && !keyboard) {
		return errors.New("maxibot: send one contact with at most one keyboard")
	}
	return nil
}
