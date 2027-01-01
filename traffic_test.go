package maxibot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPacing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := make(chan time.Time, 3)
		b := pollingBot(t, func(*http.Request) (*http.Response, error) { calls <- time.Now(); return pollResponse(200, "{}") })
		require.Error(t, b.SetRequestLimit(-1))
		require.NoError(t, b.SetRequestLimit(2))
		run := func(ctx context.Context) error { return b.request(ctx, "GET", "/me", nil, nil, nil) }
		require.NoError(t, run(t.Context()))
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()
		require.ErrorIs(t, run(ctx), context.DeadlineExceeded)
		done := make(chan error, 2)
		for range 2 {
			go func() { done <- run(t.Context()) }()
		}
		require.NoError(t, <-done)
		require.NoError(t, <-done)
		last := <-calls
		for range 2 {
			now := <-calls
			require.Equal(t, 500*time.Millisecond, now.Sub(last))
			last = now
		}
		require.NoError(t, b.SetRequestLimit(0))
	})
}

func TestDeliveryWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := new(Bot)
		calls := 0
		h := Deduplicate(time.Second, 1)(func(c Context) error {
			calls++
			if calls == 1 {
				return errors.New("retry")
			}
			return nil
		})
		c := b.NewContext(t.Context(), Update{UpdateType: MessageCreated, MessageID: "x"})
		require.Error(t, h(c))
		require.NoError(t, h(c))
		require.NoError(t, h(c))
		require.Equal(t, 2, calls)
		time.Sleep(time.Second)
		require.NoError(t, h(c))
		cb := b.NewContext(t.Context(), Update{UpdateType: MessageCallback, Callback: &Callback{CallbackID: "x"}})
		require.NoError(t, h(cb))
		require.NoError(t, h(cb))
		require.NoError(t, h(c))
		require.Equal(t, 5, calls)
		c.update.MessageID = ""
		require.NoError(t, h(c))
		require.NoError(t, h(c))
		require.Equal(t, 7, calls)
	})
}

func TestDeliveryContention(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		done := make(chan error, 2)
		calls := 0
		h := Deduplicate(time.Minute, 1)(func(Context) error { calls++; <-release; return nil })
		c := new(Bot).NewContext(t.Context(), Update{UpdateType: MessageCreated, MessageID: "a"})
		for range 2 {
			go func() { done <- h(c) }()
		}
		synctest.Wait()
		other := c
		other.update.MessageID = "b"
		require.ErrorIs(t, h(other), ErrDeliveryCapacity)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		require.ErrorIs(t, h(new(Bot).NewContext(ctx, c.update)), context.Canceled)
		close(release)
		require.NoError(t, <-done)
		require.NoError(t, <-done)
		require.Equal(t, 1, calls)
	})
}

func TestDeliveryPanic(t *testing.T) {
	calls := 0
	h := Deduplicate(time.Minute, 1)(func(Context) error {
		calls++
		if calls == 1 {
			panic("boom")
		}
		return nil
	})
	c := new(Bot).NewContext(t.Context(), Update{UpdateType: MessageCreated, MessageID: "a"})
	require.Panics(t, func() { _ = h(c) })
	require.NoError(t, h(c))
	require.Equal(t, 2, calls)
}

func TestRedirectAndAmbiguousSecret(t *testing.T) {
	calls := 0
	b := pollingBot(t, func(*http.Request) (*http.Response, error) {
		calls++
		r, err := pollResponse(307, "{}")
		r.Header = http.Header{"Location": {"https://example.org"}}
		return r, err
	})
	var api *Error
	require.ErrorAs(t, b.request(t.Context(), "GET", "/me", nil, nil, nil), &api)
	require.Equal(t, 307, api.StatusCode)
	require.Equal(t, 1, calls)
	h, err := b.Webhook("secret")
	require.NoError(t, err)
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Add("X-Max-Bot-Api-Secret", "secret")
	r.Header.Add("X-Max-Bot-Api-Secret", "other")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	require.Equal(t, 401, w.Code)
}
