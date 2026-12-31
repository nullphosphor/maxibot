package maxibot

import (
	"context"
	"errors"
)

// Context binds a single update to the bot that received it.
type Context struct {
	ctx    context.Context
	bot    *Bot
	update Update
}

// NewContext creates a context for handling one update.
// The supplied context controls cancellation and deadlines for Send.
func (b *Bot) NewContext(ctx context.Context, update Update) Context {
	return Context{ctx: ctx, bot: b, update: update}
}

// Context returns the underlying Go context.
func (c Context) Context() context.Context { return c.ctx }

// Bot returns the bot handling the update.
func (c Context) Bot() *Bot { return c.bot }

// Update returns the original event.
func (c Context) Update() Update { return c.update }

// Message returns the event's message, if present.
func (c Context) Message() *Message { return c.update.Message }

// Sender returns the message author, if present.
func (c Context) Sender() *User {
	if msg := c.Message(); msg != nil {
		return msg.Sender
	}
	return nil
}

// Text returns the message text or an empty string for events without text.
func (c Context) Text() string {
	msg := c.Message()
	if msg == nil || msg.Body == nil || msg.Body.Text == nil {
		return ""
	}
	return *msg.Body.Text
}

// Send posts plain text to the original chat. For incoming dialogs without
// a chat ID, it addresses the sender directly.
func (c Context) Send(text string) error {
	msg := c.Message()
	var opts SendMessageOptions
	switch {
	case msg != nil && msg.Recipient.ChatID != nil:
		opts.ChatID = msg.Recipient.ChatID
	case msg != nil && msg.Recipient.ChatType == ChatTypeDialog && msg.Sender != nil && msg.Sender.UserID != 0:
		opts.UserID = &msg.Sender.UserID
	default:
		return errors.New("maxibot: cannot determine chat for this update")
	}
	_, err := c.bot.SendMessage(c.ctx, opts, NewMessageBody{Text: &text})
	return err
}
