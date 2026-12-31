package maxibot

import (
	"context"
	"errors"
)

// StateKey identifies a user in one chat. ChatID zero denotes a private
// dialog for which MAX did not supply a chat ID.
type StateKey struct{ ChatID, UserID int64 }

// State is one step of a conversation. The empty name means idle.
type State struct {
	Name string            `json:"name"`
	Data map[string]string `json:"data,omitempty"`
}

// StateStore must be safe for concurrent use. Load returns an independent
// snapshot or a zero State if missing. Saving a zero State deletes it.
type StateStore interface {
	Load(context.Context, StateKey) (State, error)
	Save(context.Context, StateKey, State) error
}

var ErrNoConversation = errors.New("maxibot: missing user or chat for conversation")

func (c Context) stateKey() (StateKey, error) {
	user := c.Sender()
	if user == nil || user.UserID == 0 {
		return StateKey{}, ErrNoConversation
	}
	key := StateKey{UserID: user.UserID}
	msg := c.Message()
	switch {
	case msg != nil && msg.Recipient.ChatID != nil:
		key.ChatID = *msg.Recipient.ChatID
	case c.update.ChatID != nil:
		key.ChatID = *c.update.ChatID
	case msg != nil && msg.Recipient.ChatType == ChatTypeDialog:
		return key, nil
	default:
		return StateKey{}, ErrNoConversation
	}
	return key, nil
}

// State returns the current conversation snapshot.
func (c Context) State() (State, error) {
	key, err := c.stateKey()
	if err != nil {
		return State{}, err
	}
	return c.bot.stateStore().Load(c.ctx, key)
}

// SetState replaces the current step and its data.
func (c Context) SetState(name string, data map[string]string) error {
	if name == "" {
		return errors.New("maxibot: empty state name")
	}
	return c.saveState(State{Name: name, Data: data})
}

// ClearState ends the conversation and deletes its data.
func (c Context) ClearState() error { return c.saveState(State{}) }

func (c Context) saveState(s State) error {
	key, err := c.stateKey()
	if err != nil {
		return err
	}
	return c.bot.stateStore().Save(c.ctx, key, s)
}

func (b *Bot) stateStore() StateStore {
	b.storeOnce.Do(func() {
		if b.store == nil {
			b.store = NewMemoryStore(0)
		}
	})
	return b.store
}
