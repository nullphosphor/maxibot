package maxibot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// Upload streams a single file to MAX and returns a reusable attachment.
// Supply the exact byte count. The caller owns and closes src.
func (b *Bot) Upload(ctx context.Context, kind, name string, src io.Reader, size int64) (Attachment, error) {
	switch kind {
	case "image", "file", "video", "audio":
	default:
		return Attachment{}, errors.New("maxibot: unsupported upload type")
	}
	if src == nil || size <= 0 || name == "" || strings.ContainsAny(name, "\r\n/\\") {
		return Attachment{}, errors.New("maxibot: invalid upload source or filename")
	}
	var dest struct {
		URL   string
		Token string
	}
	if err := b.request(ctx, http.MethodPost, "/uploads", url.Values{"type": {kind}}, nil, &dest); err != nil {
		return Attachment{}, err
	}
	u, err := url.Parse(dest.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return Attachment{}, errors.New("maxibot: invalid upload URL")
	}

	// Only buffer the multipart envelope, even for large files.
	var envelope bytes.Buffer
	writer := multipart.NewWriter(&envelope)
	if _, err := writer.CreateFormFile("data", name); err != nil {
		return Attachment{}, err
	}
	split := envelope.Len()
	if err := writer.Close(); err != nil {
		return Attachment{}, err
	}
	data := envelope.Bytes()
	body := io.MultiReader(bytes.NewReader(data[:split]), io.LimitReader(src, size), bytes.NewReader(data[split:]))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, dest.URL, body)
	if err != nil {
		return Attachment{}, err
	}
	req.ContentLength = int64(len(data)) + size
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", b.token)
	client := *b.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return Attachment{}, fmt.Errorf("maxibot: upload: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		failure := newError(resp.StatusCode)
		_ = json.NewDecoder(resp.Body).Decode(failure)
		return Attachment{}, failure
	}
	token := dest.Token
	if kind == "image" || kind == "file" {
		var result struct {
			Token  string
			Photos map[string]struct{ Token string }
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return Attachment{}, err
		}
		token = result.Token
		if kind == "image" {
			for _, photo := range result.Photos {
				if photo.Token != "" {
					token = photo.Token
					break
				}
			}
		}
	}
	if token == "" {
		return Attachment{}, errors.New("maxibot: missing upload token")
	}
	return Media(kind, token), nil
}
