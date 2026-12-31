package maxibot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendMessage(t *testing.T) {
	user, chat := int64(5000000000), int64(-42)
	text, notify := "Привет", false
	for _, tc := range []struct {
		name  string
		opts  SendMessageOptions
		query string
	}{
		{"user", SendMessageOptions{UserID: &user}, "user_id=5000000000"},
		{"chat", SendMessageOptions{ChatID: &chat, DisableLinkPreview: true}, "chat_id=-42&disable_link_preview=true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/messages?"+tc.query, r.URL.RequestURI())
				assert.Equal(t, "test-token", r.Header.Get("Authorization"))
				data, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.JSONEq(t, `{"text":"Привет","notify":false,"format":"html","link":{"type":"reply","mid":"old"}}`, string(data))
				fmt.Fprint(w, `{"message":{"body":{"mid":"new","text":"Привет"}}}`)
			}))
			defer server.Close()
			bot, err := NewBot(Settings{Token: "test-token", URL: server.URL})
			require.NoError(t, err)
			msg, err := bot.SendMessage(context.Background(), tc.opts, NewMessageBody{Text: &text, Notify: &notify, Format: TextFormatHTML, Link: &NewMessageLink{Type: MessageLinkTypeReply, MID: "old"}})
			require.NoError(t, err)
			require.NotNil(t, msg)
			require.NotNil(t, msg.Body)
			assert.Equal(t, "new", msg.Body.MID)
			assert.Equal(t, &text, msg.Body.Text)
		})
	}
}

func TestSendMessageInvalidRecipient(t *testing.T) {
	id := int64(1)
	for _, opts := range []SendMessageOptions{{}, {UserID: &id, ChatID: &id}} {
		msg, err := new(Bot).SendMessage(context.Background(), opts, NewMessageBody{})
		require.ErrorContains(t, err, "exactly one")
		assert.Nil(t, msg)
	}
}

func TestSendMessageErrors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		response string
	}{
		{"forbidden", 403, `{"code":"denied"}`},
		{"missing message", 200, `{}`},
		{"malformed", 200, `{`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			bot, err := NewBot(Settings{Token: "test-token", URL: server.URL})
			require.NoError(t, err)
			id, text := int64(1), "hello"
			msg, err := bot.SendMessage(context.Background(), SendMessageOptions{UserID: &id}, NewMessageBody{Text: &text})
			require.Error(t, err)
			assert.Nil(t, msg)
			if tc.status == 403 {
				assert.ErrorIs(t, err, ErrForbidden)
			}
		})
	}
}
