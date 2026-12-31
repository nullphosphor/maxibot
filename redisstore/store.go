// Package redisstore persists maxibot conversations using go-redis.
package redisstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/redis/go-redis/v9"
)

type store struct {
	client redis.Cmdable
	prefix string
	ttl    time.Duration
}

// New uses the caller's Redis client. Provide a unique prefix for each bot.
// Zero TTL retains state until ClearState. The caller owns the client.
func New(client redis.Cmdable, prefix string, ttl time.Duration) (maxi.StateStore, error) {
	if client == nil || prefix == "" || ttl < 0 {
		return nil, errors.New("redisstore: expected client, prefix and non-negative TTL")
	}
	return &store{client, prefix, ttl}, nil
}

func (s *store) key(k maxi.StateKey) string {
	return fmt.Sprintf("%s:%d:%d", s.prefix, k.ChatID, k.UserID)
}

func (s *store) Load(ctx context.Context, k maxi.StateKey) (maxi.State, error) {
	raw, err := s.client.Get(ctx, s.key(k)).Bytes()
	if errors.Is(err, redis.Nil) {
		return maxi.State{}, nil
	}
	if err != nil {
		return maxi.State{}, err
	}
	var state maxi.State
	if err := json.Unmarshal(raw, &state); err != nil {
		return maxi.State{}, err
	}
	return state, nil
}

func (s *store) Save(ctx context.Context, k maxi.StateKey, state maxi.State) error {
	if state.Name == "" {
		return s.client.Del(ctx, s.key(k)).Err()
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.key(k), raw, s.ttl).Err()
}
