package maxibot

import (
	"context"
	"errors"
	"iter"
	"net"
	"time"
)

// Updates long polls MAX and yields events in order. Breaking the loop or
// canceling ctx stops polling. A terminal error is yielded once with a zero
// Update. Temporary failures are retried three times with the same marker.
// Retry-After above one minute returns the error to the caller immediately.
func (b *Bot) Updates(ctx context.Context) iter.Seq2[Update, error] {
	return func(yield func(Update, error) bool) {
		var opts GetUpdatesOptions
		retries := 0
		for ctx.Err() == nil {
			page, err := b.GetUpdates(ctx, opts)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				delay := time.Second << retries
				var apiErr *Error
				if errors.As(err, &apiErr) {
					delay = max(delay, apiErr.RetryAfter)
				}
				if retries >= 3 || !retryablePollError(err) || delay > time.Minute {
					yield(Update{}, err)
					return
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
					retries++
					continue
				}
			}
			retries = 0
			for _, update := range page.Updates {
				if ctx.Err() != nil || !yield(update, nil) {
					return
				}
			}
			// An empty poll may omit the marker. Keep the last known cursor.
			if page.Marker != nil {
				opts.Marker = page.Marker
			}
		}
	}
}

func retryablePollError(err error) bool {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 429 || apiErr.StatusCode >= 500 && apiErr.StatusCode < 600
	}
	var networkErr net.Error
	return errors.As(err, &networkErr) && networkErr.Timeout()
}
