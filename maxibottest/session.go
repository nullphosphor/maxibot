// Package maxibottest exercises synchronous maxibot handlers in a private
// conversation using an in-memory MAX transport. It never starts polling.
package maxibottest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

// Session simulates a single user in a private chat. Drive it from the test
// goroutine. Handlers must finish their work before returning.
type Session struct {
	t    testing.TB
	bot  *maxi.Bot
	wire *transport
}

// New creates an offline bot or snapshots the routes of one existing bot.
// The new bot uses a dummy token and fresh memory store. Arbitrary application
// code, external clients, and closures capturing the original bot are not
// sandboxed. Register on s.Bot() directly for fully independent fixtures.
func New(t testing.TB, source ...*maxi.Bot) *Session {
	t.Helper()
	w := &transport{messages: make(map[string]maxi.Message), callbacks: make(map[string]string)}
	cfg := maxi.Settings{Token: "offline", URL: "https://max.invalid", Client: &http.Client{Transport: w}}
	var b *maxi.Bot
	var err error
	switch {
	case len(source) == 0:
		b, err = maxi.NewBot(cfg)
	case len(source) == 1 && source[0] != nil:
		b, err = source[0].Clone(cfg)
	default:
		t.Fatal("maxibottest: expected zero or one non-nil bot")
	}
	if err != nil {
		t.Fatalf("maxibottest: setup: %v", err)
	}
	return &Session{t: t, bot: b, wire: w}
}

// Bot returns the offline bot. Register routes here before sending events.
func (s *Session) Bot() *maxi.Bot { return s.bot }

// Send delivers a message_created event, optionally with attachments.
func (s *Session) Send(text string, attachments ...maxi.Attachment) {
	s.t.Helper()
	s.dispatch(s.wire.incoming(text, attachments))
}

func (s *Session) dispatch(u maxi.Update) {
	s.t.Helper()
	// Exercise the same JSON decoder and Raw field as polling and webhooks.
	raw, err := json.Marshal(u)
	if err == nil {
		err = json.Unmarshal(raw, &u)
	}
	if err == nil {
		err = s.bot.Dispatch(s.t.Context(), u)
	}
	s.wire.mu.Lock()
	failure := s.wire.failure
	s.wire.mu.Unlock()
	if failure != nil {
		s.t.Fatalf("maxibottest: %v", failure)
	}
	if err != nil {
		s.t.Fatalf("maxibottest: %s: %v", u.UpdateType, err)
	}
}

// Click presses one uniquely labelled callback or message button on the
// latest outgoing message. ExpectText does not discard its keyboard.
func (s *Session) Click(label string) {
	s.t.Helper()
	u, err := s.wire.click(label)
	if err != nil {
		s.t.Fatalf("maxibottest: %v", err)
	}
	s.dispatch(u)
}

// NextMessage consumes the oldest pending send or edit, including its markup.
func (s *Session) NextMessage() Sent {
	s.t.Helper()
	w := s.wire
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.pending) == 0 {
		s.t.Fatal("maxibottest: expected a message, but the queue is empty")
	}
	sent := w.pending[0]
	w.pending = w.pending[1:]
	// Keep mutations by assertions separate from the simulated keyboard.
	data, err := json.Marshal(sent)
	var snapshot Sent
	if err != nil || json.Unmarshal(data, &snapshot) != nil {
		s.t.Fatal("maxibottest: could not copy message")
	}
	return snapshot
}

// ExpectText consumes one outgoing message and compares its exact text.
func (s *Session) ExpectText(want string) {
	s.t.Helper()
	got := s.NextMessage()
	if got.Text == nil {
		s.t.Fatalf("maxibottest: expected %q, message has no text", want)
	}
	if *got.Text != want {
		s.t.Fatalf("maxibottest: expected %q, got %q", want, *got.Text)
	}
}

// ExpectNoMessage fails when any send or edit is still pending.
func (s *Session) ExpectNoMessage() {
	s.t.Helper()
	s.wire.mu.Lock()
	defer s.wire.mu.Unlock()
	if n := len(s.wire.pending); n > 0 {
		s.t.Fatalf("maxibottest: %d unexpected messages", n)
	}
}

// ExpectNotification consumes a nonempty callback notification. Notifications
// are queued separately from messages, so checking them is optional.
func (s *Session) ExpectNotification(want string) {
	s.t.Helper()
	w := s.wire
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.notifications) == 0 {
		s.t.Fatalf("maxibottest: expected notification %q, queue is empty", want)
	}
	got := w.notifications[0]
	w.notifications = w.notifications[1:]
	if got != want {
		s.t.Fatalf("maxibottest: expected notification %q, got %q", want, got)
	}
}

func actor() maxi.User { return maxi.User{UserID: 1, FirstName: "Tester"} }
func recipient() maxi.Recipient {
	id := int64(100)
	return maxi.Recipient{ChatID: &id, ChatType: maxi.ChatTypeDialog}
}

func (w *transport) incoming(text string, attachments []maxi.Attachment) maxi.Update {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now().UnixMilli()
	user := actor()
	msg := maxi.Message{Sender: &user, Recipient: recipient(), Timestamp: now, Body: &maxi.MessageBody{MID: w.nextID(), Text: &text, Attachments: attachments}}
	w.messages[msg.Body.MID] = msg
	return maxi.Update{UpdateType: maxi.MessageCreated, Timestamp: now, Message: &msg}
}

func (w *transport) click(label string) (maxi.Update, error) {
	w.mu.Lock()
	msg, ok := w.messages[w.latest]
	w.mu.Unlock()
	if !ok {
		return maxi.Update{}, fmt.Errorf("no current bot message for button %q", label)
	}
	var found *maxi.Button
	for _, a := range msg.Body.Attachments {
		if a.Type != "inline_keyboard" {
			continue
		}
		rows, err := a.DecodeKeyboard()
		if err != nil {
			return maxi.Update{}, err
		}
		for _, row := range rows {
			for _, button := range row {
				if button.Text == label {
					if found != nil {
						return maxi.Update{}, fmt.Errorf("ambiguous button %q", label)
					}
					found = &button
				}
			}
		}
	}
	if found == nil {
		return maxi.Update{}, fmt.Errorf("button %q not found", label)
	}
	switch found.Type {
	case "message":
		return w.incoming(found.Text, nil), nil
	case "callback":
		w.mu.Lock()
		defer w.mu.Unlock()
		id := w.nextID()
		w.callbacks[id] = msg.Body.MID
		now := time.Now().UnixMilli()
		return maxi.Update{UpdateType: maxi.MessageCallback, Message: &msg, Timestamp: now, Callback: &maxi.Callback{CallbackID: id, Payload: found.Payload, User: actor(), Timestamp: now}}, nil
	default:
		return maxi.Update{}, fmt.Errorf("button %q requires a MAX client (%s)", label, found.Type)
	}
}

// ExpectDeleted checks the next deletion against a previous Sent.ID.
func (s *Session) ExpectDeleted(id string) {
	s.t.Helper()
	w := s.wire
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.deleted) == 0 {
		s.t.Fatalf("maxibottest: expected deletion of %q, queue is empty", id)
	}
	got := w.deleted[0]
	w.deleted = w.deleted[1:]
	if got != id {
		s.t.Fatalf("maxibottest: expected deletion of %q, got %q", id, got)
	}
}
