package maxibot

import "errors"

// KeyboardBuilder accumulates rows for a validated inline keyboard.
// The zero value is ready to use. Finish building before sharing across goroutines.
type KeyboardBuilder struct {
	rows [][]Button
	err  error
}

// NewKeyboardBuilder starts an empty keyboard.
func NewKeyboardBuilder() *KeyboardBuilder { return &KeyboardBuilder{} }

// Row appends one row, copying the supplied buttons.
func (k *KeyboardBuilder) Row(buttons ...Button) *KeyboardBuilder {
	if k.err != nil {
		return k
	}
	if len(k.rows) >= 30 || len(buttons) == 0 || len(buttons) > 7 {
		k.err = errors.New("maxibot: keyboard needs 1–7 buttons per row and at most 30 rows")
		return k
	}
	row := make([]Button, len(buttons))
	for i, b := range buttons {
		if b.Quick != nil {
			v := *b.Quick
			b.Quick = &v
		}
		row[i] = b
	}
	k.rows = append(k.rows, row)
	return k
}

// Grid splits buttons into rows of at most columns buttons. An empty grid
// adds no rows. Build still checks the stricter limits for special buttons.
func (k *KeyboardBuilder) Grid(columns int, buttons ...Button) *KeyboardBuilder {
	if k.err != nil {
		return k
	}
	if columns < 1 || columns > 7 {
		k.err = errors.New("maxibot: grid columns must be between 1 and 7")
		return k
	}
	for len(buttons) > 0 && k.err == nil {
		n := min(columns, len(buttons))
		k.Row(buttons[:n]...)
		buttons = buttons[n:]
	}
	return k
}

// Build checks MAX limits and returns an independent attachment.
func (k *KeyboardBuilder) Build() (Attachment, error) {
	if k.err != nil {
		return Attachment{}, k.err
	}
	return NewKeyboard(k.rows...)
}

// Send validates the layout before sending a text message with this keyboard.
func (k *KeyboardBuilder) Send(c Context, text string) error {
	a, err := k.Build()
	if err != nil {
		return err
	}
	return c.SendMedia(text, a)
}
