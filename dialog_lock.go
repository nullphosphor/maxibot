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

// Only idle slots with no owners or waiters go back into the pool.
// Slots retain neither a user ID nor a reference to a Bot.
var idleDialogs = sync.Pool{New: func() any {
	return &dialogLock{occupied: make(chan struct{}, 1)}
}}

func (d *dialogLocks) acquire(ctx context.Context, key StateKey) (*dialogLock, error) {
	d.mu.Lock()
	if d.active == nil {
		d.active = make(map[StateKey]*dialogLock)
	}
	l := d.active[key]
	if l == nil {
		l = idleDialogs.Get().(*dialogLock)
		d.active[key] = l
	}
	l.refs++
	d.mu.Unlock()
	select {
	case l.occupied <- struct{}{}:
		return l, nil
	case <-ctx.Done():
		d.drop(key, l)
		return nil, ctx.Err()
	}
}

func (d *dialogLocks) unlock(key StateKey, l *dialogLock) {
	<-l.occupied
	d.drop(key, l)
}

func (d *dialogLocks) drop(key StateKey, l *dialogLock) {
	d.mu.Lock()
	l.refs--
	if l.refs == 0 {
		delete(d.active, key)
		idleDialogs.Put(l)
	}
	d.mu.Unlock()
}
