package maxibot

import (
	"errors"
	"html"
	"io"
	"strconv"
	"unicode/utf8"
)

// HTML builds a message from trusted MAX HTML. Escape user text with EscapeHTML.
func HTML(markup string, attachments ...Attachment) NewMessageBody {
	body := Text(markup, attachments...)
	body.Format = TextFormatHTML
	return body
}

// Markdown builds a message from trusted MAX Markdown.
func Markdown(markup string, attachments ...Attachment) NewMessageBody {
	body := Text(markup, attachments...)
	body.Format = TextFormatMarkdown
	return body
}

// EscapeHTML encodes untrusted text for insertion into HTML.
func EscapeHTML(text string) string { return html.EscapeString(text) }

// MentionHTML builds a MAX profile link with an escaped display name.
func MentionHTML(userID int64, name string) string {
	return `<a href="max://user/` + strconv.FormatInt(userID, 10) + `">` + EscapeHTML(name) + `</a>`
}

// Silent returns a message copy with notifications disabled.
func (m NewMessageBody) Silent() NewMessageBody {
	notify := false
	m.Notify = &notify
	return m
}

// SendHTML sends formatted HTML, optionally with attachments.
func (c Context) SendHTML(markup string, attachments ...Attachment) error {
	_, err := c.SendBody(HTML(markup, attachments...))
	return err
}

// SendMarkdown sends formatted Markdown, optionally with attachments.
func (c Context) SendMarkdown(markup string, attachments ...Attachment) error {
	_, err := c.SendBody(Markdown(markup, attachments...))
	return err
}

// SendKeyboard validates the rows and sends a plain text message with buttons.
func (c Context) SendKeyboard(text string, rows ...[]Button) error {
	keyboard, err := NewKeyboard(rows...)
	if err != nil {
		return err
	}
	_, err = c.SendBody(Text(text, keyboard))
	return err
}

// ReplyBody quotes the current message and returns the sent message.
func (c Context) ReplyBody(body NewMessageBody) (*Message, error) {
	msg := c.Message()
	if msg == nil || msg.Body == nil || msg.Body.MID == "" {
		return nil, errors.New("maxibot: missing message ID")
	}
	if body.Link != nil {
		return nil, errors.New("maxibot: reply already has a link")
	}
	body.Link = &NewMessageLink{Type: MessageLinkTypeReply, MID: msg.Body.MID}
	return c.SendBody(body)
}

// SendMedia sends one or more attachments with an optional plain text caption.
func (c Context) SendMedia(caption string, attachments ...Attachment) error {
	if len(attachments) == 0 {
		return errors.New("maxibot: missing media")
	}
	body := NewMessageBody{Attachments: attachments}
	if caption != "" {
		body.Text = &caption
	}
	_, err := c.SendBody(body)
	return err
}

// SendUpload streams a file to MAX and sends the resulting attachment.
// By default only attachment.not.ready triggers retries, reusing the uploaded token.
// The caller owns src. Use Bot.Upload for access to the reusable token.
func (c Context) SendUpload(kind, name string, src io.Reader, size int64, caption string) error {
	if _, err := c.destination(); err != nil {
		return err
	}
	if utf8.RuneCountInString(caption) > 4000 {
		return errors.New("maxibot: caption exceeds 4000 characters")
	}
	media, err := c.bot.Upload(c.ctx, kind, name, src, size)
	if err != nil {
		return err
	}
	waits := c.bot.retryPolicy().Upload
	for attempt := 0; ; attempt++ {
		err = c.SendMedia(caption, media)
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode >= 500 || apiErr.Code != "attachment.not.ready" {
			return err
		}
		if err := waitRetry(c.ctx, waits, attempt, err); err != nil {
			return err
		}
	}
}
