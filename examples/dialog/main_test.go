package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/stretchr/testify/require"
)

func TestDialog(t *testing.T) {
	replies := make(chan string, 6)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Text string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		replies <- body.Text
		fmt.Fprint(w, `{"message":{}}`)
	}))
	defer server.Close()
	bot, err := maxi.NewBot(maxi.Settings{URL: server.URL, Token: "test"})
	require.NoError(t, err)
	register(bot)
	chat := int64(123)
	for _, step := range []struct{ input, want string }{
		{"/start", "Как вас зовут?"}, {"Ира", "Вас зовут Ира?"}, {"нет", "Введите имя ещё раз."}, {"Оля", "Вас зовут Оля?"}, {"да", "Приятно познакомиться, Оля!"},
	} {
		update := maxi.Update{UpdateType: maxi.MessageCreated, Message: &maxi.Message{
			Sender:    &maxi.User{UserID: 17},
			Recipient: maxi.Recipient{ChatID: &chat, ChatType: maxi.ChatTypeDialog},
			Body:      &maxi.MessageBody{Text: &step.input},
		}}
		require.NoError(t, bot.Dispatch(t.Context(), update))
		select {
		case reply := <-replies:
			require.Contains(t, reply, step.want)
		default:
			t.Fatal("missing response")
		}
	}
}
