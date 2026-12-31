package maxibot

import (
	"context"
	"maps"
	"sync"
	"time"
)

type entry struct {
	state   State
	expires time.Time
}
type memoryStore struct {
	mu      sync.Mutex
	entries map[StateKey]entry
	ttl     time.Duration
	sweep   time.Time
}

// NewMemoryStore creates an isolated store. Positive TTLs expire after the
// last write. Expired entries are reclaimed lazily without background tasks.
func NewMemoryStore(ttl time.Duration) StateStore {
	return &memoryStore{entries: make(map[StateKey]entry), ttl: ttl}
}

func (m *memoryStore) Load(ctx context.Context, key StateKey) (State, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return State{}, err
	}
	e, ok := m.entries[key]
	if ok && m.ttl > 0 && !time.Now().Before(e.expires) {
		delete(m.entries, key)
		return State{}, nil
	}
	e.state.Data = maps.Clone(e.state.Data)
	return e.state, nil
}

func (m *memoryStore) Save(ctx context.Context, key StateKey, s State) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.Name == "" {
		delete(m.entries, key)
		return nil
	}
	now := time.Now()
	if m.ttl > 0 && !now.Before(m.sweep) {
		maps.DeleteFunc(m.entries, func(_ StateKey, e entry) bool { return !now.Before(e.expires) })
		m.sweep = now.Add(max(m.ttl, time.Minute))
	}
	s.Data = maps.Clone(s.Data)
	m.entries[key] = entry{s, now.Add(m.ttl)}
	return nil
}
