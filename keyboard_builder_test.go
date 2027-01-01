package maxibot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeyboardBuilder(t *testing.T) {
	buttons := []Button{LocationButton("Where"), MessageButton("A"), MessageButton("B")}
	kb := NewKeyboardBuilder().Grid(2, buttons...).Row(CallbackButton("Next", "next"))
	*buttons[0].Quick = true
	buttons[1].Text = "changed"
	a, err := kb.Build()
	require.NoError(t, err)
	kb.Row(MessageButton("later"))
	rows, err := a.DecodeKeyboard()
	require.NoError(t, err)
	require.Equal(t, [][]Button{{LocationButton("Where"), MessageButton("A")}, {MessageButton("B")}, {CallbackButton("Next", "next")}}, rows)
	for _, invalid := range []*KeyboardBuilder{
		NewKeyboardBuilder(), NewKeyboardBuilder().Row(), NewKeyboardBuilder().Grid(0, buttons...),
		NewKeyboardBuilder().Grid(8, buttons...), NewKeyboardBuilder().Grid(1, make([]Button, 31)...),
		NewKeyboardBuilder().Row(LocationButton("Where"), buttons[1], buttons[1], buttons[1]),
		NewKeyboardBuilder().Row(CallbackButton("A", "")),
	} {
		require.Error(t, invalid.Send(chatBot(t).NewContext(t.Context(), dialogMessage(1, 1, "")), "x"))
	}
}
