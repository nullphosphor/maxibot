package maxibot

import (
	"context"
	"errors"
)

// Start blocks while polling and dispatching updates in order.
// It returns nil on cancellation and stops on the first polling or handler error.
// Use Updates and Dispatch directly to continue after handler errors.
func (b *Bot) Start(ctx context.Context) error {
	return b.StartWithOptions(ctx, PollOptions{})
}

// StartWithOptions saves each marker only after every handler on the page succeeds.
func (b *Bot) StartWithOptions(ctx context.Context, options PollOptions) error {
	for update, err := range b.UpdatesWithOptions(ctx, options) {
		if err != nil {
			return err
		}
		if err := b.Dispatch(ctx, update); err != nil {
			if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
				return nil
			}
			return err
		}
	}
	return nil
}
