package maxibot

import (
	"errors"
	"fmt"
	"unicode/utf8"
)

// Row groups buttons on a single line of an inline keyboard.
func Row(buttons ...Button) []Button { return buttons }

// MessageButton sends its label as a message from the user.
func MessageButton(text string) Button { return Button{Type: "message", Text: text} }

// ClipboardButton copies a value to the user's clipboard.
func ClipboardButton(text, value string) Button {
	return Button{Type: "clipboard", Text: text, Payload: value}
}

// ContactButton requests the user's contact details.
func ContactButton(text string) Button { return Button{Type: "request_contact", Text: text} }

// LocationButton asks the user to confirm sharing their location.
func LocationButton(text string) Button {
	quick := false
	return Button{Type: "request_geo_location", Text: text, Quick: &quick}
}

// AppButton launches a MAX mini app by bot username or link.
func AppButton(text, app, payload string) Button {
	return Button{Type: "open_app", Text: text, WebApp: app, Payload: payload}
}

// NewKeyboard checks MAX's row and button limits before encoding the keyboard.
// Keyboard remains available for unchecked layouts.
func NewKeyboard(rows ...[]Button) (Attachment, error) {
	if len(rows) == 0 || len(rows) > 30 {
		return Attachment{}, errors.New("maxibot: keyboard requires 1–30 rows")
	}
	for i, row := range rows {
		limit := 7
		for j, b := range row {
			switch b.Type {
			case "link", "open_app", "request_geo_location", "request_contact":
				limit = 3
			}
			if err := b.validate(); err != nil {
				return Attachment{}, fmt.Errorf("maxibot: row %d button %d: %w", i+1, j+1, err)
			}
		}
		if len(row) == 0 || len(row) > limit {
			return Attachment{}, fmt.Errorf("maxibot: row %d requires 1–%d buttons", i+1, limit)
		}
	}
	return Keyboard(rows...), nil
}

func (b Button) validate() error {
	if b.Text == "" || utf8.RuneCountInString(b.Text) > 128 {
		return errors.New("label must contain 1–128 characters")
	}
	if utf8.RuneCountInString(b.Payload) > 1024 {
		return errors.New("payload exceeds 1024 characters")
	}
	switch b.Type {
	case "link":
		if b.URL == "" || utf8.RuneCountInString(b.URL) > 2048 {
			return errors.New("URL must contain 1–2048 characters")
		}
	case "clipboard", "callback":
		if b.Payload == "" {
			return errors.New("missing payload")
		}
	case "open_app":
		if b.WebApp == "" && b.ContactID <= 0 {
			return errors.New("missing mini app")
		}
	case "message", "request_contact", "request_geo_location":
	default:
		return errors.New("unsupported button type")
	}
	return nil
}

// AppButtonByID opens a mini app by the numeric ID of its bot.
func AppButtonByID(text string, botID int64, payload string) Button {
	return Button{Type: "open_app", Text: text, ContactID: botID, Payload: payload}
}

// QuickLocationButton requests the quick location mode without a confirmation dialog.
func QuickLocationButton(text string) Button {
	quick := true
	return Button{Type: "request_geo_location", Text: text, Quick: &quick}
}
