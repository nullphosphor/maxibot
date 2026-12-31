package maxibot

import (
	"context"
	"errors"
)

// Start blocks while polling and dispatching updates in order.
// It returns nil on cancellation and stops on the first polling or handler error.
// Use Updates and Dispatch directly to continue after handler errors.
func (b *Bot) Start(ctx context.Context) error {
	for update, err := range b.Updates(ctx) {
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
