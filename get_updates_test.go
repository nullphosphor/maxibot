package maxibot

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUpdatesPagination(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/updates", r.URL.Path)
		assert.Equal(t, "test-token", r.Header.Get("Authorization"))
		if r.URL.RawQuery == "" {
			fmt.Fprint(w, `{"updates":[{"update_type":"message_created","timestamp":123,"message":{"body":{"text":"hello"}}},{"update_type":"future","extra":42}],"marker":9007199254740993}`)
			return
		}
		q := r.URL.Query()
		assert.Equal(t, "9007199254740993", q.Get("marker"))
		assert.Equal(t, "0", q.Get("timeout"))
		assert.Equal(t, "1000", q.Get("limit"))
		assert.Equal(t, "message_created,message_edited", q.Get("types"))
		fmt.Fprint(w, `{"updates":[],"marker":null}`)
	}))
	defer server.Close()
	bot, err := NewBot(Settings{Token: "test-token", URL: server.URL})
	require.NoError(t, err)
	page, err := bot.GetUpdates(t.Context(), GetUpdatesOptions{})
	require.NoError(t, err)
	require.Len(t, page.Updates, 2)
	event := page.Updates[0]
	assert.Equal(t, "message_created", event.UpdateType)
	assert.Equal(t, int64(123), event.Timestamp)
	require.NotNil(t, event.Message)
	require.NotNil(t, event.Message.Body)
	require.NotNil(t, event.Message.Body.Text)
	assert.Equal(t, "hello", *event.Message.Body.Text)
	assert.JSONEq(t, `{"update_type":"future","extra":42}`, string(page.Updates[1].Raw))
	require.NotNil(t, page.Marker)
	timeout := 0
	next, err := bot.GetUpdates(t.Context(), GetUpdatesOptions{
		Marker: page.Marker, Timeout: &timeout, Limit: 1000, Types: []string{"message_created", "message_edited"},
	})
	require.NoError(t, err)
	assert.Empty(t, next.Updates)
	assert.Nil(t, next.Marker)
}

func TestGetUpdatesInvalidOptions(t *testing.T) {
	low, high := -1, 91
	for _, opts := range []GetUpdatesOptions{{Limit: -1}, {Limit: 1001}, {Timeout: &low}, {Timeout: &high}} {
		page, err := new(Bot).GetUpdates(t.Context(), opts)
		require.Error(t, err)
		assert.Nil(t, page)
	}
}

func TestGetUpdatesErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"unauthorized", 401, `{"code":"unauthorized"}`},
		{"missing updates", 200, `{}`},
		{"malformed response", 200, `{`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			bot, err := NewBot(Settings{Token: "test-token", URL: server.URL})
			require.NoError(t, err)
			page, err := bot.GetUpdates(t.Context(), GetUpdatesOptions{})
			require.Error(t, err)
			assert.Nil(t, page)
			if tc.status == 401 {
				assert.ErrorIs(t, err, ErrUnauthorized)
			}
		})
	}
}

func TestGetUpdatesCanceled(t *testing.T) {
	bot, err := NewBot(Settings{Token: "test-token", URL: "http://localhost"})
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = bot.GetUpdates(ctx, GetUpdatesOptions{})
	assert.ErrorIs(t, err, context.Canceled)
}
