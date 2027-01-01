package maxibot

import "encoding/json"

// Attachment preserves arbitrary MAX payloads on both incoming and outgoing messages.
type Attachment struct {
	Thumbnail   *VideoThumbnail `json:"thumbnail,omitempty"`
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	ImageURL    string          `json:"image_url,omitempty"`
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload,omitempty"`
	Latitude    *float64        `json:"latitude,omitempty"`
	Longitude   *float64        `json:"longitude,omitempty"`
	Filename    string          `json:"filename,omitempty"`
	Size        int64           `json:"size,omitempty"`
	Duration    int             `json:"duration,omitempty"`
	Width       int             `json:"width,omitempty"`
	Height      int             `json:"height,omitempty"`
	VideoType   string          `json:"video_type,omitempty"`
}

// Button describes an inline keyboard button.
type Button struct {
	Quick     *bool  `json:"quick,omitempty"`
	WebApp    string `json:"web_app,omitempty"`
	ContactID int64  `json:"contact_id,omitempty"`
	Type      string `json:"type"`
	Text      string `json:"text"`
	Payload   string `json:"payload,omitempty"`
	URL       string `json:"url,omitempty"`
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

// ImageURL asks MAX to fetch an image from a public URL.
func ImageURL(url string) Attachment {
	data, _ := json.Marshal(map[string]string{"url": url})
	return Attachment{Type: "image", Payload: data}
}

// Sticker attaches one MAX sticker. Send it without other attachments.
func Sticker(code string) Attachment {
	data, _ := json.Marshal(map[string]string{"code": code})
	return Attachment{Type: "sticker", Payload: data}
}

// Share attaches a preview of a web page.
func Share(url string) Attachment {
	data, _ := json.Marshal(map[string]string{"url": url})
	return Attachment{Type: "share", Payload: data}
}
