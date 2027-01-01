package main

import (
	maxi "github.com/nullphosphor/maxibot"
	"github.com/nullphosphor/maxibot/maxibottest"
	"testing"
)

func TestGroupWebhook(t *testing.T) {
	title := "Go"
	s := maxibottest.NewGroup(t, maxi.Chat{ChatID: -42, Title: &title, ParticipantsCount: 3})
	s.ViaWebhook("test_secret")
	if err := s.Bot().Handle("/chat", func(c maxi.Context) error {
		if c.Sender().UserID != 7 {
			t.Fatal("unexpected actor")
		}
		return info(c)
	}); err != nil {
		t.Fatal(err)
	}
	s.AsUser(maxi.User{UserID: 7})
	s.Send("/chat")
	s.ExpectText("Go · участников 3")
	s.ExpectNoMessage()
}
