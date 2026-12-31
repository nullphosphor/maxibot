package maxibot

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyboardLayouts(t *testing.T) {
	k, err := NewKeyboard(
		Row(ContactButton("Contact"), LocationButton("Location")),
		Row(MessageButton("/start"), ClipboardButton("Copy", "42")),
		Row(AppButton("Launch", "demo", "start"), LinkButton("Docs", "https://dev.max.ru"), CallbackButton("OK", "ok")),
	)
	require.NoError(t, err)
	assert.Equal(t, "inline_keyboard", k.Type)
	assert.JSONEq(t, `{"buttons":[
 [{"type":"request_contact","text":"Contact"},{"type":"request_geo_location","text":"Location","quick":false}],
 [{"type":"message","text":"/start"},{"type":"clipboard","text":"Copy","payload":"42"}],
 [{"type":"open_app","text":"Launch","web_app":"demo","payload":"start"},{"type":"link","text":"Docs","url":"https://dev.max.ru"},{"type":"callback","text":"OK","payload":"ok"}]
 ]}`, string(k.Payload))
	msg := MessageButton(strings.Repeat("я", 128))
	_, err = NewKeyboard(Row(msg, msg, msg, msg, msg, msg, msg))
	require.NoError(t, err)
	for _, rows := range [][][]Button{
		nil, make([][]Button, 31), {Row()}, {Row(msg, msg, msg, msg, msg, msg, msg, msg)},
		{Row(msg, msg, msg, ContactButton("Phone"))}, {Row(ClipboardButton("Copy", ""))},
		{Row(MessageButton(strings.Repeat("я", 129)))}, {Row(CallbackButton("x", strings.Repeat("x", 1025)))},
		{Row(LinkButton("x", ""))}, {Row(AppButton("x", "", ""))}, {Row(Button{Type: "unknown", Text: "x"})},
	} {
		_, err := NewKeyboard(rows...)
		require.Error(t, err)
	}
}

func TestRichMessages(t *testing.T) {
	const response = `{"message":{"body":{"mid":"sent"}}}`
	const send = "POST /messages?chat_id=-1"
	bot := chatBot(t,
		chatRequest{send, `{"text":"<b>A &amp; B</b>","format":"html"}`, response},
		chatRequest{send, `{"text":"**hello**","format":"markdown","attachments":[{"type":"image","payload":{"url":"https://example.org/image.jpg"}}]}`, response},
		chatRequest{send, `{"text":"Go","attachments":[{"type":"inline_keyboard","payload":{"buttons":[[{"type":"message","text":"/go"}]]}}]}`, response},
		chatRequest{send, `{"text":"<b>hi</b>","format":"html","notify":false,"link":{"type":"reply","mid":"original"}}`, response},
		chatRequest{send, `{"attachments":[{"type":"sticker","payload":{"code":"123"}}]}`, response},
		chatRequest{"PUT /messages?message_id=m", `{"text":"edited"}`, ""},
		chatRequest{"PUT /messages?message_id=m", `{"attachments":[]}`, ""},
	)
	u := dialogMessage(1, -1, "hello")
	u.Message.Body.MID = "original"
	c := bot.NewContext(t.Context(), u)
	assert.Equal(t, `<a href="max://user/42">&lt;A&gt; &amp; B</a>`, MentionHTML(42, "<A> & B"))
	require.NoError(t, c.SendHTML("<b>"+EscapeHTML("A & B")+"</b>"))
	require.NoError(t, c.SendMarkdown("**hello**", ImageURL("https://example.org/image.jpg")))
	require.NoError(t, c.SendKeyboard("Go", Row(MessageButton("/go"))))
	original := HTML("<b>hi</b>")
	sent, err := c.ReplyBody(original.Silent())
	require.NoError(t, err)
	assert.Equal(t, "sent", sent.Body.MID)
	assert.Nil(t, original.Notify)
	assert.Nil(t, original.Link)
	require.NoError(t, c.SendMedia("", Sticker("123")))
	require.NoError(t, bot.EditMessage(t.Context(), "m", Text("edited")))
	require.NoError(t, bot.EditMessage(t.Context(), "m", NewMessageBody{Attachments: []Attachment{}}))
}

func TestMessageLimits(t *testing.T) {
	c := chatBot(t).NewContext(t.Context(), dialogMessage(1, 2, ""))
	require.NoError(t, Text(strings.Repeat("я", 4000)).Validate())
	require.Error(t, c.SendHTML(strings.Repeat("я", 4001)))
	require.Error(t, c.SendMedia(""))
	require.Error(t, c.SendMedia("", Sticker("1"), Share("https://example.org")))
	require.Error(t, c.SendMedia("", make([]Attachment, 13)...))
	require.Error(t, c.SendKeyboard("bad", Row()))
	k := Keyboard(Row(MessageButton("a")))
	require.Error(t, Text("x", k, k).Validate())
}

func TestSendUpload(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		attempts   int
		elapsed    time.Duration
	}{
		{"ready", "", 2, time.Second},
		{"still processing", "attachment.not.ready", 4, 7 * time.Second},
		{"permanent", "invalid", 1, 0},
		{"cancel", "cancel", 1, time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				requests, uploads, sends := 0, 0, 0
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
					switch r.URL.Path {
					case "/uploads":
						requests++
						return pollResponse(200, `{"url":"https://upload.example/data"}`)
					case "/data":
						uploads++
						return pollResponse(200, `{"token":"reusable"}`)
					case "/messages":
						sends++
						var body NewMessageBody
						require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
						require.Len(t, body.Attachments, 1)
						assert.JSONEq(t, `{"token":"reusable"}`, string(body.Attachments[0].Payload))
						if tc.code == "invalid" {
							return pollResponse(400, `{"code":"invalid"}`)
						}
						if sends > 1 && tc.code == "" {
							return pollResponse(200, `{"message":{}}`)
						}
						return pollResponse(400, `{"code":"attachment.not.ready"}`)
					}
					t.Fatal("unexpected path")
					return nil, nil
				})
				c := bot.NewContext(ctx, dialogMessage(1, -2, ""))
				if tc.code == "cancel" {
					time.AfterFunc(time.Millisecond, cancel)
				}
				start := time.Now()
				err := c.SendUpload("file", "example.txt", strings.NewReader("hello"), 5, "caption")
				switch tc.code {
				case "":
					require.NoError(t, err)
				case "cancel":
					require.ErrorIs(t, err, context.Canceled)
				default:
					var apiErr *Error
					require.ErrorAs(t, err, &apiErr)
					assert.Equal(t, tc.code, apiErr.Code)
				}
				assert.Equal(t, tc.elapsed, time.Since(start))
				assert.Equal(t, 1, requests)
				assert.Equal(t, 1, uploads)
				assert.Equal(t, tc.attempts, sends)
			})
		})
	}
}
