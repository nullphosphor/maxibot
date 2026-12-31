package maxibot

import (
	"context"
	"sync"
)

// Serialize concurrent webhook deliveries for one dialog within this bot.
// References include waiters so a key cannot acquire two different locks.
type dialogLocks struct {
	mu     sync.Mutex
	active map[StateKey]*dialogLock
}
type dialogLock struct {
	occupied chan struct{}
	refs     int
}

func (d *dialogLocks) acquire(ctx context.Context, key StateKey) (func(), error) {
	d.mu.Lock()
	if d.active == nil {
		d.active = make(map[StateKey]*dialogLock)
	}
	l := d.active[key]
	if l == nil {
		l = &dialogLock{occupied: make(chan struct{}, 1)}
		d.active[key] = l
	}
	l.refs++
	d.mu.Unlock()
	release := func() {
		d.mu.Lock()
		l.refs--
		if l.refs == 0 {
			delete(d.active, key)
		}
		d.mu.Unlock()
	}
	select {
	case l.occupied <- struct{}{}:
		return func() { <-l.occupied; release() }, nil
	case <-ctx.Done():
		release()
		return nil, ctx.Err()
	}
}
