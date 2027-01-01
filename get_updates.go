package maxibot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// GetUpdatesOptions controls one GET /updates request.
type GetUpdatesOptions struct {
	Limit   int      // 1–1000, or zero for the server default.
	Timeout *int     // Seconds (0–90). Nil uses the server default, zero returns immediately.
	Marker  *int64   // Pass the previous page's marker after processing its updates.
	Types   []string // Empty requests all event types.
}

// UpdateList contains one page of events and the cursor for the next request.
type UpdateList struct {
	Updates []Update `json:"updates"`
	Marker  *int64   `json:"marker"`
}

// Update exposes common event fields and keeps the full payload for other event types.
type Update struct {
	Title       string          `json:"title,omitempty"`
	MutedUntil  *int64          `json:"muted_until,omitempty"`
	InviterID   *int64          `json:"inviter_id,omitempty"`
	AdminID     *int64          `json:"admin_id,omitempty"`
	BotID       *int64          `json:"bot_id,omitempty"`
	IsChannel   *bool           `json:"is_channel,omitempty"`
	IsAdmin     *bool           `json:"is_admin,omitempty"`
	Permissions []string        `json:"permissions,omitempty"`
	Reason      *int            `json:"reason,omitempty"`
	UserID      *int64          `json:"user_id,omitempty"`
	UserLocale  string          `json:"user_locale,omitempty"`
	PostID      string          `json:"post_id,omitempty"`
	CommentID   string          `json:"comment_id,omitempty"`
	Callback    *Callback       `json:"callback,omitempty"`
	ChatID      *int64          `json:"chat_id,omitempty"`
	User        *User           `json:"user,omitempty"`
	Payload     string          `json:"payload,omitempty"`
	MessageID   string          `json:"message_id,omitempty"`
	UpdateType  string          `json:"update_type"`
	Timestamp   int64           `json:"timestamp"` // Unix milliseconds.
	Message     *Message        `json:"message,omitempty"`
	Raw         json.RawMessage `json:"-"`
}

// UnmarshalJSON retains event-specific fields even for unknown update types.
func (u *Update) UnmarshalJSON(data []byte) error {
	type plain Update
	var decoded plain
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*u = Update(decoded)
	u.Raw = append(json.RawMessage(nil), data...)
	return nil
}

// ErrMissingUpdates indicates a missing or null updates array in a successful response.
var ErrMissingUpdates = errors.New("maxibot: GetUpdates response missing updates")

// GetUpdates fetches one batch of events. Disable webhooks before polling.
// For long polls, set the HTTP client timeout above the requested wait time.
func (b *Bot) GetUpdates(ctx context.Context, opts GetUpdatesOptions) (*UpdateList, error) {
	query := url.Values{}
	if opts.Limit < 0 || opts.Limit > 1000 {
		return nil, errors.New("maxibot: GetUpdates limit must be between 1 and 1000 or zero for default")
	}
	if opts.Limit != 0 {
		query.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.Timeout != nil {
		if *opts.Timeout < 0 || *opts.Timeout > 90 {
			return nil, errors.New("maxibot: GetUpdates timeout must be between 0 and 90 seconds")
		}
		query.Set("timeout", strconv.Itoa(*opts.Timeout))
	}
	if opts.Marker != nil {
		query.Set("marker", strconv.FormatInt(*opts.Marker, 10))
	}
	if len(opts.Types) > 0 {
		query.Set("types", strings.Join(opts.Types, ","))
	}
	var page UpdateList
	if err := b.request(ctx, http.MethodGet, "/updates", query, nil, &page); err != nil {
		return nil, fmt.Errorf("maxibot: execute GetUpdates: %w", err)
	}
	if page.Updates == nil {
		return nil, ErrMissingUpdates
	}
	return &page, nil
}
