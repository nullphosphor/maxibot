package maxibot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var errEmptyResponse = fmt.Errorf("maxibot: empty response: %w", io.EOF)

func (b *Bot) request(
	ctx context.Context,
	method, endpoint string,
	query url.Values,
	body, result any,
) error {
	return b.requestWithKey(ctx, method, endpoint, query, body, result, "")
}

func (b *Bot) requestWithKey(ctx context.Context, method, endpoint string, query url.Values, body, result any, key string) error {
	var waits []time.Duration
	if endpoint != "/updates" {
		waits = b.retryPolicy().RateLimit
	}
	for attempt := 0; ; attempt++ {
		err := b.requestOnce(ctx, method, endpoint, query, body, result, key)
		api, ok := err.(*Error)
		if !ok || api.StatusCode != http.StatusTooManyRequests {
			return err
		}
		if err := waitRetry(ctx, waits, attempt, err); err != nil {
			return err
		}
	}
}

func (b *Bot) requestOnce(ctx context.Context, method, endpoint string, query url.Values, body, result any, key string) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("maxibot: marshal request body: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	requestURL, err := url.JoinPath(b.url, endpoint)
	if err != nil {
		return fmt.Errorf("maxibot: build request URL: %w", err)
	}

	parsed, err := url.Parse(requestURL)
	if err != nil {
		return fmt.Errorf("maxibot: parse url: %w", err)
	}

	parsed.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, parsed.String(), reader)
	if err != nil {
		return fmt.Errorf("maxibot: create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", b.token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	if err := b.requestLimit.Load().wait(ctx); err != nil {
		return err
	}
	client := *b.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return &TransportError{Method: method, cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return responseError(resp)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			if errors.Is(err, io.EOF) {
				return errEmptyResponse
			}
			return fmt.Errorf("maxibot: decode response: %w", err)
		}
	} else {
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			return fmt.Errorf("maxibot: discard response body: %w", err)
		}
	}
	return nil
}
