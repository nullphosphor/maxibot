package maxibot

import "errors"

// ErrNoChatID means that the update does not identify a chat.
var ErrNoChatID = errors.New("maxibot: missing chat ID")

// ChatID resolves the message destination first, then the event chat.
// It performs no API request and never substitutes a user ID.
func (c Context) ChatID() (int64, error) {
	if msg := c.Message(); msg != nil && msg.Recipient.ChatID != nil {
		return *msg.Recipient.ChatID, nil
	}
	if c.update.ChatID != nil {
		return *c.update.ChatID, nil
	}
	return 0, ErrNoChatID
}

// Chat fetches current metadata for the event's chat.
func (c Context) Chat() (*Chat, error) {
	id, err := c.ChatID()
	if err != nil {
		return nil, err
	}
	return c.bot.GetChat(c.ctx, id)
}

// SenderMember fetches the event actor's membership, including for callbacks.
func (c Context) SenderMember() (*ChatMember, error) {
	id, err := c.ChatID()
	if err != nil {
		return nil, err
	}
	sender := c.Sender()
	if sender == nil || sender.UserID == 0 {
		return nil, errors.New("maxibot: missing sender")
	}
	return c.bot.GetMember(c.ctx, id, sender.UserID)
}

// Typing signals that the bot is composing a response.
func (c Context) Typing() error {
	id, err := c.ChatID()
	if err != nil {
		return err
	}
	return c.bot.SendChatAction(c.ctx, id, Typing)
}

// Pin pins the message associated with the current event.
func (c Context) Pin(notify bool) error {
	id, err := c.ChatID()
	if err != nil {
		return err
	}
	msg := c.Message()
	if msg == nil || msg.Body == nil {
		return errors.New("maxibot: missing message ID")
	}
	return c.bot.PinMessage(c.ctx, id, msg.Body.MID, notify)
}

// Unpin clears the chat's current pin.
func (c Context) Unpin() error {
	id, err := c.ChatID()
	if err != nil {
		return err
	}
	return c.bot.UnpinMessage(c.ctx, id)
}
