package maxibot

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dialogMessage(user, chat int64, text string) Update {
	u := commandUpdate(text)
	u.Message.Sender.UserID = user
	u.Message.Recipient = Recipient{ChatType: ChatTypeDialog, ChatID: &chat}
	return u
}

func TestDialogRoutes(t *testing.T) {
	b := &Bot{}
	ctx := t.Context()
	var events []string
	require.NoError(t, b.Handle("/start", func(c Context) error { return c.SetState("name", nil) }))
	require.NoError(t, b.Handle("/cancel", func(c Context) error { return c.ClearState() }))
	require.NoError(t, b.On(MessageCreated, func(c Context) error { events = append(events, "fallback"); return nil }))
	require.NoError(t, b.OnState("name", func(c Context) error {
		events = append(events, "name")
		return c.SetState("confirm", map[string]string{"name": c.Text()})
	}))
	require.NoError(t, b.OnState("confirm", func(c Context) error {
		state, err := c.State()
		require.NoError(t, err)
		events = append(events, state.Data["name"])
		return c.ClearState()
	}))
	for _, u := range []Update{
		dialogMessage(1, 1, "/start"), dialogMessage(2, 1, "other user"), dialogMessage(1, 2, "other chat"),
		dialogMessage(1, 1, "/unknown"), dialogMessage(1, 1, "Ира"), dialogMessage(1, 1, "yes"),
		dialogMessage(1, 1, "done"), dialogMessage(1, 1, "/start"), dialogMessage(1, 1, "/cancel"), dialogMessage(1, 1, "done"),
	} {
		require.NoError(t, b.Dispatch(ctx, u))
	}
	assert.Equal(t, []string{"fallback", "fallback", "fallback", "name", "Ира", "fallback", "fallback"}, events)
	assert.ErrorIs(t, b.NewContext(ctx, Update{}).SetState("x", nil), ErrNoConversation)
}

func TestMemorySnapshots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewMemoryStore(time.Minute)
		k := StateKey{1, 2}
		data := map[string]string{"a": "b"}
		ctx := t.Context()
		require.NoError(t, s.Save(ctx, k, State{"city", data}))
		data["a"] = "changed"
		got, err := s.Load(ctx, k)
		require.NoError(t, err)
		assert.Equal(t, "b", got.Data["a"])
		delete(got.Data, "a")
		got, err = s.Load(ctx, k)
		require.NoError(t, err)
		assert.Equal(t, "b", got.Data["a"])
		time.Sleep(time.Minute)
		got, err = s.Load(ctx, k)
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}

func TestConcurrentDialog(t *testing.T) {
	b := &Bot{}
	ctx := t.Context()
	u := dialogMessage(1, 2, "answer")
	c := b.NewContext(ctx, u)
	require.NoError(t, c.SetState("step", nil))
	var count int
	require.NoError(t, b.OnState("step", func(c Context) error {
		count++
		return c.ClearState()
	}))
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() { assert.NoError(t, b.Dispatch(ctx, u)) })
	}
	wg.Wait()
	assert.Equal(t, 1, count)
	assert.Empty(t, b.dialogs.active)
}

func TestDialogWaitCancellation(t *testing.T) {
	var locks dialogLocks
	key := StateKey{1, 1}
	slot, err := locks.acquire(t.Context(), key)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = locks.acquire(ctx, key)
	require.ErrorIs(t, err, context.Canceled)
	locks.unlock(key, slot)
	assert.Empty(t, locks.active)
}
