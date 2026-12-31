package maxibot

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

const (
	CommentCreated = "comment_created"
	CommentEdited  = "comment_edited"
	CommentRemoved = "comment_removed"
)

func commentsPath(postID string) (string, error) {
	segment, err := pathID(postID)
	if err != nil {
		return "", err
	}
	return "/messages/" + segment + "/comments", nil
}

// GetComments reads one page of comments under a channel post.
func (b *Bot) GetComments(ctx context.Context, postID string, q MessageQuery) ([]Message, error) {
	path, err := commentsPath(postID)
	if err != nil {
		return nil, err
	}
	return b.listMessages(ctx, path, q, commentQuery)
}

// GetComment fetches a single comment under a channel post.
func (b *Bot) GetComment(ctx context.Context, postID, id string) (*Message, error) {
	path, err := commentsPath(postID)
	if err != nil {
		return nil, err
	}
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var result Message
	if err := b.request(ctx, http.MethodGet, path+"/"+segment, nil, nil, &result); err != nil {
		return nil, err
	}
	if result.Body == nil || result.Body.MID == "" {
		return nil, errors.New("maxibot: missing comment body")
	}
	return &result, nil
}

func validateComment(body NewMessageBody) error {
	if body.Text == nil || strings.TrimSpace(*body.Text) == "" || body.Attachments != nil || body.Notify != nil {
		return errors.New("maxibot: comments require text and do not support attachments or notify")
	}
	if body.Link != nil && (body.Link.Type != MessageLinkTypeReply || body.Link.MID == "") {
		return errors.New("maxibot: invalid comment reply")
	}
	return body.Validate()
}

// SendComment posts text or a reply in a channel's comment thread.
func (b *Bot) SendComment(ctx context.Context, postID string, body NewMessageBody) (*Message, error) {
	path, err := commentsPath(postID)
	if err != nil {
		return nil, err
	}
	if err := validateComment(body); err != nil {
		return nil, err
	}
	var result struct {
		Message *Message `json:"message"`
	}
	if err := b.request(ctx, http.MethodPost, path, nil, body, &result); err != nil {
		return nil, err
	}
	if result.Message == nil {
		return nil, errors.New("maxibot: missing comment")
	}
	return result.Message, nil
}

// EditComment updates a comment without changing its parent post.
func (b *Bot) EditComment(ctx context.Context, postID, id string, body NewMessageBody) error {
	if err := validateComment(body); err != nil {
		return err
	}
	return b.changeComment(ctx, http.MethodPut, postID, id, body)
}

// DeleteComment removes a single comment.
func (b *Bot) DeleteComment(ctx context.Context, postID, id string) error {
	return b.changeComment(ctx, http.MethodDelete, postID, id, nil)
}

func (b *Bot) changeComment(ctx context.Context, method, postID, id string, body any) error {
	path, err := commentsPath(postID)
	if err != nil {
		return err
	}
	if id == "" {
		return errors.New("maxibot: missing comment ID")
	}
	return b.action(ctx, method, path, url.Values{"comment_id": {id}}, body)
}

func (c Context) isComment() bool {
	switch c.update.UpdateType {
	case CommentCreated, CommentEdited, CommentRemoved:
		return true
	}
	return false
}

func (c Context) commentPost() string {
	if msg := c.Message(); msg != nil && msg.Recipient.PostID != nil {
		return *msg.Recipient.PostID
	}
	return c.update.PostID
}
