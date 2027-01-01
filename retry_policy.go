package maxibot

import (
	"context"
	"errors"
	"slices"
	"time"
)

// RetryPolicy lists waits before successive retries. Nil Poll and Upload
// use 1s, 2s, 4s. Non-nil empty slices disable retries. RateLimit is opt-in.
type RetryPolicy struct {
	Poll      []time.Duration // Continuous polling only.
	RateLimit []time.Duration // Explicit HTTP 429 on API calls other than GET /updates.
	Upload    []time.Duration // SendUpload after attachment.not.ready, without re-uploading.
}

// SetRetryPolicy installs an independent copy for future operations.
func (b *Bot) SetRetryPolicy(p RetryPolicy) error {
	for _, list := range [][]time.Duration{p.Poll, p.RateLimit, p.Upload} {
		for _, d := range list {
			if d <= 0 || d > time.Minute {
				return errors.New("maxibot: retry delay must be positive and at most one minute")
			}
		}
	}
	b.retry.Store(&RetryPolicy{Poll: slices.Clone(p.Poll), RateLimit: slices.Clone(p.RateLimit), Upload: slices.Clone(p.Upload)})
	return nil
}

var defaultWaits = []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}

func (b *Bot) retryPolicy() RetryPolicy {
	var p RetryPolicy
	if current := b.retry.Load(); current != nil {
		p = *current
	}
	if p.Poll == nil {
		p.Poll = defaultWaits
	}
	if p.Upload == nil {
		p.Upload = defaultWaits
	}
	return p
}

func waitRetry(ctx context.Context, waits []time.Duration, attempt int, err error) error {
	if attempt >= len(waits) {
		return err
	}
	delay := waits[attempt]
	var api *Error
	if errors.As(err, &api) {
		delay = max(delay, api.RetryAfter)
	}
	if delay > time.Minute {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}
