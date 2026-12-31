package maxibot

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGatewayErrors(t *testing.T) {
	const gateway = "upstream connect error or disconnect/reset before headers. reset reason: remote connection failure"
	for _, tc := range []struct {
		name, body string
		status     int
		want       error
		gateway    bool
	}{
		{"envoy", gateway + " sensitive", 503, ErrServiceUnavailable, true},
		{"html", "<html>sensitive</html>", 503, ErrServiceUnavailable, false},
		{"invalid JSON", `{"message":"sensitive","code":`, 503, ErrServiceUnavailable, false},
		{"oversize", strings.Repeat("x", 65537), 503, ErrServiceUnavailable, false},
		{"api", `{"code":"auth","message":"token rejected"}`, 401, ErrUnauthorized, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bot := pollingBot(t, func(*http.Request) (*http.Response, error) { return pollResponse(tc.status, tc.body) })
			_, err := bot.GetMe(t.Context())
			require.ErrorIs(t, err, tc.want)
			require.NotContains(t, err.Error(), "sensitive")
			var response *Error
			require.ErrorAs(t, err, &response)
			assert.Equal(t, tc.gateway, response.UpstreamFailure)
			if tc.gateway {
				assert.ErrorIs(t, err, ErrUpstreamConnection)
			} else {
				assert.NotErrorIs(t, err, ErrUpstreamConnection)
			}
			if tc.status == 401 {
				assert.Equal(t, "auth", response.Code)
				assert.Equal(t, "token rejected", response.Message)
			}
		})
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for value, want := range map[string]time.Duration{
		"7": 7 * time.Second, "-1": 0, "invalid": 0, "18446744073709551615": 0,
		now.Add(30 * time.Second).Format(http.TimeFormat): 30 * time.Second,
		now.Add(-time.Hour).Format(http.TimeFormat):       0,
	} {
		assert.Equal(t, want, parseRetryAfter(value, now), value)
	}
}

func TestPollingRetryAfter(t *testing.T) {
	for _, tc := range []struct {
		header string
		calls  int
		delay  time.Duration
	}{
		{"10", 4, 30 * time.Second}, {"2", 4, 8 * time.Second}, {"61", 1, 0}, {"bad", 4, 7 * time.Second},
	} {
		t.Run(tc.header, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				bot := pollingBot(t, func(*http.Request) (*http.Response, error) {
					calls++
					resp, _ := pollResponse(503, "")
					resp.Header = http.Header{"Retry-After": {tc.header}}
					return resp, nil
				})
				start := time.Now()
				for _, err := range bot.Updates(t.Context()) {
					require.ErrorIs(t, err, ErrServiceUnavailable)
				}
				assert.Equal(t, tc.calls, calls)
				assert.Equal(t, tc.delay, time.Since(start))
			})
		})
	}
}

func TestRetryAfterCanceled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		b := pollingBot(t, func(*http.Request) (*http.Response, error) {
			resp, _ := pollResponse(429, "")
			resp.Header = http.Header{"Retry-After": {"50"}}
			return resp, nil
		})
		start := time.Now()
		for range b.Updates(ctx) {
			t.Fatal("unexpected update")
		}
		assert.Equal(t, time.Second, time.Since(start))
	})
}
