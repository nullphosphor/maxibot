package maxibot

import (
	"container/list"
	"context"
	"errors"
	"sync"
	"time"
)

type requestGate struct {
	slot     chan struct{}
	interval time.Duration
	next     time.Time
}

// SetRequestLimit spaces API request starts across this bot, including polls
// and retries. Zero disables pacing. Existing waiters keep their old limit.
// Configure each clone separately. External file transfers are excluded.
func (b *Bot) SetRequestLimit(perSecond int) error {
	if perSecond < 0 || perSecond > 1_000_000_000 {
		return errors.New("maxibot: invalid requests per second")
	}
	if perSecond == 0 {
		b.requestLimit.Store(nil)
		return nil
	}
	n := time.Duration(perSecond)
	b.requestLimit.Store(&requestGate{slot: make(chan struct{}, 1), interval: (time.Second + n - 1) / n})
	return nil
}

func (g *requestGate) wait(ctx context.Context) error {
	if g == nil {
		return nil
	}
	select {
	case g.slot <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-g.slot }()
	if d := time.Until(g.next); d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	g.next = time.Now().Add(g.interval)
	return nil
}

type deliveryKey struct {
	chat          int64
	mid, callback string
}
type delivery struct {
	key     deliveryKey
	done    chan struct{}
	expires time.Time
}
type deliveries struct {
	mu        sync.Mutex
	entries   map[deliveryKey]*delivery
	completed list.List
	limit     int
	ttl       time.Duration
}

// ErrDeliveryCapacity means every deduplication slot is in use by a running handler.
var ErrDeliveryCapacity = errors.New("maxibot: concurrent delivery capacity exhausted")

// Deduplicate skips successful message_created and message_callback deliveries
// with stable IDs. Register via Pre before serving. The in-memory window is
// local to this chain. Nonpositive arguments return nil.
func Deduplicate(ttl time.Duration, capacity int) MiddlewareFunc {
	if ttl <= 0 || capacity <= 0 {
		return nil
	}
	return func(next HandlerFunc) HandlerFunc {
		d := &deliveries{entries: make(map[deliveryKey]*delivery), limit: capacity, ttl: ttl}
		return func(c Context) error {
			var key deliveryKey
			switch c.update.UpdateType {
			case MessageCreated:
				key.mid = c.MessageID()
				key.chat, _ = c.ChatID()
			case MessageCallback:
				if cb := c.update.Callback; cb != nil {
					key.callback = cb.CallbackID
				}
			}
			if key.mid == "" && key.callback == "" {
				return next(c)
			}
			for {
				entry, wait, err := d.acquire(key)
				if wait != nil {
					select {
					case <-wait.done:
						if !wait.expires.IsZero() {
							return nil
						}
						continue
					case <-c.ctx.Done():
						return c.ctx.Err()
					}
				}
				if entry == nil {
					return err
				}
				ok := false
				defer func() { d.finish(entry, ok) }()
				err = next(c)
				ok = err == nil
				return err
			}
		}
	}
}

func (d *deliveries) acquire(key deliveryKey) (*delivery, *delivery, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	for d.completed.Len() > 0 && !now.Before(d.completed.Front().Value.(*delivery).expires) {
		d.evict()
	}
	if prev := d.entries[key]; prev != nil {
		if !prev.expires.IsZero() {
			return nil, nil, nil
		}
		return nil, prev, nil
	}
	if len(d.entries) == d.limit {
		if d.completed.Len() == 0 {
			return nil, nil, ErrDeliveryCapacity
		}
		d.evict()
	}
	e := &delivery{key: key, done: make(chan struct{})}
	d.entries[key] = e
	return e, nil, nil
}

func (d *deliveries) evict() {
	e := d.completed.Remove(d.completed.Front()).(*delivery)
	delete(d.entries, e.key)
}

func (d *deliveries) finish(e *delivery, success bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if success {
		e.expires = time.Now().Add(d.ttl)
		d.completed.PushBack(e)
	} else {
		delete(d.entries, e.key)
	}
	close(e.done)
}
