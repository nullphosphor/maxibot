package maxibot

// SendMessageOptions represents the recipient and delivery options for a message.
type SendMessageOptions struct {
	UserID             *int64
	ChatID             *int64
	DisableLinkPreview bool
}
