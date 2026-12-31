package maxibot

// ChatType represents the type of a MAX chat.
type ChatType string

const (
	// ChatTypeChat represents a group chat.
	ChatTypeChat ChatType = "chat"

	// ChatTypeChannel represents a channel.
	ChatTypeChannel ChatType = "channel"

	// ChatTypeDialog represents a private conversation.
	ChatTypeDialog ChatType = "dialog"
)

// Recipient represents the recipient of a message in MAX.
type Recipient struct {
	ChatID   *int64   `json:"chat_id"`
	ChatType ChatType `json:"chat_type"`
	UserID   *int64   `json:"user_id"`
	PostID   *string  `json:"post_id"`
}
