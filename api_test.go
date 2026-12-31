package maxibot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoryAndMenu(t *testing.T) {
	ctx := t.Context()
	b := chatBot(t,
		chatRequest{"GET /messages?chat_id=-42&count=10&from=15000&to=0", "", `{"messages":[{"body":{"mid":"a"},"link":{"type":"reply","message":{"mid":"b"}},"stat":{"views":20}}]}`},
		chatRequest{"GET /messages?message_ids=a%2Cb", "", `{"messages":[]}`},
		chatRequest{"PATCH /me/commands", `{"commands":[{"name":"ping","description":"Test"}]}`, `{"commands":[{"name":"ping","description":"Test"}]}`},
		chatRequest{"PATCH /me/commands", `{"commands":[]}`, `{"commands":[]}`},
		chatRequest{"GET /videos/v_1", "", `{"token":"v_1","urls":{"mp4_720":"example","hls":null},"duration":23}`},
	)
	id, early, late := int64(-42), int64(0), int64(15000)
	msgs, err := b.GetMessages(ctx, MessageQuery{ChatID: &id, After: &early, Before: &late, Count: 10})
	require.NoError(t, err)
	require.Len(t, msgs, 1)
	assert.Equal(t, "b", msgs[0].Link.Message.MID)
	assert.Equal(t, int64(20), msgs[0].Stat.Views)
	_, err = b.GetMessages(ctx, MessageQuery{IDs: []string{"a", "b"}})
	require.NoError(t, err)
	desc := "Test"
	commands := []BotCommand{{Name: "ping", Description: &desc}}
	result, err := b.SetCommands(ctx, commands)
	require.NoError(t, err)
	assert.Equal(t, commands, result)
	_, err = b.SetCommands(ctx, []BotCommand{})
	require.NoError(t, err)
	video, err := b.GetVideo(ctx, "v_1")
	require.NoError(t, err)
	assert.Equal(t, "example", video.URLs["mp4_720"])
}

func TestCommentThread(t *testing.T) {
	b := chatBot(t,
		chatRequest{"GET /messages/p/comments?comment_ids=a%2Cb", "", `{"messages":[]}`},
		chatRequest{"GET /messages/p/comments/c", "", `{"body":{"mid":"c"},"recipient":{"chat_type":"channel","post_id":"p","chat_id":-5}}`},
		chatRequest{"POST /messages/p/comments", `{"text":"reply","link":{"type":"reply","mid":"c"}}`, `{"message":{"body":{"mid":"new"}}}`},
		chatRequest{"PUT /messages/p/comments?comment_id=new", `{"text":"edited","format":"html"}`, ""},
		chatRequest{"DELETE /messages/p/comments?comment_id=new", "", ""},
	)
	ctx := t.Context()
	_, err := b.GetComments(ctx, "p", MessageQuery{IDs: []string{"a", "b"}})
	require.NoError(t, err)
	msg, err := b.GetComment(ctx, "p", "c")
	require.NoError(t, err)
	require.NoError(t, b.On(CommentCreated, func(c Context) error { return c.Reply("reply") }))
	u := Update{UpdateType: CommentCreated, Message: msg}
	require.NoError(t, b.Dispatch(ctx, u))
	msg.Sender = &User{IsBot: true}
	require.NoError(t, b.Dispatch(ctx, u))
	require.NoError(t, b.EditComment(ctx, "p", "new", HTML("edited")))
	require.NoError(t, b.DeleteComment(ctx, "p", "new"))
	msg.Recipient.PostID = nil
	require.Error(t, b.NewContext(ctx, u).Send("must not publish in channel"))
}

func TestScheduledMessages(t *testing.T) {
	ctx := t.Context()
	at := time.Now().Add(time.Hour)
	scheduled := fmt.Sprintf(`{"body":{"mid":"old"},"scheduled_at":%d}`, at.UnixMilli())
	key := NewIdempotencyKey()
	id := int64(-42)
	b := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/scheduled-messages?chat_id=-42", r.URL.RequestURI())
		assert.Equal(t, key, r.Header.Get("Idempotency-Key"))
		data, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.JSONEq(t, fmt.Sprintf(`{"text":"Later","scheduled_at":%d}`, at.UnixMilli()), string(data))
		return pollResponse(200, `{"message":`+scheduled+"}")
	})
	opts := ScheduleOptions{SendMessageOptions: SendMessageOptions{ChatID: &id}, IdempotencyKey: key}
	msg, err := b.ScheduleMessage(ctx, opts, at, Text("Later"))
	require.NoError(t, err)
	require.Equal(t, at.UnixMilli(), *msg.ScheduledAt)
	after := int64(0)
	b = chatBot(t,
		chatRequest{"GET /scheduled-messages?after=0&chat_id=-42", "", `{"messages":[` + scheduled + "]}"},
		chatRequest{"GET /scheduled-messages/old", "", scheduled},
		chatRequest{"PUT /scheduled-messages?message_id=old", fmt.Sprintf(`{"text":"New","scheduled_at":%d}`, at.Add(time.Hour).UnixMilli()), `{"body":{"mid":"new"}}`},
		chatRequest{"DELETE /scheduled-messages?message_id=new", "", ""},
	)
	page, err := b.GetScheduledMessages(ctx, MessageQuery{After: &after, ChatID: &id})
	require.NoError(t, err)
	require.Len(t, page, 1)
	_, err = b.GetScheduledMessage(ctx, msg.Body.MID)
	require.NoError(t, err)
	edited, err := b.EditScheduledMessage(ctx, "old", at.Add(time.Hour), Text("New"))
	require.NoError(t, err)
	require.NoError(t, b.DeleteScheduledMessage(ctx, edited.Body.MID))
}

