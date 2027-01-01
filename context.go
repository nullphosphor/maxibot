package maxibot

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
)

// Context binds a single update to the bot that received it.
type Context struct {
	values         *atomic.Pointer[sync.Map]
	callbackPrefix string
	ctx            context.Context
	bot            *Bot
	update         Update
}

// NewContext creates a context for handling one update.
// The supplied context controls cancellation and deadlines for Send.
func (b *Bot) NewContext(ctx context.Context, update Update) Context {
	return Context{values: new(atomic.Pointer[sync.Map]), ctx: ctx, bot: b, update: update}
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

// Set shares a value with downstream middleware and handlers of this update.
// Map access is concurrent-safe. Synchronize mutations of stored objects separately.
func (c Context) Set(key string, value any) {
	m := c.values.Load()
	if m == nil {
		m = new(sync.Map)
		if !c.values.CompareAndSwap(nil, m) {
			m = c.values.Load()
		}
	}
	m.Store(key, value)
}

// Get returns a value from this dispatch, or nil when the key is missing.
func (c Context) Get(key string) any {
	if c.values == nil {
		return nil
	}
	m := c.values.Load()
	if m == nil {
		return nil
	}
	v, _ := m.Load(key)
	return v
}

// WithText returns a shallow copy with replacement message text for routing.
// The original update and Raw are unchanged. Messages without a body are left alone.
func (c Context) WithText(text string) Context {
	if c.Message() == nil || c.Message().Body == nil {
		return c
	}
	msg := *c.Message()
	body := *msg.Body
	body.Text = &text
	msg.Body = &body
	c.update.Message = &msg
	return c
}
