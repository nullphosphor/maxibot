package maxibot

// Message represents a message in a MAX chat or channel.
type Message struct {
	Sender    *User        `json:"sender"`
	Recipient Recipient    `json:"recipient"`
	Timestamp int64        `json:"timestamp"`
	Body      *MessageBody `json:"body"`
	URL       *string      `json:"url"`
}

// MessageBody represents the content of a message.
type MessageBody struct {
	Attachments []Attachment `json:"attachments,omitempty"`
	MID         string       `json:"mid"` // Unique message ID.
	Seq         int64        `json:"seq"`
	Text        *string      `json:"text"`
}
