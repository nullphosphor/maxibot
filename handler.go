package maxibot

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

// HandlerFunc processes a single matching update.
type HandlerFunc func(Context) error

// Handle registers a case-sensitive slash command. Duplicate registrations
// return an error and leave the original handler in place.
func (b *Bot) Handle(command string, handler HandlerFunc) error {
	if len(command) < 2 || command[0] != '/' || strings.IndexFunc(command, unicode.IsSpace) >= 0 {
		return errors.New("maxibot: expected a slash command without whitespace")
	}
	if handler == nil {
		return errors.New("maxibot: handler is required")
	}
	handler, err := b.wrapHandler(handler)
	if err != nil {
		return err
	}
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()
	if b.handlers == nil {
		b.handlers = make(map[string]HandlerFunc)
	}
	if _, ok := b.handlers[command]; ok {
		return errors.New("maxibot: command already registered: " + command)
	}
	b.handlers[command] = handler
	return nil
}

// Dispatch runs the matching handler synchronously for a new user message.
// The first word selects the command. Context.Text retains all arguments.
// Unmatched events are ignored.
func (b *Bot) Dispatch(ctx context.Context, update Update) error {
	if update.UpdateType != "message_created" {
		return nil
	}
	c := b.NewContext(ctx, update)
	if sender := c.Sender(); sender == nil || sender.IsBot {
		return nil
	}
	command := c.Text()
	if !strings.HasPrefix(command, "/") {
		return nil
	}
	if i := strings.IndexFunc(command, unicode.IsSpace); i >= 0 {
		command = command[:i]
	}
	b.handlersMu.RLock()
	handler := b.handlers[command]
	b.handlersMu.RUnlock()
	if handler == nil {
		return nil
	}
	return handler(c)
}
