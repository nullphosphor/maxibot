package maxibot

import (
	"context"
	"errors"
	"iter"
	"net"
	"slices"
	"time"
)

// Updates long polls MAX and yields events in order. Breaking the loop or
// canceling ctx stops polling. A terminal error is yielded once with a zero
// Update. Temporary failures are retried three times with the same marker.
// Retry-After above one minute returns the error to the caller immediately.
func (b *Bot) Updates(ctx context.Context) iter.Seq2[Update, error] {
	return b.UpdatesWithOptions(ctx, PollOptions{})
}

// PollOptions configures continuous polling. A zero timeout is only supported
// for one-shot GetUpdates calls to avoid continuously polling without a wait.
type PollOptions struct {
	GetUpdatesOptions
	// SaveMarker is called after a full page is consumed, before the next poll.
	// A failed save stops polling. Upon restart a page may be replayed.
	SaveMarker func(context.Context, int64) error
}

// UpdatesWithOptions starts each iteration at the supplied marker. Breaking
// the loop leaves the current page uncommitted.
func (b *Bot) UpdatesWithOptions(ctx context.Context, options PollOptions) iter.Seq2[Update, error] {
	initial := options.GetUpdatesOptions
	initial.Types = slices.Clone(initial.Types)
	if initial.Marker != nil {
		v := *initial.Marker
		initial.Marker = &v
	}
	if initial.Timeout != nil {
		v := *initial.Timeout
		initial.Timeout = &v
	}
	return func(yield func(Update, error) bool) {
		opts := initial
		if opts.Timeout != nil && *opts.Timeout == 0 {
			yield(Update{}, errors.New("maxibot: continuous polling requires a positive timeout"))
			return
		}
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
				if ctx.Err() != nil {
					return
				}
				if options.SaveMarker != nil && (opts.Marker == nil || *opts.Marker != *page.Marker) {
					if err := options.SaveMarker(ctx, *page.Marker); err != nil {
						yield(Update{}, err)
						return
					}
				}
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
