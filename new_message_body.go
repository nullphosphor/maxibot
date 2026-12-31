package maxibot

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
	Attachments []Attachment    `json:"attachments,omitempty"`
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
