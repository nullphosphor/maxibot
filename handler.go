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
	return b.register(route{"command", command}, handler)
}

type route struct{ kind, key string }

// On registers an event fallback, including for future MAX event types.
func (b *Bot) On(event string, handler HandlerFunc) error {
	return b.register(route{"event", event}, handler)
}

// OnCallback matches an exact inline button payload.
func (b *Bot) OnCallback(payload string, handler HandlerFunc) error {
	return b.register(route{"callback", payload}, handler)
}

func (b *Bot) register(r route, handler HandlerFunc) error {
	if r.key == "" || handler == nil {
		return errors.New("maxibot: route and handler are required")
	}
	handler, err := b.wrapHandler(handler)
	if err != nil {
		return err
	}
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()
	if b.handlers == nil {
		b.handlers = make(map[route]HandlerFunc)
	}
	if _, ok := b.handlers[r]; ok {
		return errors.New("maxibot: " + r.kind + " already registered: " + r.key)
	}
	b.handlers[r] = handler
	return nil
}

const (
	MessageCreated  = "message_created"
	MessageEdited   = "message_edited"
	MessageRemoved  = "message_removed"
	MessageCallback = "message_callback"
	BotStarted      = "bot_started"
	BotStopped      = "bot_stopped"
)

// Dispatch runs at most one handler. Specific commands and callbacks take
// precedence over On. New messages from bots are ignored to prevent loops.
func (b *Bot) Dispatch(ctx context.Context, update Update) error {
	c := b.NewContext(ctx, update)
	var match route
	switch update.UpdateType {
	case MessageCreated:
		if sender := c.Sender(); sender == nil || sender.IsBot {
			return nil
		}
		command := c.Text()
		if strings.HasPrefix(command, "/") {
			if i := strings.IndexFunc(command, unicode.IsSpace); i >= 0 {
				command = command[:i]
			}
			match = route{"command", command}
		}
	case MessageCallback:
		if update.Callback != nil {
			match = route{"callback", update.Callback.Payload}
		}
	}
	b.handlersMu.RLock()
	handler := b.handlers[match]
	if handler == nil {
		handler = b.handlers[route{"event", update.UpdateType}]
	}
	b.handlersMu.RUnlock()
	if handler == nil {
		return nil
	}
	return handler(c)
}
