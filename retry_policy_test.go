package maxibot

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRequestRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		b := pollingBot(t, func(r *http.Request) (*http.Response, error) {
			calls++
			data, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			require.JSONEq(t, `{"text":"hello"}`, string(data))
			if calls < 3 {
				resp, _ := pollResponse(429, `{"code":"rate"}`)
				resp.Header = http.Header{"Retry-After": {"2"}}
				return resp, nil
			}
			return pollResponse(200, `{"message":{}}`)
		})
		delays := []time.Duration{time.Second, 3 * time.Second}
		require.NoError(t, b.SetRetryPolicy(RetryPolicy{RateLimit: delays}))
		delays[1] = time.Minute
		require.Error(t, b.SetRetryPolicy(RetryPolicy{Poll: []time.Duration{-1}}))
		start := time.Now()
		require.NoError(t, b.NewContext(t.Context(), dialogMessage(1, 2, "")).Send("hello"))
		require.Equal(t, 3, calls)
		require.Equal(t, 5*time.Second, time.Since(start))
	})
}

func TestNoAmbiguousWriteRetries(t *testing.T) {
	for _, status := range []int{0, 400, 401, 503, 429} {
		calls := 0
		b := pollingBot(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if status == 0 {
				return nil, io.ErrUnexpectedEOF
			}
			resp, _ := pollResponse(status, "")
			resp.Header = http.Header{"Retry-After": {"120"}}
			return resp, nil
		})
		require.NoError(t, b.SetRetryPolicy(RetryPolicy{RateLimit: []time.Duration{time.Millisecond}}))
		require.Error(t, b.NewContext(t.Context(), dialogMessage(1, 2, "")).Send("hello"))
		require.Equal(t, 1, calls)
	}
}

func TestRetrySchedules(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		b := pollingBot(t, func(r *http.Request) (*http.Response, error) {
			calls++
			switch r.URL.Path {
			case "/uploads":
				return pollResponse(200, `{"url":"https://example.org/file"}`)
			case "/file":
				return pollResponse(200, `{"token":"file"}`)
			case "/messages":
				return pollResponse(400, `{"code":"attachment.not.ready"}`)
			default:
				return pollResponse(429, "")
			}
		})
		require.NoError(t, b.SetRetryPolicy(RetryPolicy{Poll: []time.Duration{time.Millisecond}, RateLimit: []time.Duration{time.Second}, Upload: []time.Duration{}}))
		start := time.Now()
		require.ErrorIs(t, b.Start(t.Context()), ErrTooManyRequests)
		require.Equal(t, 2, calls)
		require.Equal(t, time.Millisecond, time.Since(start))
		err := b.NewContext(t.Context(), dialogMessage(1, 2, "")).SendUpload("file", "x.txt", strings.NewReader("x"), 1, "")
		require.ErrorIs(t, err, ErrBadRequest)
		require.Equal(t, 5, calls)
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(time.Millisecond, cancel)
		_, err = b.GetMe(ctx)
		require.ErrorIs(t, err, context.Canceled)
		require.Equal(t, 6, calls)
	})
}

func TestConcurrentValuesAndPolicy(t *testing.T) {
	b := &Bot{}
	c := b.NewContext(t.Context(), commandUpdate("/go"))
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			c.Set("x", i)
			_ = c.Get("x")
			_ = b.SetRetryPolicy(RetryPolicy{RateLimit: []time.Duration{time.Second}})
			_ = b.retryPolicy()
			b.OnError(func(Context, error) {})
			_ = b.Dispatch(t.Context(), commandUpdate("/go"))
		})
	}
	wg.Wait()
	require.NotNil(t, c.Get("x"))
}

func TestAutomaticRecovery(t *testing.T) {
	b := &Bot{}
	var reported error
	b.OnError(func(_ Context, e error) { reported = e })
	require.NoError(t, b.Pre(func(HandlerFunc) HandlerFunc { return func(Context) error { panic("sensitive") } }))
	err := b.Dispatch(t.Context(), commandUpdate("/go"))
	require.True(t, errors.Is(err, ErrHandlerPanic))
	require.ErrorIs(t, reported, ErrHandlerPanic)
	require.NotContains(t, err.Error(), "sensitive")
}
