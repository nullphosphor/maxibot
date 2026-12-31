package maxibot

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCallbackPrecedence(t *testing.T) {
	b := &Bot{}
	var hits []string
	capture := func(label string) HandlerFunc {
		return func(c Context) error {
			hits = append(hits, label+" "+c.CallbackData())
			return nil
		}
	}
	group := b.Group(Only(FromUsers(7)))
	require.NoError(t, group.OnCallbackPrefix("book:page:", capture("page")))
	require.NoError(t, b.OnCallbackPrefix("book:", capture("book")))
	require.NoError(t, b.OnCallback("book:page:0", capture("exact")))
	require.NoError(t, b.On(MessageCallback, capture("fallback")))
	require.Error(t, b.OnCallbackPrefix("", capture("invalid")))
	require.Error(t, b.OnCallbackPrefix("book:", capture("duplicate")))
	for _, payload := range []string{"book:page:0", "book:page:12", "book:read", "other"} {
		for _, user := range []int64{7, 8} {
			if user == 8 && payload != "book:page:12" {
				continue
			}
			require.NoError(t, b.Dispatch(t.Context(), Update{UpdateType: MessageCallback, Callback: &Callback{Payload: payload, User: User{UserID: user}}}))
		}
	}
	assert.Equal(t, []string{"exact book:page:0", "page 12", "book read", "fallback other"}, hits)
	assert.Empty(t, (Context{}).CallbackData())
}

func TestAnswerWithMessage(t *testing.T) {
	b := chatBot(t, chatRequest{"POST /answers?callback_id=a%2Bb", `{"notification":"OK","message":{"text":"done","attachments":[]}}`, ""})
	c := b.NewContext(t.Context(), Update{UpdateType: MessageCallback, Callback: &Callback{CallbackID: "a+b"}})
	body := Text("done")
	body.Attachments = []Attachment{}
	require.NoError(t, c.AnswerWithMessage(body, "OK"))
	require.Error(t, (Context{}).AnswerWithMessage(body, ""))
}
