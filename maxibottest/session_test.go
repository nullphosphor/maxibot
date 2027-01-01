package maxibottest

import (
	"errors"
	"net/http"
	"testing"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/stretchr/testify/require"
)

type forbiddenTransport struct{ t *testing.T }

func (f forbiddenTransport) RoundTrip(*http.Request) (*http.Response, error) {
	f.t.Error("original HTTP client used")
	return nil, errors.New("unexpected network")
}

func TestExistingBot(t *testing.T) {
	source, err := maxi.NewBot(maxi.Settings{Token: "test", Client: &http.Client{Transport: forbiddenTransport{t}}})
	require.NoError(t, err)
	require.NoError(t, source.Pre(func(next maxi.HandlerFunc) maxi.HandlerFunc {
		return func(c maxi.Context) error {
			if c.Text() == "start" {
				c = c.WithText("/start")
			}
			return next(c)
		}
	}))
	require.NoError(t, source.Handle("/start", func(c maxi.Context) error {
		return c.SendKeyboard("Hello", maxi.Row(maxi.CallbackButton("Profile", "profile:home")))
	}))
	require.NoError(t, source.OnCallbackPrefix("profile:", func(c maxi.Context) error {
		if c.CallbackData() != "home" || c.Sender().IsBot || !c.Message().Sender.IsBot || len(c.Update().Raw) == 0 {
			return errors.New("invalid callback")
		}
		return c.AnswerWithMessage(maxi.Text(c.Sender().FirstName, maxi.Keyboard(maxi.Row(maxi.MessageButton("Hi")))), "Done")
	}))
	require.NoError(t, source.OnMessage(maxi.TextIs("Hi"), func(c maxi.Context) error { return c.Reply("Hi there") }))
	s := New(t, source)
	require.NoError(t, s.Bot().Handle("/local", func(c maxi.Context) error { return c.Send("Local") }))
	require.NoError(t, source.Handle("/local", func(c maxi.Context) error { return c.Send("Original") }))
	s.Send("start")
	first := s.NextMessage()
	require.Equal(t, "Hello", *first.Text)
	first.Attachments[0].Payload = nil
	s.Click("Profile")
	s.ExpectNotification("Done")
	edit := s.NextMessage()
	require.True(t, edit.Edited)
	require.Equal(t, first.ID, edit.ID)
	require.Equal(t, "Tester", *edit.Text)
	s.Click("Hi")
	s.Send("/local")
	reply := s.NextMessage()
	require.Equal(t, maxi.MessageLinkTypeReply, reply.Link.Type)
	require.Equal(t, "Hi there", *reply.Text)
	s.ExpectText("Local")
	s.ExpectNoMessage()
}

func TestSessionState(t *testing.T) {
	b := new(maxi.Bot)
	require.NoError(t, b.Handle("/begin", func(c maxi.Context) error { return c.SetState("wait", nil) }))
	require.NoError(t, b.OnState("wait", func(c maxi.Context) error { return c.Send("waiting") }))
	require.NoError(t, b.OnMessage(maxi.HasAttachment("image"), func(c maxi.Context) error { return c.Send("image") }))
	a, other := New(t, b), New(t, b)
	a.Send("/begin")
	other.Send("test")
	other.ExpectNoMessage()
	other.Send("", maxi.Media("image", "fake"))
	other.ExpectText("image")
	a.Send("test")
	a.ExpectText("waiting")
}

func TestInvalidButtons(t *testing.T) {
	s := New(t)
	_, err := s.wire.click("missing")
	require.ErrorContains(t, err, "no current")
	require.NoError(t, s.Bot().Handle("/test", func(c maxi.Context) error {
		return c.SendKeyboard("choose", maxi.Row(maxi.MessageButton("A"), maxi.CallbackButton("A", "a"), maxi.LinkButton("B", "https://example.org")))
	}))
	s.Send("/test")
	s.ExpectText("choose")
	for name, want := range map[string]string{"A": "ambiguous", "B": "requires a MAX client", "C": "not found"} {
		_, err := s.wire.click(name)
		require.ErrorContains(t, err, want)
	}
}

func TestOfflineOnly(t *testing.T) {
	s := New(t)
	_, err := s.Bot().GetVideo(t.Context(), "sensitive")
	require.Error(t, err)
	require.ErrorContains(t, s.wire.failure, "unsupported offline endpoint GET /videos")
	require.NotContains(t, s.wire.failure.Error(), "sensitive")
}
