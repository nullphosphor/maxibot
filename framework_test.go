package maxibot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookMenu(t *testing.T) {
	var paths []string
	bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.RequestURI())
		data, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.Equal(t, "POST", r.Method)
		switch r.URL.Path {
		case "/messages":
			assert.JSONEq(t, `{"text":"Choose","attachments":[{"type":"inline_keyboard","payload":{"buttons":[[{"type":"callback","text":"Go","payload":"go"},{"type":"link","text":"Docs","url":"https://dev.max.ru"}]]}}]}`, string(data))
			return pollResponse(200, `{"message":{"body":{"mid":"m1"}}}`)
		case "/answers":
			assert.JSONEq(t, `{"notification":"ok"}`, string(data))
		}
		return pollResponse(200, `{"success":true}`)
	})
	require.NoError(t, bot.On(BotStarted, func(c Context) error {
		assert.Equal(t, "launch", c.Update().Payload)
		_, err := c.SendBody(Text("Choose", Keyboard([]Button{CallbackButton("Go", "go"), LinkButton("Docs", "https://dev.max.ru")})))
		return err
	}))
	require.NoError(t, bot.OnCallback("go", func(c Context) error {
		assert.Equal(t, int64(7), c.Sender().UserID)
		return c.Answer("ok")
	}))
	require.NoError(t, bot.On(MessageCallback, func(Context) error { return errors.New("private detail") }))
	_, err := bot.Webhook("")
	require.Error(t, err)
	hook, err := bot.Webhook("secret_123")
	require.NoError(t, err)
	for _, tc := range []struct {
		method, secret, body string
		status               int
	}{
		{"GET", "", "", 405},
		{"POST", "bad", "{}", 401},
		{"POST", "secret_123", "{}{}", 400},
		{"POST", "secret_123", "{}", 400},
		{"POST", "secret_123", strings.Repeat("a", 1<<20+1), 413},
		{"POST", "secret_123", `{"update_type":"bot_started","chat_id":42,"payload":"launch"}`, 200},
		{"POST", "secret_123", `{"update_type":"message_callback","message":{"sender":{"user_id":1,"is_bot":true}},"callback":{"callback_id":"a+b","user":{"user_id":7},"payload":"go"}}`, 200},
		{"POST", "secret_123", `{"update_type":"message_callback","callback":{"payload":"other"}}`, 500},
	} {
		req := httptest.NewRequest(tc.method, "/max", strings.NewReader(tc.body))
		req.Header.Set("X-Max-Bot-Api-Secret", tc.secret)
		w := httptest.NewRecorder()
		hook.ServeHTTP(w, req)
		assert.Equal(t, tc.status, w.Code)
		assert.NotContains(t, w.Body.String(), "private detail")
	}
	assert.Equal(t, []string{"/messages?chat_id=42", "/answers?callback_id=a%2Bb"}, paths)
}

func TestFallbackAndReply(t *testing.T) {
	bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.JSONEq(t, `{"text":"hi","link":{"type":"reply","mid":"abc"}}`, string(data))
		return pollResponse(200, `{"message":{}}`)
	})
	called := 0
	require.NoError(t, bot.On(MessageCreated, func(c Context) error { called++; return nil }))
	require.NoError(t, bot.Handle("/echo", func(c Context) error {
		assert.Equal(t, []string{"a", "b"}, c.Args())
		return c.Reply("hi")
	}))
	update := commandUpdate("/echo a  b")
	update.Message.Body.MID = "abc"
	id := int64(-1)
	update.Message.Recipient.ChatID = &id
	require.NoError(t, bot.Dispatch(t.Context(), update))
	require.NoError(t, bot.Dispatch(t.Context(), commandUpdate("hello")))
	assert.Equal(t, 1, called)
}

func TestActions(t *testing.T) {
	ctx := t.Context()
	var requests []string
	bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch r.Method + " " + r.URL.Path {
		case "GET /subscriptions":
			return pollResponse(200, `{"subscriptions":[{"url":"https://site/max"}]}`)
		case "POST /subscriptions":
			data, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			assert.JSONEq(t, `{"url":"https://site/max","secret":"secret","update_types":["message_created"]}`, string(data))
		case "GET /messages/m1":
			return pollResponse(200, `{"body":{"mid":"m1"}}`)
		case "DELETE /messages":
			return pollResponse(200, `{"success":false,"code":"failed","message":"denied"}`)
		}
		return pollResponse(200, `{"success":true}`)
	})
	require.Error(t, bot.Subscribe(ctx, "http://site", "secret"))
	require.NoError(t, bot.Subscribe(ctx, "https://site/max", "secret", MessageCreated))
	subs, err := bot.GetSubscriptions(ctx)
	require.NoError(t, err)
	require.Len(t, subs, 1)
	require.NoError(t, bot.Unsubscribe(ctx, subs[0].URL))
	msg, err := bot.GetMessage(ctx, "m1")
	require.NoError(t, err)
	require.NoError(t, bot.EditMessage(ctx, msg.Body.MID, Text("edited")))
	var apiErr *Error
	require.ErrorAs(t, bot.DeleteMessage(ctx, "m1"), &apiErr)
	assert.Equal(t, "failed", apiErr.Code)
	assert.Equal(t, []string{"POST /subscriptions", "GET /subscriptions", "DELETE /subscriptions?url=https%3A%2F%2Fsite%2Fmax", "GET /messages/m1", "PUT /messages?message_id=m1", "DELETE /messages?message_id=m1"}, requests)
}

func TestUpload(t *testing.T) {
	for _, kind := range []string{"file", "image", "video", "audio"} {
		t.Run(kind, func(t *testing.T) {
			bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/uploads" {
					assert.Equal(t, kind, r.URL.Query().Get("type"))
					return pollResponse(200, `{"url":"https://upload.example/data","token":"media"}`)
				}
				assert.Equal(t, "upload.example", r.URL.Host)
				assert.NotEmpty(t, r.Header.Get("Authorization"))
				data, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.Equal(t, r.ContentLength, int64(len(data)))
				r.Body = io.NopCloser(strings.NewReader(string(data)))
				f, h, err := r.FormFile("data")
				require.NoError(t, err)
				defer f.Close()
				assert.Equal(t, "example", h.Filename)
				value, err := io.ReadAll(f)
				require.NoError(t, err)
				assert.Equal(t, "hello", string(value))
				return pollResponse(200, `{"token":"file","photos":{"1":{"token":"image"}}}`)
			})
			a, err := bot.Upload(context.Background(), kind, "example", strings.NewReader("hello"), 5)
			require.NoError(t, err)
			assert.Equal(t, kind, a.Type)
			assert.True(t, json.Valid(a.Payload))
			token := "media"
			if kind == "image" || kind == "file" {
				token = kind
			}
			assert.JSONEq(t, fmt.Sprintf(`{"token":%q}`, token), string(a.Payload))
		})
	}
}
