package maxibot

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pollTransport func(*http.Request) (*http.Response, error)

func (f pollTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func pollResponse(status int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func pollingBot(t *testing.T, transport pollTransport) *Bot {
	t.Helper()
	bot, err := NewBot(Settings{Token: "test", Client: &http.Client{Transport: transport}})
	require.NoError(t, err)
	return bot
}

func TestUpdatesOrderAndBreak(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		var got []string
		bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				assert.Empty(t, r.URL.RawQuery)
				return pollResponse(200, `{"updates":[{"update_type":"a"},{"update_type":"b"}],"marker":0}`)
			}
			assert.Equal(t, []string{"a", "b"}, got)
			assert.Equal(t, "0", r.URL.Query().Get("marker"))
			switch calls {
			case 2:
				return pollResponse(200, `{"updates":[],"marker":null}`)
			case 3:
				return pollResponse(503, `{}`)
			case 4:
				return pollResponse(200, `{"updates":[{"update_type":"c"},{"update_type":"d"}],"marker":1}`)
			default:
				t.Fatal("unexpected poll")
				return nil, nil
			}
		})
		start := time.Now()
		for update, err := range bot.Updates(t.Context()) {
			require.NoError(t, err)
			got = append(got, update.UpdateType)
			if len(got) == 3 {
				break
			}
		}
		assert.Equal(t, []string{"a", "b", "c"}, got)
		assert.Equal(t, 4, calls)
		assert.Equal(t, time.Second, time.Since(start))
	})
}

func TestUpdatesTerminalError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		want     error
		attempts int
		elapsed  time.Duration
	}{
		{"unauthorized", 401, ErrUnauthorized, 1, 0},
		{"rate limited", 429, ErrTooManyRequests, 4, 7 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				bot := pollingBot(t, func(*http.Request) (*http.Response, error) {
					calls++
					require.LessOrEqual(t, calls, tc.attempts)
					return pollResponse(tc.status, `{}`)
				})
				start := time.Now()
				count := 0
				for _, err := range bot.Updates(t.Context()) {
					require.ErrorIs(t, err, tc.want)
					count++
				}
				assert.Equal(t, 1, count)
				assert.Equal(t, tc.attempts, calls)
				assert.Equal(t, tc.elapsed, time.Since(start))
			})
		})
	}
}

func TestUpdatesCancel(t *testing.T) {
	for _, phase := range []string{"request", "backoff"} {
		t.Run(phase, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				calls := 0
				bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
					calls++
					if phase == "request" {
						<-r.Context().Done()
						return nil, r.Context().Err()
					}
					return pollResponse(500, `{}`)
				})
				start := time.Now()
				time.AfterFunc(time.Millisecond, cancel)
				for range bot.Updates(ctx) {
					t.Fatal("unexpected result after cancellation")
				}
				assert.Equal(t, 1, calls)
				assert.Equal(t, time.Millisecond, time.Since(start))
			})
		})
	}
}

func TestNonAdvancingPageStopsPolling(t *testing.T) {
	for _, marker := range []string{"null", "7"} {
		t.Run(marker, func(t *testing.T) {
			calls := 0
			b := pollingBot(t, func(*http.Request) (*http.Response, error) {
				calls++
				if calls > 1 {
					return pollResponse(401, "{}")
				}
				return pollResponse(200, `{"updates":[{"update_type":"test"}],"marker":`+marker+"}")
			})
			initial := int64(7)
			seen := 0
			var failure error
			for _, err := range b.UpdatesWithOptions(t.Context(), PollOptions{GetUpdatesOptions: GetUpdatesOptions{Marker: &initial}}) {
				if err != nil {
					failure = err
					break
				}
				seen++
			}
			require.ErrorContains(t, failure, "marker")
			require.Equal(t, 1, seen)
			require.Equal(t, 1, calls)
		})
	}
}

func TestInvalidRequestInputsStayLocal(t *testing.T) {
	b := pollingBot(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected HTTP request")
		return nil, nil
	})
	_, err := b.GetMessage(t.Context(), `bad\id`)
	require.Error(t, err)
	_, err = b.Upload(t.Context(), "file", "demo.txt", strings.NewReader(""), 1<<63-1)
	require.ErrorContains(t, err, "content length")
}
