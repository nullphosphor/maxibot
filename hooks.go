package maxibot

import (
	"errors"
	"slices"
	"strings"
	"unicode"
)

type dispatchHooks struct {
	before HandlerFunc
	report func(Context, error)
}

// Writers hold handlersMu. A dispatch only needs one atomic snapshot.
func (b *Bot) currentHooks() dispatchHooks {
	if h := b.hooks.Load(); h != nil {
		return *h
	}
	return dispatchHooks{}
}

// OnError installs a dispatch error observer. It receives the original context
// and may run concurrently. Errors still propagate to the caller. Nil disables it.
func (b *Bot) OnError(report func(Context, error)) {
	b.handlersMu.Lock()
	h := b.currentHooks()
	h.report = report
	b.hooks.Store(&h)
	b.handlersMu.Unlock()
}

// Pre runs before routing, including filters, for every update. Register
// during setup. Each call rebuilds the pre-routing chain in registration order.
func (b *Bot) Pre(chain ...MiddlewareFunc) error {
	// Build outside the registry lock so user factories can inspect the bot.
	for {
		b.handlersMu.RLock()
		prev := b.pre
		b.handlersMu.RUnlock()
		all := append(slices.Clone(prev), chain...)
		next := HandlerFunc(b.dispatch)
		for i := len(all) - 1; i >= 0; i-- {
			if all[i] == nil {
				return errors.New("maxibot: nil pre middleware")
			}
			next = all[i](next)
			if next == nil {
				return errors.New("maxibot: pre middleware returned nil")
			}
		}
		b.handlersMu.Lock()
		if len(prev) == len(b.pre) {
			b.pre = all
			h := b.currentHooks()
			h.before = next
			b.hooks.Store(&h)
			b.handlersMu.Unlock()
			return nil
		}
		b.handlersMu.Unlock()
	}
}

// HandleWith registers middleware for this command only, inside global middleware.
func (b *Bot) HandleWith(command string, h HandlerFunc, m ...MiddlewareFunc) error {
	return b.handle(command, h, m)
}

// HandleWith applies local middleware inside the group's middleware.
func (g *Group) HandleWith(command string, h HandlerFunc, m ...MiddlewareFunc) error {
	return g.bot.handle(command, h, slices.Concat(g.chain, m))
}

// StripBotMention removes a leading @username or /command@username suffix
// in group messages for the specified bot only. Install with Bot.Pre.
func StripBotMention(username string) MiddlewareFunc {
	name := strings.TrimPrefix(strings.TrimSpace(username), "@")
	if !linkName.MatchString(name) {
		return nil
	}
	return func(next HandlerFunc) HandlerFunc {
		return func(c Context) error {
			if c.Update().UpdateType == MessageCreated && c.Message() != nil && c.Message().Recipient.ChatType == ChatTypeChat {
				text := c.Text()
				split := strings.IndexFunc(text, unicode.IsSpace)
				if split < 0 {
					split = len(text)
				}
				word, rest := text[:split], text[split:]
				if strings.EqualFold(word, "@"+name) {
					c = c.WithText(strings.TrimLeftFunc(rest, unicode.IsSpace))
				} else if cmd, target, ok := strings.Cut(word, "@"); ok && strings.HasPrefix(cmd, "/") && strings.EqualFold(target, name) {
					c = c.WithText(cmd + rest)
				}
			}
			return next(c)
		}
	}
}
