package maxibottest_test

import (
	"testing"

	maxi "github.com/nullphosphor/maxibot"
	"github.com/nullphosphor/maxibot/maxibottest"
)

func TestProfile(t *testing.T) {
	test := maxibottest.New(t)
	bot := test.Bot()
	if err := bot.Handle("/start", func(c maxi.Context) error {
		return c.SendKeyboard("Привет!", maxi.Row(maxi.CallbackButton("Профиль", "profile")))
	}); err != nil {
		t.Fatal(err)
	}
	if err := bot.OnCallback("profile", func(c maxi.Context) error {
		if err := c.Answer("Готово"); err != nil {
			return err
		}
		return c.Send("Ваш профиль")
	}); err != nil {
		t.Fatal(err)
	}

	test.Send("/start")
	test.ExpectText("Привет!")
	test.Click("Профиль")
	test.ExpectNotification("Готово")
	test.ExpectText("Ваш профиль")
	test.ExpectNoMessage()
}
