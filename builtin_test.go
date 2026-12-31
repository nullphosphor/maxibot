package maxibot

import (
	"bytes"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroups(t *testing.T) {
	b := &Bot{}
	group := b.Group(Only(FromUsers(7), Private, HasText))
	var got []string
	h := func(c Context) error { got = append(got, c.Text()); return nil }
	require.NoError(t, group.Handle("/admin", h))
	require.NoError(t, group.On(MessageCreated, h))
	require.NoError(t, b.Handle("/public", h))
	require.Error(t, b.Handle("/admin", h))
	for _, u := range []Update{dialogMessage(7, 1, "/admin"), dialogMessage(8, 1, "/admin"), dialogMessage(8, 1, "/public"), dialogMessage(7, 1, " "), dialogMessage(7, 1, "ok")} {
		require.NoError(t, b.Dispatch(t.Context(), u))
	}
	msg := dialogMessage(7, 1, "/admin")
	msg.Message.Recipient.ChatType = ChatTypeChat
	msg.Message.Body.Attachments = []Attachment{Media("image", "t")}
	require.True(t, HasAttachment("image")(b.NewContext(t.Context(), msg)))
	require.NoError(t, b.Dispatch(t.Context(), msg))
	assert.Equal(t, []string{"/admin", "/public", "ok"}, got)
	require.Error(t, b.Group(Only(nil)).OnState("bad", h))
}

func TestRateLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &Bot{}
		require.NoError(t, b.Use(RateLimit(1, time.Second)))
		var seen []string
		h := func(c Context) error { seen = append(seen, c.Text()); return nil }
		require.NoError(t, b.Handle("/a", h))
		require.NoError(t, b.Handle("/b", h))
		for _, u := range []Update{dialogMessage(1, 1, "/a"), dialogMessage(1, 2, "/b"), dialogMessage(2, 1, "/b")} {
			require.NoError(t, b.Dispatch(t.Context(), u))
		}
		time.Sleep(time.Second)
		require.NoError(t, b.Dispatch(t.Context(), dialogMessage(1, 1, "/a")))
		assert.Equal(t, []string{"/a", "/b", "/a"}, seen)
	})
}

func TestRecoverAndLogger(t *testing.T) {
	var log bytes.Buffer
	b := &Bot{}
	require.NoError(t, b.Use(Logger(slog.New(slog.NewTextHandler(&log, nil))), Recover(nil)))
	boom := func(Context) error { panic("sensitive") }
	require.NoError(t, b.Handle("/boom", boom))
	err := b.Dispatch(t.Context(), commandUpdate("/boom secret"))
	require.ErrorIs(t, err, ErrHandlerPanic)
	assert.Contains(t, log.String(), "failed=true")
	assert.NotContains(t, log.String(), "sensitive")
	assert.NotContains(t, log.String(), "secret")
	var reported any
	err = Recover(func(_ Context, v any) { reported = v })(boom)(Context{})
	assert.NoError(t, err)
	assert.Equal(t, "sensitive", reported)
}
