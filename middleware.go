package maxibot

import "errors"

// MiddlewareFunc wraps a handler. Return without calling next to stop dispatch.
type MiddlewareFunc func(next HandlerFunc) HandlerFunc

// Use adds middleware to subsequently registered routes in registration order.
// Call Use before Handle to cover all commands.
func (b *Bot) Use(middleware ...MiddlewareFunc) error {
	for _, m := range middleware {
		if m == nil {
			return errors.New("maxibot: middleware is required")
		}
	}
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()
	b.middleware = append(b.middleware, middleware...)
	return nil
}

// wrapHandler builds the chain once, outside the registry lock.
func (b *Bot) wrapHandler(handler HandlerFunc, local []MiddlewareFunc) (HandlerFunc, error) {
	b.handlersMu.RLock()
	global := b.middleware
	b.handlersMu.RUnlock()

	for _, chain := range [][]MiddlewareFunc{local, global} {
		for i := len(chain) - 1; i >= 0; i-- {
			if chain[i] == nil {
				return nil, errors.New("maxibot: nil middleware")
			}
			handler = chain[i](handler)
			if handler == nil {
				return nil, errors.New("maxibot: middleware returned a nil handler")
			}
		}
	}
	return handler, nil
}
