package maxibot

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormIsolationAndRetry(t *testing.T) {
	prompt := chatRequest{"POST /messages?chat_id=1", `{"text":"Name?"}`, `{"message":{}}`}
	retry := chatRequest{"POST /messages?chat_id=1", `{"text":"Again"}`, `{"message":{}}`}
	b := chatBot(t, prompt, prompt, prompt, retry)
	ctx := t.Context()
	failure := errors.New("temporary")
	var names []string
	form := Form{Questions: []Question{{Key: "name", Prompt: "Name?", Validate: func(text string) string {
		if text == "?" {
			return "Again"
		}
		return ""
	}}}, Complete: func(c Context, a map[string]string) error {
		names = append(names, a["name"])
		if len(names) == 1 {
			return failure
		}
		return nil
	}}
	require.NoError(t, b.HandleForm("/name", form))
	form.Questions[0].Prompt = "changed"
	send := func(id int64, text string) error { return b.Dispatch(ctx, dialogMessage(id, 1, text)) }
	require.NoError(t, send(1, "/name"))
	require.NoError(t, send(2, "/name"))
	require.NoError(t, send(1, "  "))
	require.NoError(t, send(1, "?"))
	require.ErrorIs(t, send(1, "A"), failure)
	require.NoError(t, send(2, " B "))
	require.NoError(t, send(1, "C"))
	require.NoError(t, send(1, "ignored"))
	require.Equal(t, []string{"A", "B", "C"}, names)
}

func TestInvalidFormDoesNotRegisterPartialRoutes(t *testing.T) {
	b := &Bot{}
	q := Question{Key: "a", Prompt: "A?"}
	f := Form{Questions: []Question{q, q}, Complete: func(Context, map[string]string) error { return nil }}
	require.Error(t, b.HandleForm("/a", f))
	f.Questions = f.Questions[:1]
	require.Error(t, b.HandleForm("a", f))
	require.Error(t, b.HandleForm("/a", Form{}))
	require.NoError(t, b.OnState(`form:"/a":a`, func(Context) error { return nil }))
	require.Error(t, b.HandleForm("/a", f))
	require.NoError(t, b.Handle("/a", func(Context) error { return nil }))
}
