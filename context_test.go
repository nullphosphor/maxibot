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

func TestContext(t *testing.T) {
	bot := &Bot{}
	text := "/ping"
	msg := &Message{Sender: &User{UserID: 42}, Body: &MessageBody{Text: &text}}
	update := Update{UpdateType: "message_created", Message: msg}
	c := bot.NewContext(t.Context(), update)
	assert.Same(t, bot, c.Bot())
	assert.Equal(t, t.Context(), c.Context())
	assert.Equal(t, update, c.Update())
	assert.Same(t, msg, c.Message())
	assert.Same(t, msg.Sender, c.Sender())
	assert.Equal(t, text, c.Text())
}

func TestContextWithoutDestination(t *testing.T) {
	bot := &Bot{}
	for _, msg := range []*Message{
		nil,
		{},
		{Body: &MessageBody{}},
		{Recipient: Recipient{ChatType: ChatTypeDialog}},
		{Recipient: Recipient{ChatType: ChatTypeChat}, Sender: &User{UserID: 42}},
	} {
		c := bot.NewContext(t.Context(), Update{Message: msg})
		assert.Empty(t, c.Text())
		if msg == nil {
			assert.Nil(t, c.Sender())
		}
		assert.ErrorContains(t, c.Send("pong"), "cannot determine chat")
	}
}

func TestContextSend(t *testing.T) {
	chat, botID := int64(-23), int64(99)
	for _, tc := range []struct {
		name      string
		recipient Recipient
		query     string
	}{
		{"group", Recipient{ChatType: ChatTypeChat, ChatID: &chat}, "chat_id=-23"},
		{"dialog with chat", Recipient{ChatType: ChatTypeDialog, ChatID: &chat, UserID: &botID}, "chat_id=-23"},
		{"dialog without chat", Recipient{ChatType: ChatTypeDialog, UserID: &botID}, "user_id=42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/messages?"+tc.query, r.URL.RequestURI())
				data, err := io.ReadAll(r.Body)
				assert.NoError(t, err)
				assert.JSONEq(t, `{"text":"pong"}`, string(data))
				fmt.Fprint(w, `{"message":{}}`)
			}))
			defer server.Close()
			bot, err := NewBot(Settings{Token: "test", URL: server.URL})
			require.NoError(t, err)
			msg := &Message{Recipient: tc.recipient, Sender: &User{UserID: 42}}
			c := bot.NewContext(t.Context(), Update{Message: msg})
			require.NoError(t, c.Send("pong"))
		})
	}
}

func TestContextSendErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	bot, err := NewBot(Settings{Token: "test", URL: server.URL})
	require.NoError(t, err)
	id := int64(123)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := bot.NewContext(ctx, Update{Message: &Message{Recipient: Recipient{ChatID: &id}}})
	assert.ErrorIs(t, c.Send("pong"), ErrForbidden)
	cancel()
	assert.ErrorIs(t, c.Send("pong"), context.Canceled)
}