func TestScheduledDeleteResponse(t *testing.T) {
	for _, tc := range []struct {
		body         string
		transportErr error
		ok           bool
	}{
		{"", nil, true}, {`{"success":false}`, nil, false}, {"", io.EOF, false},
	} {
		b := pollingBot(t, func(*http.Request) (*http.Response, error) {
			if tc.transportErr != nil {
				return nil, tc.transportErr
			}
			return pollResponse(200, tc.body)
		})
		err := b.DeleteScheduledMessage(t.Context(), "x")
		assert.Equal(t, tc.ok, err == nil)
	}
}

func TestInvalidAPIRequests(t *testing.T) {
	b := chatBot(t)
	ctx := t.Context()
	id := int64(-42)
	for _, q := range []MessageQuery{{}, {ChatID: &id, IDs: []string{"a"}}, {IDs: []string{"a,b"}}, {ChatID: &id, Count: 101}, {ChatID: &id, Before: &id}} {
		_, err := b.GetMessages(ctx, q)
		require.Error(t, err)
	}
	_, err := b.SetCommands(ctx, nil)
	require.Error(t, err)
	_, err = b.SendComment(ctx, "p", Text("x", Sticker("s")))
	require.Error(t, err)
	_, err = b.GetComment(ctx, "..", "c")
	require.Error(t, err)
	_, err = b.GetVideo(ctx, "../me")
	require.Error(t, err)
	_, err = b.GetScheduledMessages(ctx, MessageQuery{IDs: make([]string, 51)})
	require.Error(t, err)
	opts := ScheduleOptions{SendMessageOptions: SendMessageOptions{ChatID: &id}}
	_, err = b.ScheduleMessage(ctx, opts, time.Now().Add(-time.Hour), Text("x"))
	require.Error(t, err)
	opts.IdempotencyKey = "wrong"
	_, err = b.ScheduleMessage(ctx, opts, time.Now().Add(time.Hour), Text("x"))
	require.Error(t, err)
}

// Exercise real HTTP, polling, middleware, command routing, callback and loop termination.
func TestBotRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := errors.New("callback handled")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "local-test", r.Header.Get("Authorization"))
		switch r.Method + " " + r.URL.RequestURI() {
		case "GET /me":
			fmt.Fprint(w, `{"user_id":7,"first_name":"Demo","is_bot":true}`)
		case "GET /updates":
			fmt.Fprint(w, `{"updates":[{"update_type":"message_created","message":{"sender":{"user_id":42},"recipient":{"chat_id":-10,"chat_type":"chat"},"body":{"text":"/start"}}}],"marker":123}`)
		case "POST /messages?chat_id=-10":
			var body NewMessageBody
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			if assert.Len(t, body.Attachments, 1) {
				assert.JSONEq(t, `{"buttons":[[{"type":"callback","text":"OK","payload":"ok"}]]}`, string(body.Attachments[0].Payload))
			}
			fmt.Fprint(w, `{"message":{"body":{"mid":"m"}}}`)
		case "GET /updates?marker=123":
			fmt.Fprint(w, `{"updates":[{"update_type":"message_callback","callback":{"callback_id":"a","payload":"ok","user":{"user_id":42}}}],"marker":124}`)
		case "POST /answers?callback_id=a":
			data, _ := io.ReadAll(r.Body)
			assert.JSONEq(t, `{"notification":"done"}`, string(data))
			fmt.Fprint(w, `{"success":true}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	b, err := NewBot(Settings{Token: "local-test", URL: server.URL})
	require.NoError(t, err)
	me, err := b.GetMe(ctx)
	require.NoError(t, err)
	require.True(t, me.IsBot)
	require.NoError(t, b.Use(Only(FromUsers(42))))
	require.NoError(t, b.Handle("/start", func(c Context) error { return c.SendKeyboard("Hi", Row(CallbackButton("OK", "ok"))) }))
	require.NoError(t, b.OnCallback("ok", func(c Context) error {
		if err := c.Answer("done"); err != nil {
			return err
		}
		return finished
	}))
	require.ErrorIs(t, b.Start(ctx), finished)
}
