package maxibot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

// UploadTarget contains a temporary upload URL and optional media token.
// Keep both private and do not log them.
type UploadTarget struct {
	URL   string `json:"url"`
	Token string `json:"token,omitempty"`
}

// CreateUpload requests an upload destination for a custom transport.
// For a complete multipart upload use Upload instead.
func (b *Bot) CreateUpload(ctx context.Context, kind string) (*UploadTarget, error) {
	switch kind {
	case "image", "file", "video", "audio":
	default:
		return nil, errors.New("maxibot: unsupported upload type")
	}
	var dest UploadTarget
	if err := b.request(ctx, http.MethodPost, "/uploads", url.Values{"type": {kind}}, nil, &dest); err != nil {
		return nil, err
	}
	u, err := url.Parse(dest.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return nil, errors.New("maxibot: invalid upload URL")
	}

	return &dest, nil
}

// Upload streams a single file to MAX and returns a reusable attachment.
// Supply the exact byte count. The caller owns and closes src.
func (b *Bot) Upload(ctx context.Context, kind, name string, src io.Reader, size int64) (Attachment, error) {
	if src == nil || size <= 0 || name == "" || strings.ContainsAny(name, "\r\n/\\") {
		return Attachment{}, errors.New("maxibot: invalid upload source or filename")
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
	if size > math.MaxInt64-int64(len(data)) {
		return Attachment{}, errors.New("maxibot: upload size exceeds HTTP content length")
	}
	dest, err := b.CreateUpload(ctx, kind)
	if err != nil {
		return Attachment{}, err
	}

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
		return Attachment{}, responseError(resp)
	}
	token := dest.Token
	if kind == "image" || kind == "file" {
		var result struct {
			Token  string
			Photos Photos
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return Attachment{}, err
		}
		token = result.Token
		if kind == "image" {
			if len(result.Photos) > 1 {
				return ImagePhotos(result.Photos)
			}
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
