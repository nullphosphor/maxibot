package main

import (
	"testing"

	"github.com/nullphosphor/maxibot/maxibottest"
)

func TestHelpButton(t *testing.T) {
	s := maxibottest.New(t)
	if err := register(s.Bot()); err != nil {
		t.Fatal(err)
	}
	s.Send("/start")
	s.NextMessage()
	s.Click("Помощь")
	s.ExpectNotification("Принято")
	s.ExpectText("**Команды**\n/start — меню\n/file — памятка")
	s.Send("/help")
	s.ExpectText("**Команды**\n/start — меню\n/file — памятка")
	s.ExpectNoMessage()
}
