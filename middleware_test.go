package maxibot

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func commandUpdate(text string) Update {
	return Update{UpdateType: "message_created", Message: &Message{Sender: &User{UserID: 1}, Body: &MessageBody{Text: &text}}}
}

func TestMiddlewareOrder(t *testing.T) {
	b := &Bot{}
	var trace []string
	wrap := func(name string) MiddlewareFunc {
		return func(next HandlerFunc) HandlerFunc {
			return func(c Context) error {
				trace = append(trace, name+" before")
				err := next(c)
				trace = append(trace, name+" after")
				return err
			}
		}
	}
	failure := errors.New("failed")
	handler := func(c Context) error { trace = append(trace, c.Text()); return failure }
	require.NoError(t, b.Handle("/old", handler))
	require.NoError(t, b.Use(wrap("a"), wrap("b")))
	require.NoError(t, b.Handle("/new", handler))
	assert.ErrorIs(t, b.Dispatch(t.Context(), commandUpdate("/old")), failure)
	assert.NoError(t, b.Dispatch(t.Context(), commandUpdate("/unknown")))
	assert.ErrorIs(t, b.Dispatch(t.Context(), commandUpdate("/new")), failure)
	assert.Equal(t, []string{"/old", "a before", "b before", "/new", "b after", "a after"}, trace)
}

func TestMiddlewareStopsDispatch(t *testing.T) {
	b := &Bot{}
	denied := errors.New("denied")
	require.NoError(t, b.Use(func(HandlerFunc) HandlerFunc {
		return func(Context) error { return denied }
	}))
	require.NoError(t, b.Handle("/admin", func(Context) error {
		t.Fatal("blocked handler ran")
		return nil
	}))
	assert.ErrorIs(t, b.Dispatch(t.Context(), commandUpdate("/admin")), denied)
}

func TestInvalidMiddleware(t *testing.T) {
	b := &Bot{}
	broken := func(HandlerFunc) HandlerFunc { return nil }
	handler := func(Context) error { return nil }
	require.Error(t, b.Use(broken, nil))
	require.NoError(t, b.Handle("/ok", handler))
	require.NoError(t, b.Use(broken))
	require.Error(t, b.Handle("/broken", handler))
}
