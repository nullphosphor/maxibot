package maxibot

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// MessageQuery selects a chat's history or a list of IDs. For comments,
// the post ID is supplied separately and ChatID must be nil.
// Before and After are Unix milliseconds. Count zero uses MAX's default.
type MessageQuery struct {
	ChatID        *int64
	IDs           []string
	Before, After *int64
	Count         int
}

type queryKind int

const (
	historyQuery queryKind = iota
	commentQuery
	scheduledQuery
)

func (q MessageQuery) values(kind queryKind) (url.Values, error) {
	comments := kind == commentQuery
	scheduled := kind == scheduledQuery
	v := url.Values{}
	if comments && q.ChatID != nil {
		return nil, errors.New("maxibot: comments require a post ID instead of a chat ID")
	}
	if q.IDs != nil {
		if len(q.IDs) == 0 || q.ChatID != nil || q.Before != nil || q.After != nil || q.Count != 0 {
			return nil, errors.New("maxibot: provide nonempty IDs without pagination or chat ID")
		}
		if scheduled && len(q.IDs) > 50 {
			return nil, errors.New("maxibot: at most 50 scheduled message IDs")
		}
		for _, id := range q.IDs {
			if id == "" || strings.Contains(id, ",") {
				return nil, errors.New("maxibot: invalid message ID")
			}
		}
		key := "message_ids"
		if comments {
			key = "comment_ids"
		}
		v.Set(key, strings.Join(q.IDs, ","))
		return v, nil
	}
	if !comments {
		if q.ChatID == nil {
			return nil, errors.New("maxibot: missing chat ID or message IDs")
		}
		v.Set("chat_id", strconv.FormatInt(*q.ChatID, 10))
	}
	if q.Count < 0 || q.Count > 100 {
		return nil, errors.New("maxibot: count must be 1–100 or zero for default")
	}
	if q.Count != 0 {
		v.Set("count", strconv.Itoa(q.Count))
	}
	before, after := "before", "after"
	// GET /messages calls its upper bound "from" and its lower bound "to".
	if !comments && !scheduled {
		before, after = "from", "to"
	}
	if q.Before != nil {
		v.Set(before, strconv.FormatInt(*q.Before, 10))
	}
	if q.After != nil {
		v.Set(after, strconv.FormatInt(*q.After, 10))
	}
	if q.Before != nil && *q.Before < 0 || q.After != nil && *q.After < 0 || q.Before != nil && q.After != nil && *q.After > *q.Before {
		return nil, errors.New("maxibot: invalid time range")
	}
	return v, nil
}

func (b *Bot) listMessages(ctx context.Context, path string, q MessageQuery, kind queryKind) ([]Message, error) {
	values, err := q.values(kind)
	if err != nil {
		return nil, err
	}
	var result struct {
		Messages []Message `json:"messages"`
	}
	if err := b.request(ctx, http.MethodGet, path, values, nil, &result); err != nil {
		return nil, err
	}
	if result.Messages == nil {
		return nil, errors.New("maxibot: missing messages list")
	}
	return result.Messages, nil
}

// GetMessages retrieves a batch of messages or channel posts.
func (b *Bot) GetMessages(ctx context.Context, q MessageQuery) ([]Message, error) {
	return b.listMessages(ctx, "/messages", q, historyQuery)
}

func pathID(id string) (string, error) {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\") {
		return "", errors.New("maxibot: invalid path ID")
	}
	return url.PathEscape(id), nil
}

// VideoInfo contains metadata and temporary playback URLs keyed by quality.
type VideoInfo struct {
	Token     string            `json:"token"`
	URLs      map[string]string `json:"urls"`
	Thumbnail *struct {
		PhotoID int64  `json:"photo_id"`
		Token   string `json:"token"`
		URL     string `json:"url"`
	} `json:"thumbnail"`
	Width    int `json:"width"`
	Height   int `json:"height"`
	Duration int `json:"duration"`
}

// GetVideo retrieves video metadata. URLs can be nil for unavailable videos.
func (b *Bot) GetVideo(ctx context.Context, token string) (*VideoInfo, error) {
	segment, err := pathID(token)
	if err != nil {
		return nil, err
	}
	var result VideoInfo
	if err := b.request(ctx, http.MethodGet, "/videos/"+segment, nil, nil, &result); err != nil {
		return nil, err
	}
	if result.Token == "" {
		return nil, errors.New("maxibot: missing video token")
	}
	return &result, nil
}
