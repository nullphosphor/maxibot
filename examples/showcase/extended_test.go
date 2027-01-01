package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/stretchr/testify/require"
)

func TestExtended(t *testing.T) {
	var calls []string
	var body maxi.NewMessageBody
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls = append(calls, r.Method+" "+r.URL.RequestURI())
		if r.Body != nil && r.URL.Path != "/answers" {
			body = maxi.NewMessageBody{}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		}
		result := `{"success":true}`
		if r.Method == "POST" && r.URL.Path != "/answers" {
			result = `{"message":{"body":{"mid":"result"}}}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(result))}, nil
	})}
	b, err := maxi.NewBot(maxi.Settings{Token: "test", Client: client})
	require.NoError(t, err)
	require.NoError(t, register(b, "my_bot"))
	require.NoError(t, comments(b, "-42", "10"))
	user := maxi.User{UserID: 10}
	chat := int64(1)
	msg := &maxi.Message{Sender: &user, Recipient: maxi.Recipient{ChatID: &chat, ChatType: maxi.ChatTypeDialog}}
	send := func(text string) {
		msg.Body = &maxi.MessageBody{MID: "m", Text: &text}
		require.NoError(t, b.Dispatch(t.Context(), maxi.Update{UpdateType: maxi.MessageCreated, Message: msg}))
	}
	send("/format")
	require.Len(t, calls, 2)
	require.Equal(t, maxi.TextFormatMarkdown, body.Format)
	send("/location")
	require.Equal(t, "location", body.Attachments[0].Type)
	send("/app")
	rows, err := body.Attachments[0].DecodeKeyboard()
	require.NoError(t, err)
	require.Equal(t, "https://max.ru/my_bot?startapp=showcase", rows[0][1].URL)
	send("/messages")
	rows, err = body.Attachments[0].DecodeKeyboard()
	require.NoError(t, err)
	msg.Sender = &maxi.User{UserID: 22, IsBot: true}
	msg.Body.Text = body.Text
	click := func(button maxi.Button) {
		calls = nil
		cb := &maxi.Callback{User: user, CallbackID: "c", Payload: button.Payload}
		require.NoError(t, b.Dispatch(t.Context(), maxi.Update{UpdateType: maxi.MessageCallback, Message: msg, Callback: cb}))
		require.Equal(t, "POST /answers?callback_id=c", calls[0])
	}
	click(rows[0][0])
	require.Equal(t, "PUT /messages?message_id=m", calls[1])
	require.Equal(t, edited, *body.Text)
	msg.Body.Text = body.Text
	click(rows[1][0])
	require.Equal(t, maxi.MessageLinkTypeReply, body.Link.Type)
	click(rows[1][1])
	require.Equal(t, "POST /messages?user_id=10", calls[1])
	require.Equal(t, maxi.MessageLinkTypeForward, body.Link.Type)
	click(rows[0][1])
	require.Equal(t, "DELETE /messages?message_id=m", calls[1])
	msg.Sender = &user
	click(rows[0][1])
	require.Len(t, calls, 1)
	// Deliver the same command through the authenticated webhook.
	hook, err := b.Webhook("secret")
	require.NoError(t, err)
	for _, tc := range []struct {
		secret                   string
		uid, chat, status, count int
	}{
		{"wrong", 10, -42, 401, 0}, {"secret", 11, -42, 200, 0}, {"secret", 10, -43, 200, 0}, {"secret", 10, -42, 200, 1},
	} {
		calls = nil
		raw := fmt.Sprintf(`{"update_type":"comment_created","message":{"sender":{"user_id":%d},"recipient":{"chat_type":"channel","chat_id":%d,"post_id":"p"},"body":{"mid":"c","text":"/testcomment"}}}`, tc.uid, tc.chat)
		r := httptest.NewRequest("POST", "/max", strings.NewReader(raw))
		r.Header.Set("X-Max-Bot-Api-Secret", tc.secret)
		w := httptest.NewRecorder()
		hook.ServeHTTP(w, r)
		require.Equal(t, tc.status, w.Code)
		require.Len(t, calls, tc.count)
	}
	require.Equal(t, "POST /messages/p/comments", calls[0])
	require.Equal(t, "c", body.Link.MID)
}

func TestRedisRestart(t *testing.T) {
	addr := os.Getenv("MAXIBOT_TEST_REDIS")
	if addr == "" {
		t.Skip("set MAXIBOT_TEST_REDIS to an isolated test instance")
	}
	var settings maxi.Settings
	key := maxi.StateKey{UserID: 1, ChatID: 2}
	prefix := fmt.Sprintf("showcase-test-%d", time.Now().UnixNano())
	open := func() func() error {
		client, err := configureRedis(&settings, "redis://"+addr, prefix)
		require.NoError(t, err)
		return client.Close
	}
	closeFirst := open()
	require.NoError(t, settings.Store.Save(t.Context(), key, maxi.State{Name: "confirm", Data: map[string]string{"topic": "Go"}}))
	require.NoError(t, closeFirst())
	closeSecond := open()
	defer closeSecond()
	state, err := settings.Store.Load(t.Context(), key)
	require.NoError(t, err)
	require.Equal(t, "Go", state.Data["topic"])
	require.NoError(t, settings.Store.Save(t.Context(), key, maxi.State{}))
}
