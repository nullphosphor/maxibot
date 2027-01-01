package maxibot

import (
	"maps"
	"slices"
)

// Clone copies the registered routes and hooks into a new bot with the
// supplied settings. Credentials, client and state store are not inherited.
// Handler and middleware closures (including captured state) are shared.
// Pre middleware is rebuilt against the new dispatcher.
func (b *Bot) Clone(settings Settings) (*Bot, error) {
	dst, err := NewBot(settings)
	if err != nil {
		return nil, err
	}
	b.handlersMu.RLock()
	dst.handlers = maps.Clone(b.handlers)
	dst.messageRoutes = slices.Clone(b.messageRoutes)
	dst.callbackPrefixes = slices.Clone(b.callbackPrefixes)
	dst.middleware = slices.Clone(b.middleware)
	dst.hasStates = b.hasStates
	pre := slices.Clone(b.pre)
	report := b.currentHooks().report
	b.handlersMu.RUnlock()
	dst.retry.Store(b.retry.Load())
	dst.OnError(report)
	if len(pre) > 0 {
		if err := dst.Pre(pre...); err != nil {
			return nil, err
		}
	}
	return dst, nil
}
