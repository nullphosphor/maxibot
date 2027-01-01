package main

import (
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/stretchr/testify/require"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestShowcase(t *testing.T) {
	var last, scheduled string
	var rows [][]maxi.Button
	var answers int
	var pins, uploads int
	var owner bool
	client := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		result := `{"success":true}`
		switch r.URL.Path {
		case "/messages", "/scheduled-messages":
			var body struct {
				Text        string
				Attachments []maxi.Attachment
				At          int64 `json:"scheduled_at"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			last = body.Text
			if len(body.Attachments) > 0 {
				rows, _ = body.Attachments[0].DecodeKeyboard()
			}
			if r.URL.Path == "/scheduled-messages" {
				scheduled = last
				require.WithinDuration(t, time.Now().Add(5*time.Minute), time.UnixMilli(body.At), time.Second)
			}
			result = `{"message":{"body":{"mid":"abc"}}}`
		case "/answers":
			answers++
		case "/uploads":
			result = `{"url":"https://upload.test/data","token":"a"}`
		case "/data":
			file, _, err := r.FormFile("data")
			require.NoError(t, err)
			data, err := io.ReadAll(file)
			file.Close()
			require.NoError(t, err)
			require.NotEmpty(t, data)
			uploads++
			result = `{"token":"a"}`
		case "/chats/1/members/admins":
			result = `{"members":[{"user_id":10,"is_owner":true}]}`
		case "/chats/1/members":
			result = `{"members":[{"user_id":10}]}`
			if owner {
				result = `{"members":[{"user_id":10,"is_owner":true}]}`
			}
		case "/chats/1/pin":
			pins++
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(result))}, nil
	})}
	bot, err := maxi.NewBot(maxi.Settings{Token: "test", Client: client})
	require.NoError(t, err)
	require.NoError(t, register(bot, "example_bot"))
	id := int64(1)
	actor := maxi.User{UserID: 10, FirstName: "Ира"}
	msg := &maxi.Message{Sender: &actor, Recipient: maxi.Recipient{ChatID: &id, ChatType: maxi.ChatTypeDialog}}
	send := func(input, want string) {
		t.Helper()
		last = ""
		msg.Body = &maxi.MessageBody{Text: &input, MID: "abc"}
		require.NoError(t, bot.Dispatch(t.Context(), maxi.Update{UpdateType: maxi.MessageCreated, Message: msg}))
		require.Contains(t, last, want)
	}
	send("/plan", "изучать")
	send("Привет", "Сколько минут")
	send("0", "до 180")
	send("15", "Привет, каждый день по 15")
	send(" привет ", "Кнопка отправки")
	send("/plan", "изучать")
	send("/cancel", "Выберите")
	send("15", "/start")
	send("/start", "Выберите")
	menuRows := rows
	click := func(button maxi.Button, want string) {
		t.Helper()
		require.Equal(t, "callback", button.Type)
		before := answers
		original := "/start текст исходного сообщения"
		source := &maxi.Message{Sender: &maxi.User{IsBot: true, UserID: 42}, Recipient: msg.Recipient, Body: &maxi.MessageBody{Text: &original}}
		cb := &maxi.Callback{CallbackID: "click", Payload: button.Payload, User: actor}
		last = ""
		require.NoError(t, bot.Dispatch(t.Context(), maxi.Update{UpdateType: maxi.MessageCallback, Message: source, Callback: cb}))
		require.Equal(t, before+1, answers)
		require.Contains(t, last, want)
	}
	click(menuRows[0][0], "Контакт")
	click(rows[0][2], "Выберите")
	click(menuRows[0][1], "Ира")
	click(menuRows[1][0], "вложение")
	click(menuRows[1][1], "тему")
	send("Go", "Изучаем")
	send("Да", "Тема выбрана")
	click(menuRows[2][0], "5 минут")
	require.Equal(t, "Тестовое напоминание от maxibot.", scheduled)
	send(`\/buttons`, "Контакт")
	send(`\/profile`, "Ира")
	send(`\/admin`, "/start")
	send("/profile", "Ира")
	send("/buttons", "Контакт")
	send("/dialog", "тему")
	send("Go", "Go")
	send("Нет", "тему")
	send("MAX", "MAX")
	send("Да", "Тема выбрана — MAX")
	send("/dialog", "тему")
	send("/cancel", "Выберите")
	send("Go", "/start")
	send("/reminder чай", "5 минут")
	require.Equal(t, "чай", scheduled)
	send("/media", "вложение")
	for _, kind := range []string{"video", "image", "file", "audio"} {
		cb := &maxi.Callback{CallbackID: "1", Payload: "media:" + kind, User: actor}
		require.NoError(t, bot.Dispatch(t.Context(), maxi.Update{UpdateType: maxi.MessageCallback, Message: msg, Callback: cb}))
	}
	require.Equal(t, 4, uploads)
	msg.Recipient.ChatType = maxi.ChatTypeChat
	send("/admin list", "доступна администраторам")
	send("/admin pin", "только владельцу")
	require.Zero(t, pins)
	owner = true
	send("/admin list", "— 1")
	send("/admin pin", "закреплена")
	require.Equal(t, 1, pins)
}

func TestConfig(t *testing.T) {
	t.Setenv("MAX_BOT_TOKEN", "")
	t.Setenv("MAX_APP", "")
	path := t.TempDir() + "/.env"
	_, _, err := config(path)
	require.Error(t, err)
	require.NoError(t, os.WriteFile(path, []byte("# demo\nMAX_BOT_TOKEN='test'\nMAX_APP=my_bot\n"), 0600))
	token, app, err := config(path)
	require.NoError(t, err)
	require.Equal(t, "test", token)
	require.Equal(t, "my_bot", app)
	t.Setenv("MAX_BOT_TOKEN", "env")
	token, _, err = config(path)
	require.NoError(t, err)
	require.Equal(t, "env", token)
}

func TestDiagnosis(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{x509.UnknownAuthorityError{}, "MAX_CA_FILE"},
		{&net.DNSError{Err: "private"}, "DNS"},
		{&json.SyntaxError{Offset: 19}, "19"},
		{&maxi.Error{StatusCode: 503, Message: "private"}, "HTTP 503"},
		{maxi.ErrMissingUpdates, "массив updates"},
		{io.ErrUnexpectedEOF, "оборвался"},
	} {
		err := fmt.Errorf("execute GetUpdates: %w", &url.Error{Op: "Get", URL: "https://example.org/?token=private", Err: tc.err})
		got := diagnosis(err)
		require.Contains(t, got, tc.want)
		require.NotContains(t, got, "private")
	}
}
