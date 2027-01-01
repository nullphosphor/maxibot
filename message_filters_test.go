package maxibot

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMessageRoutes(t *testing.T) {
	b := &Bot{}
	var hits []string
	record := func(s string) HandlerFunc { return func(Context) error { hits = append(hits, s); return nil } }
	require.NoError(t, b.On(MessageCreated, record("fallback")))
	require.NoError(t, b.Handle("/go", record("command")))
	require.NoError(t, b.OnState("step", record("state")))
	f := All(Private, Not(TextPrefix("#")), Any(TextIs("Привет", "Hi"), TextMatches(regexp.MustCompile(`^[0-9]+$`))))
	group := b.Group(func(next HandlerFunc) HandlerFunc {
		return func(c Context) error { hits = append(hits, "middleware"); return next(c) }
	})
	require.NoError(t, group.OnMessage(f, record("specific")))
	require.NoError(t, b.OnMessage(HasText, record("general")))
	require.Error(t, b.OnMessage(Not(nil), record("invalid")))
	require.Error(t, b.OnMessage(Any(HasText, nil), record("invalid")))
	require.Error(t, b.OnMessage(TextMatches(nil), record("invalid")))
	require.Error(t, b.OnMessage(All(), record("invalid")))
	require.Error(t, b.OnMessage(HasText, nil))
	for _, text := range []string{"/go", " ПРИВЕТ ", "42", "#x", ""} {
		require.NoError(t, b.Dispatch(t.Context(), dialogMessage(1, 1, text)))
	}
	u := dialogMessage(1, 1, "Hi")
	require.NoError(t, b.NewContext(t.Context(), u).SetState("step", nil))
	require.NoError(t, b.Dispatch(t.Context(), u))
	require.Equal(t, []string{"command", "middleware", "specific", "middleware", "specific", "general", "fallback", "state"}, hits)
}
