package maxibot

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Question collects one trimmed, nonempty text answer under a unique Key.
// Validate returns an empty string on success or a retry prompt on failure.
type Question struct {
	Key      string
	Prompt   string
	Validate func(string) string
}

// Form is a sequence of text questions. Complete receives the answers keyed
// by question. Successful completion clears the state. An error leaves the
// last step active so the user can retry. Make external effects idempotent.
type Form struct {
	Questions []Question
	Complete  func(Context, map[string]string) error
}

// HandleForm registers the start command and all its steps together.
// Repeating command restarts the form. Register a separate /cancel handler
// with ClearState to let users leave any step.
func (b *Bot) HandleForm(command string, form Form) error {
	return b.Group().HandleForm(command, form)
}

// HandleForm applies the group's middleware to both the command and each answer.
func (g *Group) HandleForm(command string, form Form) error {
	if !validCommand(command) || len(form.Questions) == 0 || form.Complete == nil {
		return errors.New("maxibot: form requires a slash command, questions and a completion handler")
	}
	form.Questions = slices.Clone(form.Questions)
	seen := make(map[string]bool)
	for _, q := range form.Questions {
		if strings.TrimSpace(q.Key) == "" || seen[q.Key] || strings.TrimSpace(q.Prompt) == "" || utf8.RuneCountInString(q.Prompt) > 4000 {
			return errors.New("maxibot: form needs unique nonempty keys and prompts of 1–4000 characters")
		}
		seen[q.Key] = true
	}
	step := func(i int) string { return "form:" + strconv.Quote(command) + ":" + form.Questions[i].Key }
	ask := func(c Context, i int, data map[string]string) error {
		if _, err := c.stateKey(); err != nil {
			return err
		}
		if err := c.Send(form.Questions[i].Prompt); err != nil {
			return err
		}
		return c.SetState(step(i), data)
	}
	routes := map[route]HandlerFunc{
		{"command", command}: func(c Context) error { return ask(c, 0, nil) },
	}
	for i, q := range form.Questions {
		routes[route{"state", step(i)}] = func(c Context) error {
			text := strings.TrimSpace(c.Text())
			if text == "" {
				return c.Send(q.Prompt)
			}
			if q.Validate != nil {
				if retry := q.Validate(text); retry != "" {
					return c.Send(retry)
				}
			}
			state, err := c.State()
			if err != nil {
				return err
			}
			if state.Name != step(i) {
				return nil
			}
			if state.Data == nil {
				state.Data = make(map[string]string)
			}
			state.Data[q.Key] = text
			if i+1 < len(form.Questions) {
				return ask(c, i+1, state.Data)
			}
			if err := form.Complete(c, state.Data); err != nil {
				return err
			}
			return c.ClearState()
		}
	}
	b := g.bot
	for r, h := range routes {
		wrapped, err := b.wrapHandler(h, g.chain)
		if err != nil {
			return err
		}
		routes[r] = wrapped
	}
	b.handlersMu.Lock()
	defer b.handlersMu.Unlock()
	for r := range routes {
		if _, exists := b.handlers[r]; exists {
			return fmt.Errorf("maxibot: %s already registered: %s", r.kind, r.key)
		}
	}
	if b.handlers == nil {
		b.handlers = make(map[route]HandlerFunc)
	}
	for r, h := range routes {
		b.handlers[r] = h
	}
	b.hasStates = true
	return nil
}
