package maxibot

import (
	"context"
	"errors"
	"sync"
	"time"
)

// WorkerOptions configures bounded parallel long polling.
type WorkerOptions struct {
	PollOptions
	Workers int
	// ShutdownTimeout allows active handlers to finish after cancellation.
	// Zero cancels immediately. Handlers must honor their context.
	ShutdownTimeout time.Duration
}

// StartConcurrent processes one page at a time. Events from the same actor
// are dispatched in order, even across chats. Actorless events use the chat
// as their key. A failure stops new work and leaves the page uncommitted.
// Cancellation stops polling, then waits for all started handlers to return.
func (b *Bot) StartConcurrent(ctx context.Context, o WorkerOptions) error {
	if o.Workers < 1 || o.ShutdownTimeout < 0 {
		return errors.New("maxibot: expected positive worker count and non-negative shutdown timeout")
	}
	work := ctx
	if o.ShutdownTimeout > 0 {
		var cancel context.CancelFunc
		work, cancel = context.WithCancel(context.WithoutCancel(ctx))
		defer cancel()
		stopped := make(chan struct{})
		defer close(stopped)
		go func() {
			select {
			case <-stopped:
				return
			case <-ctx.Done():
			}
			select {
			case <-stopped:
				return
			case <-time.After(o.ShutdownTimeout):
				cancel()
			}
		}()
	}
	for page, err := range b.pollPages(ctx, o.PollOptions) {
		if err != nil {
			return err
		}
		if err := b.dispatchPage(ctx, work, page.Updates, o.Workers); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return nil
		}
	}
	return nil
}

func (b *Bot) dispatchPage(ctx, work context.Context, updates []Update, workers int) error {
	if workers == 1 {
		for _, u := range updates {
			if ctx.Err() != nil {
				return nil
			}
			if err := b.Dispatch(work, u); err != nil {
				if work.Err() != nil && errors.Is(err, work.Err()) {
					return nil
				}
				return err
			}
		}
		return nil
	}
	// Keep per-actor queues in first-seen order, bounded by the page size.
	groups := make(map[StateKey][]int)
	var keys []StateKey
	for i, u := range updates {
		c := Context{update: u}
		var key StateKey
		if actor := c.Sender(); actor != nil {
			key.UserID = actor.UserID
		}
		if key.UserID == 0 && u.UserID != nil {
			key.UserID = *u.UserID
		}
		if key.UserID == 0 {
			key.ChatID, _ = c.ChatID()
		}
		if groups[key] == nil {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], i)
	}
	var mu sync.Mutex
	var failure error
	var wg sync.WaitGroup
	for range min(workers, len(keys)) {
		wg.Go(func() {
			for {
				mu.Lock()
				if len(keys) == 0 || failure != nil || ctx.Err() != nil {
					mu.Unlock()
					return
				}
				queue := groups[keys[0]]
				keys = keys[1:]
				mu.Unlock()
				for _, i := range queue {
					mu.Lock()
					stop := failure != nil || ctx.Err() != nil
					mu.Unlock()
					if stop {
						return
					}
					if err := b.Dispatch(work, updates[i]); err != nil {
						if work.Err() != nil && errors.Is(err, work.Err()) {
							return
						}
						mu.Lock()
						if failure == nil {
							failure = err
						}
						mu.Unlock()
						return
					}
				}
			}
		})
	}
	wg.Wait()
	return failure
}
