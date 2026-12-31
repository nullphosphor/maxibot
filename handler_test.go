package maxibot

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandle(t *testing.T) {
	b := &Bot{}
	handler := func(Context) error { return nil }
	for _, cmd := range []string{"", "/", "ping", "/ping test", "/ping\n"} {
		require.Error(t, b.Handle(cmd, handler))
	}
	require.Error(t, b.Handle("/ping", nil))
	require.NoError(t, b.Handle("/ping", handler))
	require.Error(t, b.Handle("/ping", handler))
	require.NoError(t, b.Handle("/start", handler))
}

func TestDispatch(t *testing.T) {
	b := &Bot{}
	failure := errors.New("handler failed")
	var received []string
	require.NoError(t, b.Handle("/ping", func(c Context) error {
		assert.Same(t, b, c.Bot())
		received = append(received, c.Text())
		return failure
	}))
	require.Error(t, b.Handle("/ping", func(Context) error { return nil }))
	user := &User{UserID: 42}
	for _, tc := range []struct {
		event, text string
		sender      *User
		want        error
	}{
		{"message_created", "/ping", user, failure},
		{"message_created", "/ping hello", user, failure},
		{"message_created", "/ping\t123", user, failure},
		{"message_created", "/pingpong", user, nil},
		{"message_created", "/PING", user, nil},
		{"message_created", "hello /ping", user, nil},
		{"message_edited", "/ping", user, nil},
		{"message_created", "/ping", nil, nil},
		{"message_created", "/ping", &User{IsBot: true}, nil},
	} {
		msg := &Message{Sender: tc.sender, Body: &MessageBody{Text: &tc.text}}
		err := b.Dispatch(t.Context(), Update{UpdateType: tc.event, Message: msg})
		assert.ErrorIs(t, err, tc.want)
	}
	assert.NoError(t, b.Dispatch(t.Context(), Update{UpdateType: "message_created"}))
	assert.Equal(t, []string{"/ping", "/ping hello", "/ping\t123"}, received)
}
