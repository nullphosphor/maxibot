package redisstore

import (
	"os"
	"testing"
	"time"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestConfiguration(t *testing.T) {
	_, err := New(nil, "bot", time.Minute)
	require.Error(t, err)
}

func TestRedis(t *testing.T) {
	addr := os.Getenv("MAXIBOT_TEST_REDIS")
	if addr == "" {
		t.Skip("Set MAXIBOT_TEST_REDIS to an isolated Redis address")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	prefix := "maxibot:test:" + time.Now().Format("150405.000000000")
	a, err := New(client, prefix, time.Minute)
	require.NoError(t, err)
	b, err := New(client, prefix+":other", time.Minute)
	require.NoError(t, err)
	ctx := t.Context()
	key := maxi.StateKey{ChatID: -45, UserID: 12}
	state := maxi.State{Name: "city", Data: map[string]string{"name": "Ира"}}
	require.NoError(t, a.Save(ctx, key, state))
	ttl, err := client.TTL(ctx, prefix+":-45:12").Result()
	require.NoError(t, err)
	require.Positive(t, ttl)
	got, err := b.Load(ctx, key)
	require.NoError(t, err)
	require.Empty(t, got)
	got, err = a.Load(ctx, key)
	require.NoError(t, err)
	require.Equal(t, state, got)
	require.NoError(t, a.Save(ctx, key, maxi.State{}))
	got, err = a.Load(ctx, key)
	require.NoError(t, err)
	require.Empty(t, got)
}
