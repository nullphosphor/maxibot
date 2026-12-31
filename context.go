package maxibot

import (
	"context"
	"errors"
	"strings"
)

// Context binds a single update to the bot that received it.
type Context struct {
	callbackPrefix string
	ctx            context.Context
	bot            *Bot
	update         Update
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

// Sender returns the actor, including the user who clicked a button.
func (c Context) Sender() *User {
	if c.update.Callback != nil {
		return &c.update.Callback.User
	}
	if c.update.User != nil {
		return c.update.User
	}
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
	_, err := c.SendBody(Text(text))
	return err
}

// Args splits the text following a command on whitespace.
func (c Context) Args() []string {
	fields := strings.Fields(c.Text())
	if len(fields) < 2 || !strings.HasPrefix(fields[0], "/") {
		return nil
	}
	return fields[1:]
}

// SendBody posts a rich message and returns the server's message.
func (c Context) SendBody(body NewMessageBody) (*Message, error) {
	if c.isComment() {
		return c.bot.SendComment(c.ctx, c.commentPost(), body)
	}
	opts, err := c.destination()
	if err != nil {
		return nil, err
	}
	return c.bot.SendMessage(c.ctx, opts, body)
}

func (c Context) destination() (SendMessageOptions, error) {
	if c.isComment() {
		return SendMessageOptions{}, errors.New("maxibot: comments require a post destination")
	}
	msg := c.Message()
	var opts SendMessageOptions
	id, err := c.ChatID()
	switch {
	case err == nil:
		opts.ChatID = &id
	case msg != nil && msg.Recipient.ChatType == ChatTypeDialog && c.Sender() != nil && c.Sender().UserID != 0:
		opts.UserID = &c.Sender().UserID
	default:
		return opts, errors.New("maxibot: cannot determine chat for this update")
	}
	return opts, nil
}

// Reply quotes the current message.
func (c Context) Reply(text string) error {
	_, err := c.ReplyBody(Text(text))
	return err
}

// Answer acknowledges a callback with an optional notification.
func (c Context) Answer(notification string) error {
	return c.answer(CallbackAnswer{Notification: notification})
}

func (c Context) answer(answer CallbackAnswer) error {
	if c.update.Callback == nil {
		return errors.New("maxibot: missing callback")
	}
	return c.bot.AnswerCallback(c.ctx, c.update.Callback.CallbackID, answer)
}
