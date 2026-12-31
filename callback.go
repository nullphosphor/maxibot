package maxibot

import "strings"

// OnCallbackPrefix matches a dynamic payload such as "page:2". An exact
// OnCallback match wins, followed by the longest matching prefix.
func (b *Bot) OnCallbackPrefix(prefix string, h HandlerFunc) error {
	return b.register(route{"callback_prefix", prefix}, h)
}

// OnCallbackPrefix applies the group's middleware to a prefix handler.
func (g *Group) OnCallbackPrefix(prefix string, h HandlerFunc) error {
	return g.bot.register(route{"callback_prefix", prefix}, h, g.chain...)
}

// CallbackData returns the payload suffix for prefix handlers, or the entire
// payload for exact and fallback handlers. Treat it as untrusted input.
func (c Context) CallbackData() string {
	if c.update.Callback == nil {
		return ""
	}
	return strings.TrimPrefix(c.update.Callback.Payload, c.callbackPrefix)
}

// AnswerWithMessage acknowledges a click and replaces the button's message
// in one request. Pass an empty notification to skip the popup.
func (c Context) AnswerWithMessage(body NewMessageBody, notification string) error {
	return c.answer(CallbackAnswer{Message: &body, Notification: notification})
}
