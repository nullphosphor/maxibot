package main

import (
	"testing"

	"github.com/nullphosphor/maxibot/maxibottest"
)

func TestOfflineShowcase(t *testing.T) {
	test := maxibottest.New(t)
	if err := register(test.Bot(), ""); err != nil {
		t.Fatal(err)
	}
	test.Send("/start")
	test.NextMessage()
	test.Click("Проверить связь")
	test.ExpectNotification("Понг!")
	test.Click("Профиль")
	test.ExpectText("Имя — Tester\nID в MAX — 1")
	test.Send("/plan")
	test.ExpectText("Что будем изучать? Для выхода отправьте /cancel.")
	test.Send("golang")
	test.ExpectText("Сколько минут в день выделим на занятия?")
	test.Send("0")
	test.ExpectText("Введите целое число от 1 до 180.")
	test.Send("15")
	test.ExpectText("План на неделю — golang, каждый день по 15 мин.")
	test.ExpectNoMessage()
}

func TestOfflineCard(t *testing.T) {
	s := maxibottest.New(t)
	if err := register(s.Bot(), ""); err != nil {
		t.Fatal(err)
	}
	s.Send("/messages")
	original := s.NextMessage()
	s.Click("Изменить")
	s.ExpectText(edited)
	s.Click("Удалить")
	s.ExpectDeleted(original.ID)
	s.ExpectNoMessage()
}
