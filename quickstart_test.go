package maxibot

import (
	"context"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestQuickstart(t *testing.T) {
	t.Setenv("MAX_CA_FILE", "")
	t.Setenv("MAX_USE_BUNDLED_CA", "")
	t.Setenv("MAX_BOT_TOKEN", " ")
	_, err := NewFromEnv()
	require.ErrorIs(t, err, ErrMissingToken)
	t.Setenv("MAX_BOT_TOKEN", " test ")
	bot, err := NewFromEnv()
	require.NoError(t, err)
	require.Equal(t, "test", bot.token)
	require.Nil(t, bot.client.Transport)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	h := func(Context) error { return nil }
	require.NoError(t, Run(ctx, Commands{"/ping": h}))
	for _, bad := range []Commands{nil, {"ping": h}, {"/nil": nil}} {
		require.Error(t, Run(ctx, bad))
	}
	t.Setenv("MAX_USE_BUNDLED_CA", "1")
	client, err := HTTPClientFromEnv()
	require.NoError(t, err)
	cfg := client.Transport.(*http.Transport).TLSClientConfig
	require.False(t, cfg.InsecureSkipVerify)
	require.NotNil(t, cfg.RootCAs)
	path := t.TempDir() + "/root.crt"
	t.Setenv("MAX_CA_FILE", path)
	_, err = HTTPClientFromEnv()
	require.ErrorContains(t, err, "either")
	t.Setenv("MAX_USE_BUNDLED_CA", "0")
	_, err = HTTPClientFromEnv()
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, os.WriteFile(path, bundledRoot, 0600))
	_, err = HTTPClientFromEnv()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, []byte("bad"), 0600))
	_, err = HTTPClientFromEnv()
	require.Error(t, err)
}

func TestTransportDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		cause error
		want  string
	}{
		{&net.DNSError{Name: "sensitive"}, "DNS"}, {x509.UnknownAuthorityError{}, "MAX_USE_BUNDLED_CA"},
		{context.DeadlineExceeded, "timed out"}, {errors.New("sensitive"), "transport failure"},
	} {
		bot := pollingBot(t, func(*http.Request) (*http.Response, error) { return nil, tc.cause })
		_, err := bot.GetVideo(t.Context(), "sensitive")
		var transport *TransportError
		require.ErrorAs(t, err, &transport)
		require.Equal(t, "GET", transport.Method)
		require.ErrorIs(t, err, tc.cause)
		require.ErrorContains(t, err, tc.want)
		require.NotContains(t, err.Error(), "sensitive")
	}
}

func TestIndependentDialogs(t *testing.T) {
	bot := &Bot{}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	entered := make(chan int64, 2)
	release := make(chan struct{})
	done := make(chan error, 2)
	require.NoError(t, bot.OnState("step", func(c Context) error {
		entered <- c.Sender().UserID
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}))
	for _, id := range []int64{1, 2} {
		u := dialogMessage(id, 1, "next")
		require.NoError(t, bot.NewContext(ctx, u).SetState("step", nil))
		go func() { done <- bot.Dispatch(ctx, u) }()
	}
	for range 2 {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("independent dialogs blocked each other")
		}
	}
	close(release)
	for range 2 {
		require.NoError(t, <-done)
	}
	require.Empty(t, bot.dialogs.active)
}

func TestCommandPolling(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls int
	bot := pollingBot(t, func(r *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, 1, calls)
		return pollResponse(200, `{"updates":[{"update_type":"message_created","message":{"sender":{"user_id":1},"body":{"text":"/ping test"}}}]}`)
	})
	require.NoError(t, bot.runCommands(ctx, Commands{"/ping": func(c Context) error {
		require.Equal(t, []string{"test"}, c.Args())
		cancel()
		return nil
	}}))
	require.Equal(t, 1, calls)
}
