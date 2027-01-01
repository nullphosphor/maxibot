package maxibot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func workerBot(t *testing.T, events ...Update) *Bot {
	t.Helper()
	marker := int64(42)
	data, err := json.Marshal(UpdateList{Updates: events, Marker: &marker})
	require.NoError(t, err)
	called := false
	return pollingBot(t, func(r *http.Request) (*http.Response, error) {
		if called {
			return pollResponse(401, "")
		}
		called = true
		return pollResponse(200, string(data))
	})
}

func TestWorkersOrderAndCheckpoint(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var events []Update
		for i := range 20 {
			for user := range 8 {
				u := dialogMessage(int64(user+1), int64(i+1), "x")
				u.Timestamp = int64(i)
				events = append(events, u)
			}
		}
		bot := workerBot(t, events...)
		var active, peak atomic.Int32
		var mu sync.Mutex
		got := make(map[int64][]int64)
		require.NoError(t, bot.On(MessageCreated, func(c Context) error {
			n := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
			}
			time.Sleep(time.Millisecond)
			mu.Lock()
			defer mu.Unlock()
			id := c.Sender().UserID
			got[id] = append(got[id], c.Update().Timestamp)
			return nil
		}))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		saved := false
		err := bot.StartConcurrent(ctx, WorkerOptions{Workers: 3, PollOptions: PollOptions{SaveMarker: func(_ context.Context, m int64) error {
			require.Zero(t, active.Load())
			require.Equal(t, int64(42), m)
			require.Len(t, got, 8)
			for _, ids := range got {
				require.Len(t, ids, 20)
				for i, id := range ids {
					require.Equal(t, int64(i), id)
				}
			}
			saved = true
			cancel()
			return nil
		}}})
		require.NoError(t, err)
		require.True(t, saved)
		require.Equal(t, int32(3), peak.Load())
	})
}

func TestWorkersFailure(t *testing.T) {
	b := workerBot(t, commandUpdate("/boom"), commandUpdate("/next"))
	require.NoError(t, b.Handle("/boom", func(Context) error { panic("private") }))
	var ran bool
	require.NoError(t, b.Handle("/next", func(Context) error { ran = true; return nil }))
	opts := WorkerOptions{Workers: 2, PollOptions: PollOptions{SaveMarker: func(context.Context, int64) error { ran = true; return nil }}}
	require.ErrorIs(t, b.StartConcurrent(t.Context(), opts), ErrHandlerPanic)
	require.False(t, ran)
	require.Error(t, b.StartConcurrent(t.Context(), WorkerOptions{}))
}

func TestWorkersGrace(t *testing.T) {
	for _, grace := range []time.Duration{0, time.Second, 3 * time.Second} {
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			b := workerBot(t, commandUpdate("/work"), commandUpdate("/work"))
			var calls int
			var completed bool
			require.NoError(t, b.Handle("/work", func(c Context) error {
				calls++
				cancel()
				select {
				case <-time.After(2 * time.Second):
					completed = true
					return nil
				case <-c.Context().Done():
					return c.Context().Err()
				}
			}))
			start := time.Now()
			err := b.StartConcurrent(ctx, WorkerOptions{Workers: 1, ShutdownTimeout: grace})
			require.NoError(t, err)
			require.Equal(t, 1, calls)
			require.Equal(t, grace > 2*time.Second, completed)
			require.Equal(t, min(grace, 2*time.Second), time.Since(start))
		})
	}
}

func TestPreMentionAndHandlerHooks(t *testing.T) {
	b := &Bot{}
	var order []string
	wrap := func(name string) MiddlewareFunc {
		return func(next HandlerFunc) HandlerFunc {
			return func(c Context) error { order = append(order, name); c.Set("actor", c.Sender().UserID); return next(c) }
		}
	}
	require.NoError(t, b.Pre(wrap("pre")))
	require.NoError(t, b.Pre(StripBotMention("@MyBot")))
	require.NoError(t, b.Use(wrap("global")))
	failure := errors.New("handler failure")
	require.NoError(t, b.Group(wrap("group")).HandleWith("/go", func(c Context) error {
		order = append(order, c.Text())
		require.Equal(t, []string{"test"}, c.Args())
		return failure
	}, wrap("local")))
	b.OnError(func(c Context, err error) {
		require.ErrorIs(t, err, failure)
		require.Equal(t, int64(1), c.Get("actor"))
		order = append(order, "error")
	})
	for _, text := range []string{"@mybot /go test", "/go@MYBOT test"} {
		order = nil
		u := commandUpdate(text)
		u.Message.Recipient.ChatType = ChatTypeChat
		require.ErrorIs(t, b.Dispatch(t.Context(), u), failure)
		require.Equal(t, text, *u.Message.Body.Text)
		require.Equal(t, []string{"pre", "global", "group", "local", "/go test", "error"}, order)
	}
	u := commandUpdate("@other /go test")
	u.Message.Recipient.ChatType = ChatTypeChat
	require.NoError(t, b.Dispatch(t.Context(), u))
	require.NoError(t, b.Dispatch(t.Context(), commandUpdate("@mybot /go test")))
	require.Nil(t, b.NewContext(t.Context(), u).Get("actor"))
	require.Error(t, b.Pre(StripBotMention("")))
	require.Error(t, b.HandleWith("/nil", func(Context) error { return nil }, nil))
	b.OnError(func(Context, error) { panic("private") })
	err := b.Dispatch(t.Context(), commandUpdate("/go test"))
	require.ErrorIs(t, err, failure)
	require.ErrorIs(t, err, ErrHandlerPanic)
	require.NotContains(t, err.Error(), "private")
}

func TestSingleWorkerPreservesPageOrder(t *testing.T) {
	events := []Update{dialogMessage(1, 1, "a"), dialogMessage(2, 1, "b"), dialogMessage(1, 1, "c")}
	b := workerBot(t, events...)
	var got string
	require.NoError(t, b.On(MessageCreated, func(c Context) error { got += c.Text(); return nil }))
	require.ErrorIs(t, b.StartConcurrent(t.Context(), WorkerOptions{Workers: 1}), ErrUnauthorized)
	require.Equal(t, "abc", got)
}
