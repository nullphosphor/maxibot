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
	return b.handle(command, handler, nil)
}
func validCommand(command string) bool {
	return len(command) > 1 && command[0] == '/' && strings.IndexFunc(command, unicode.IsSpace) < 0
}

func (b *Bot) handle(command string, handler HandlerFunc, chain []MiddlewareFunc) error {
	if !validCommand(command) {
		return errors.New("maxibot: expected a slash command without whitespace")
	}
	return b.register(route{"command", command}, handler, chain...)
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

func (b *Bot) register(r route, handler HandlerFunc, local ...MiddlewareFunc) error {
	if r.key == "" || handler == nil {
		return errors.New("maxibot: route and handler are required")
	}
	handler, err := b.wrapHandler(handler, local)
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
	if r.kind == "state" {
		b.hasStates = true
	}
	if r.kind == "callback_prefix" {
		b.callbackPrefixes = append(b.callbackPrefixes, r.key)
	}
	b.handlers[r] = handler
	return nil
}

const (
	MessageCreated             = "message_created"
	MessageEdited              = "message_edited"
	MessageRemoved             = "message_removed"
	MessageCallback            = "message_callback"
	BotStarted                 = "bot_started"
	BotStopped                 = "bot_stopped"
	BotAdded                   = "bot_added"
	BotRemoved                 = "bot_removed"
	ChatTitleChanged           = "chat_title_changed"
	DialogCleared              = "dialog_cleared"
	DialogMuted                = "dialog_muted"
	DialogUnmuted              = "dialog_unmuted"
	DialogRemoved              = "dialog_removed"
	UserAdded                  = "user_added"
	UserRemoved                = "user_removed"
	BotAdminPermissionsChanged = "bot_admin_permissions_changed"
)

// Dispatch runs at most one handler. Specific commands and callbacks take
// precedence over On. New messages from bots are ignored to prevent loops.
// Panics in this goroutine become ErrHandlerPanic. OnError observes failures.
func (b *Bot) Dispatch(ctx context.Context, update Update) (err error) {
	c := b.NewContext(ctx, update)
	hooks := b.currentHooks()
	defer func() {
		if recover() != nil {
			err = ErrHandlerPanic
		}
		if err != nil && hooks.report != nil {
			defer func() {
				if recover() != nil {
					err = errors.Join(err, ErrHandlerPanic)
				}
			}()
			hooks.report(c, err)
		}
	}()
	if hooks.before != nil {
		return hooks.before(c)
	}
	return b.dispatch(c)
}

func (b *Bot) dispatch(c Context) error {
	ctx, update := c.ctx, c.update
	var match route
	switch update.UpdateType {
	case CommentCreated, CommentEdited:
		if msg := c.Message(); msg != nil && msg.Sender != nil && msg.Sender.IsBot {
			return nil
		}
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
	if handler == nil && match.kind == "callback" {
		for _, prefix := range b.callbackPrefixes {
			if len(prefix) > len(c.callbackPrefix) && strings.HasPrefix(match.key, prefix) {
				c.callbackPrefix = prefix
				handler = b.handlers[route{"callback_prefix", prefix}]
			}
		}
	}
	var fallback HandlerFunc
	if handler == nil {
		fallback = b.handlers[route{"event", update.UpdateType}]
	}
	filters := b.messageRoutes
	states := b.hasStates
	b.handlersMu.RUnlock()
	if states {
		if key, err := c.stateKey(); err == nil {
			slot, err := b.dialogs.acquire(ctx, key)
			if err != nil {
				return err
			}
			defer b.dialogs.unlock(key, slot)
			if err := ctx.Err(); err != nil {
				return err
			}
			if handler == nil && update.UpdateType == MessageCreated && match.kind != "command" {
				state, err := c.State()
				if err != nil {
					return err
				}
				b.handlersMu.RLock()
				handler = b.handlers[route{"state", state.Name}]
				b.handlersMu.RUnlock()
			}
		}
	}
	if handler == nil && update.UpdateType == MessageCreated {
		for _, r := range filters {
			if r.match(c) {
				handler = r.handle
				break
			}
		}
	}
	if handler == nil {
		handler = fallback
	}
	if handler == nil {
		return nil
	}
	return handler(c)
}

// OnState handles non-command messages at a conversation step.
// Slash commands bypass state handlers so /cancel is always reachable.
func (b *Bot) OnState(name string, handler HandlerFunc) error {
	return b.register(route{"state", name}, handler)
}
