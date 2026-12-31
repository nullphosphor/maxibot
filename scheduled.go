package maxibot

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"net/http"
	"net/url"
	"regexp"
	"time"
)

const (
	ScheduledMessageCreated = "scheduled_message_created"
	ScheduledMessageEdited  = "scheduled_message_edited"
	ScheduledMessageRemoved = "scheduled_message_removed"
	ScheduledMessageFailed  = "scheduled_message_failed"
)

type scheduledBody struct {
	NewMessageBody
	ScheduledAt int64 `json:"scheduled_at"`
}

func (s scheduledBody) validate() error {
	now := time.Now()
	if s.ScheduledAt <= now.UnixMilli() || s.ScheduledAt > now.Add(365*24*time.Hour).UnixMilli() {
		return errors.New("maxibot: schedule within the next 365 days")
	}
	return s.Validate()
}

// ScheduleOptions identifies one destination and an optional stable UUID v4.
// Retain the same key when retrying a request with an uncertain outcome.
type ScheduleOptions struct {
	SendMessageOptions
	IdempotencyKey string
}

var uuidV4 = regexp.MustCompile(`(?i)^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

// NewIdempotencyKey returns a random UUID v4 for a single logical operation.
func NewIdempotencyKey() string {
	var u [16]byte
	rand.Read(u[:])
	u[6] = u[6]&0x0f | 0x40
	u[8] = u[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", u[:4], u[4:6], u[6:8], u[8:10], u[10:])
}

// ScheduleMessage schedules a message. An omitted key is generated per call.
func (b *Bot) ScheduleMessage(ctx context.Context, opts ScheduleOptions, at time.Time, body NewMessageBody) (*Message, error) {
	q, err := opts.query()
	if err != nil {
		return nil, err
	}
	key := opts.IdempotencyKey
	if key == "" {
		key = NewIdempotencyKey()
	} else if !uuidV4.MatchString(key) {
		return nil, errors.New("maxibot: expected UUID v4 idempotency key")
	}
	input := scheduledBody{body, at.UnixMilli()}
	if err := input.validate(); err != nil {
		return nil, err
	}
	var result struct {
		Message *Message `json:"message"`
	}
	if err := b.requestWithKey(ctx, http.MethodPost, "/scheduled-messages", q, input, &result, key); err != nil {
		return nil, err
	}
	return checkedScheduled(result.Message)
}

func checkedScheduled(msg *Message) (*Message, error) {
	if msg == nil || msg.Body == nil || msg.Body.MID == "" {
		return nil, errors.New("maxibot: missing scheduled message ID")
	}
	return msg, nil
}

// Schedule sends a future message to the current chat or dialog.
func (c Context) Schedule(at time.Time, body NewMessageBody) (*Message, error) {
	opts, err := c.destination()
	if err != nil {
		return nil, err
	}
	return c.bot.ScheduleMessage(c.ctx, ScheduleOptions{SendMessageOptions: opts}, at, body)
}

// GetScheduledMessages lists pending messages by chat or by up to 50 IDs.
func (b *Bot) GetScheduledMessages(ctx context.Context, q MessageQuery) ([]Message, error) {
	return b.listMessages(ctx, "/scheduled-messages", q, scheduledQuery)
}

// GetScheduledMessage retrieves a pending message by its current ID.
func (b *Bot) GetScheduledMessage(ctx context.Context, id string) (*Message, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var result Message
	if err := b.request(ctx, http.MethodGet, "/scheduled-messages/"+segment, nil, nil, &result); err != nil {
		return nil, err
	}
	return checkedScheduled(&result)
}

// EditScheduledMessage returns the updated message. Changing its time may change its ID.
func (b *Bot) EditScheduledMessage(ctx context.Context, id string, at time.Time, body NewMessageBody) (*Message, error) {
	if id == "" {
		return nil, errors.New("maxibot: missing scheduled message ID")
	}
	input := scheduledBody{body, at.UnixMilli()}
	if err := input.validate(); err != nil {
		return nil, err
	}
	var result Message
	if err := b.request(ctx, http.MethodPut, "/scheduled-messages", url.Values{"message_id": {id}}, input, &result); err != nil {
		return nil, err
	}
	return checkedScheduled(&result)
}

// DeleteScheduledMessage cancels a pending message.
func (b *Bot) DeleteScheduledMessage(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("maxibot: missing scheduled message ID")
	}
	err := b.action(ctx, http.MethodDelete, "/scheduled-messages", url.Values{"message_id": {id}}, nil)
	// MAX also documents a successful deletion without a response body.
	if errors.Is(err, errEmptyResponse) {
		return nil
	}
	return err
}
