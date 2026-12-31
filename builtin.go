package maxibot

import (
	"errors"
	"log/slog"
	"maps"
	"sync"
	"time"
)

var ErrHandlerPanic = errors.New("maxibot: handler panicked")

// Recover catches handler panics. Supply a reporter for diagnostics.
// With a reporter the panic is acknowledged and Start continues. A nil
// reporter returns ErrHandlerPanic to the caller instead.
func Recover(report func(Context, any)) MiddlewareFunc {
	return func(next HandlerFunc) HandlerFunc {
		return func(c Context) (err error) {
			defer func() {
				if v := recover(); v != nil {
					if report != nil {
						report(c, v)
					} else {
						err = ErrHandlerPanic
					}
				}
			}()
			return next(c)
		}
	}
}

// Logger records timing and outcome without logging payloads or error text.
func Logger(logger *slog.Logger) MiddlewareFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next HandlerFunc) HandlerFunc {
		return func(c Context) error {
			start := time.Now()
			err := next(c)
			logger.InfoContext(c.Context(), "maxibot handler", "event", c.Update().UpdateType, "elapsed", time.Since(start), "failed", err != nil)
			return err
		}
	}
}

// RateLimit shares a fixed window per user across all routes using this
// instance. Excess events are dropped. Events without an actor pass through.
// Invalid limits return nil so Use rejects the configuration.
func RateLimit(limit int, window time.Duration) MiddlewareFunc {
	if limit <= 0 || window <= 0 {
		return nil
	}
	type bucket struct {
		count int
		until time.Time
	}
	var mu sync.Mutex
	var sweep time.Time
	seen := make(map[int64]bucket)
	allow := func(id int64) bool {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		if !now.Before(sweep) {
			maps.DeleteFunc(seen, func(_ int64, b bucket) bool { return !now.Before(b.until) })
			sweep = now.Add(max(window, time.Minute))
		}
		b := seen[id]
		if !now.Before(b.until) {
			b = bucket{until: now.Add(window)}
		}
		if b.count >= limit {
			return false
		}
		b.count++
		seen[id] = b
		return true
	}
	return func(next HandlerFunc) HandlerFunc {
		return func(c Context) error {
			if actor := c.Sender(); actor != nil && actor.UserID != 0 && !allow(actor.UserID) {
				return nil
			}
			return next(c)
		}
	}
}
