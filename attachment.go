package maxibot

import "encoding/json"

// Attachment preserves arbitrary MAX payloads on both incoming and outgoing messages.
type Attachment struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Button describes an inline keyboard button.
type Button struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	Payload string `json:"payload,omitempty"`
	URL     string `json:"url,omitempty"`
}

// CallbackButton sends a payload to a callback handler when pressed.
func CallbackButton(text, payload string) Button {
	return Button{Type: "callback", Text: text, Payload: payload}
}

// LinkButton opens a URL.
func LinkButton(text, url string) Button { return Button{Type: "link", Text: text, URL: url} }

// Keyboard builds an inline keyboard with one slice per row.
func Keyboard(rows ...[]Button) Attachment {
	data, _ := json.Marshal(map[string][][]Button{"buttons": rows})
	return Attachment{Type: "inline_keyboard", Payload: data}
}

// Media attaches an existing MAX upload token (image, audio, video or file).
func Media(kind, token string) Attachment {
	data, _ := json.Marshal(map[string]string{"token": token})
	return Attachment{Type: kind, Payload: data}
}

// Text constructs a plain text message with optional attachments.
func Text(text string, attachments ...Attachment) NewMessageBody {
	return NewMessageBody{Text: &text, Attachments: attachments}
}
