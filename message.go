package maxibot

// Message represents a message in a MAX chat or channel.
type Message struct {
	ScheduledAt *int64         `json:"scheduled_at,omitempty"`
	Link        *LinkedMessage `json:"link,omitempty"`
	Stat        *struct {
		Views int64 `json:"views"`
	} `json:"stat,omitempty"`
	Sender    *User        `json:"sender"`
	Recipient Recipient    `json:"recipient"`
	Timestamp int64        `json:"timestamp"`
	Body      *MessageBody `json:"body"`
	URL       *string      `json:"url"`
}

// MarkupElement records MAX's original text offsets and link metadata.
type MarkupElement struct {
	Type     string `json:"type"`
	From     int    `json:"from"`
	Length   int    `json:"length"`
	URL      string `json:"url,omitempty"`
	UserLink string `json:"user_link,omitempty"`
	UserID   *int64 `json:"user_id,omitempty"`
}

// MessageBody represents the content of a message.
type MessageBody struct {
	Markup      []MarkupElement `json:"markup,omitempty"`
	Attachments []Attachment    `json:"attachments,omitempty"`
	MID         string          `json:"mid"` // Unique message ID.
	Seq         int64           `json:"seq"`
	Text        *string         `json:"text"`
}

// LinkedMessage describes the source of a reply or forward.
type LinkedMessage struct {
	Type    MessageLinkType `json:"type"`
	Sender  *User           `json:"sender,omitempty"`
	ChatID  *int64          `json:"chat_id,omitempty"`
	Message *MessageBody    `json:"message,omitempty"`
}
