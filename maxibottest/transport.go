package maxibottest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

// Sent contains the outgoing request, with the ID assigned by the simulator.
// Edits include the resulting text and attachments after applying the patch.
type Sent struct {
	maxi.NewMessageBody
	ID     string
	Edited bool
}

type transport struct {
	user          maxi.User
	chat          maxi.Chat
	mu            sync.Mutex
	seq           int64
	latest        string
	messages      map[string]maxi.Message
	callbacks     map[string]string
	pending       []Sent
	notifications []string
	deleted       []string
	failure       error
}

func (w *transport) nextID() string {
	w.seq++
	return "mid." + strconv.FormatInt(w.seq, 10)
}

func (w *transport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer r.Body.Close()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	result, err := w.handle(r)
	if err != nil {
		if w.failure == nil {
			w.failure = err
		}
		return nil, err
	}
	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(data)), Request: r}, nil
}

func (w *transport) handle(r *http.Request) (any, error) {
	ok := map[string]bool{"success": true}
	q := r.URL.Query()
	chatID := strconv.FormatInt(w.chat.ChatID, 10)
	switch r.Method + " " + r.URL.Path {
	case "GET /chats/" + chatID:
		return w.chat, nil
	case "POST /messages", "PUT /messages":
		var body maxi.NewMessageBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		if r.Method == "PUT" {
			return ok, w.edit(q.Get("message_id"), body)
		}
		if q.Get("chat_id") != chatID && (w.chat.Type != maxi.ChatTypeDialog || q.Get("user_id") != "1") {
			return nil, errors.New("message addressed outside test dialog")
		}
		id := w.nextID()
		msg := maxi.Message{Sender: &maxi.User{UserID: 2, FirstName: "Bot", IsBot: true}, Recipient: w.recipient(), Timestamp: time.Now().UnixMilli(), Body: &maxi.MessageBody{MID: id, Seq: w.seq, Text: body.Text, Attachments: body.Attachments}}
		if body.Link != nil {
			original, exists := w.messages[body.Link.MID]
			if !exists {
				return nil, errors.New("unknown reply or forward target")
			}
			msg.Link = &maxi.LinkedMessage{Type: body.Link.Type, Message: original.Body, Sender: original.Sender}
		}
		w.record(msg, body, false)
		return map[string]maxi.Message{"message": msg}, nil
	case "DELETE /messages":
		id := q.Get("message_id")
		if !w.owned(id) {
			return nil, errors.New("cannot delete unknown or incoming message")
		}
		delete(w.messages, id)
		w.deleted = append(w.deleted, id)
		if w.latest == id {
			w.latest = ""
		}
		return ok, nil
	case "POST /answers":
		var answer maxi.CallbackAnswer
		if err := json.NewDecoder(r.Body).Decode(&answer); err != nil {
			return nil, err
		}
		id := q.Get("callback_id")
		target, exists := w.callbacks[id]
		if !exists {
			return nil, errors.New("unknown or already answered callback")
		}
		delete(w.callbacks, id)
		if answer.Message != nil {
			if err := w.edit(target, *answer.Message); err != nil {
				return nil, err
			}
		}
		if answer.Notification != "" {
			w.notifications = append(w.notifications, answer.Notification)
		}
		return ok, nil
	default:
		resource, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		return nil, fmt.Errorf("unsupported offline endpoint %s /%s", r.Method, resource)
	}
}

func (w *transport) owned(id string) bool {
	m, ok := w.messages[id]
	return ok && m.Sender != nil && m.Sender.IsBot
}

func (w *transport) edit(id string, body maxi.NewMessageBody) error {
	if !w.owned(id) {
		return errors.New("cannot edit unknown or incoming message")
	}
	msg := w.messages[id]
	current := *msg.Body
	if body.Text != nil {
		current.Text = body.Text
	}
	if body.Attachments != nil {
		current.Attachments = body.Attachments
	}
	body.Text, body.Attachments = current.Text, current.Attachments
	msg.Body = &current
	w.record(msg, body, true)
	return nil
}

func (w *transport) record(msg maxi.Message, body maxi.NewMessageBody, edited bool) {
	w.latest = msg.Body.MID
	w.messages[w.latest] = msg
	w.pending = append(w.pending, Sent{NewMessageBody: body, ID: w.latest, Edited: edited})
}
