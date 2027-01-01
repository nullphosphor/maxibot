package maxibot

import (
	"context"
	"errors"
	"iter"
	"net"
	"slices"
)

// Updates long polls MAX and yields events in order. Breaking the loop or
// canceling ctx stops polling. A terminal error is yielded once with a zero
// Update. By default temporary failures are retried three times with the same marker.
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
	pages := b.pollPages(ctx, options)
	return func(yield func(Update, error) bool) {
		for page, err := range pages {
			if err != nil {
				yield(Update{}, err)
				return
			}
			for _, u := range page.Updates {
				if ctx.Err() != nil || !yield(u, nil) {
					return
				}
			}
		}
	}
}

// A consumer has to accept the complete page before advancing its marker.
func (b *Bot) pollPages(ctx context.Context, options PollOptions) iter.Seq2[*UpdateList, error] {
	waits := b.retryPolicy().Poll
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
	return func(yield func(*UpdateList, error) bool) {
		opts := initial
		if opts.Timeout != nil && *opts.Timeout == 0 {
			yield(nil, errors.New("maxibot: continuous polling requires a positive timeout"))
			return
		}
		retries := 0
		for ctx.Err() == nil {
			page, err := b.GetUpdates(ctx, opts)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				if !retryablePollError(err) {
					yield(nil, err)
					return
				}
				if failure := waitRetry(ctx, waits, retries, err); failure != nil {
					if ctx.Err() == nil {
						yield(nil, failure)
					}
					return
				}
				retries++
				continue
			}
			retries = 0
			if ctx.Err() != nil || !yield(page, nil) {
				return
			}
			// A consumed nonempty page must advance before we poll again.
			if ctx.Err() != nil {
				return
			}
			if len(page.Updates) > 0 && (page.Marker == nil || (opts.Marker != nil && *opts.Marker == *page.Marker)) {
				yield(nil, errors.New("maxibot: nonempty update page did not advance the marker"))
				return
			}
			// An empty poll may omit the marker. Keep the last known cursor.
			if page.Marker != nil {
				if options.SaveMarker != nil && (opts.Marker == nil || *opts.Marker != *page.Marker) {
					if err := options.SaveMarker(ctx, *page.Marker); err != nil {
						yield(nil, err)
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
