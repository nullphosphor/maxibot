package maxibot

import "errors"

// MessageID returns the message identifier, including on removal events.
func (c Context) MessageID() string {
	if msg := c.Message(); msg != nil && msg.Body != nil && msg.Body.MID != "" {
		return msg.Body.MID
	}
	if c.isComment() && c.update.CommentID != "" {
		return c.update.CommentID
	}
	return c.update.MessageID
}

// Edit updates the current message or comment. MAX enforces edit permissions.
// Scheduled posts require EditScheduledMessage with an explicit time.
func (c Context) Edit(body NewMessageBody) error {
	switch c.update.UpdateType {
	case MessageCreated, MessageEdited, MessageCallback:
		return c.bot.EditMessage(c.ctx, c.MessageID(), body)
	case CommentCreated, CommentEdited:
		return c.bot.EditComment(c.ctx, c.commentPost(), c.MessageID(), body)
	default:
		return errors.New("maxibot: this event has no editable message")
	}
}

// Delete removes the current message, comment or pending scheduled post.
// Check the actor's permissions before exposing this to users.
func (c Context) Delete() error {
	switch c.update.UpdateType {
	case MessageCreated, MessageEdited, MessageCallback:
		return c.bot.DeleteMessage(c.ctx, c.MessageID())
	case CommentCreated, CommentEdited:
		return c.bot.DeleteComment(c.ctx, c.commentPost(), c.MessageID())
	case ScheduledMessageCreated, ScheduledMessageEdited:
		return c.bot.DeleteScheduledMessage(c.ctx, c.MessageID())
	default:
		return errors.New("maxibot: this event has no deletable message")
	}
}

// ForwardTo forwards the current published message to one explicit recipient.
func (c Context) ForwardTo(to SendMessageOptions) (*Message, error) {
	switch c.update.UpdateType {
	case MessageCreated, MessageEdited, MessageCallback:
	default:
		return nil, errors.New("maxibot: only published messages can be forwarded")
	}
	mid := c.MessageID()
	if mid == "" {
		return nil, errors.New("maxibot: missing message ID")
	}
	return c.bot.SendMessage(c.ctx, to, NewMessageBody{Link: &NewMessageLink{Type: MessageLinkTypeForward, MID: mid}})
}
