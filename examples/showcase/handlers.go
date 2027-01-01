package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	maxi "github.com/nullphosphor/maxibot"
)

func register(bot *maxi.Bot, app string) error {
	private := bot.Group(maxi.Only(maxi.Private))
	actions := map[string]maxi.HandlerFunc{
		"messages": messages, "format": format, "location": location, "app": miniApp(app),
		"buttons": buttons(app), "profile": profile, "media": media, "dialog": dialog, "reminder": reminder, "start": menu,
	}
	for name, action := range actions {
		if name == "start" {
			if err := bot.Handle("/start", menu); err != nil {
				return err
			}
		} else if err := private.Handle("/"+name, action); err != nil {
			return err
		}
		if err := private.OnCallback("menu:"+name, func(c maxi.Context) error {
			if err := c.Answer("Принято"); err != nil {
				return err
			}
			return action(c)
		}); err != nil {
			return err
		}
	}
	return errors.Join(
		bot.On(maxi.BotStarted, menu),
		bot.Handle("/admin", admin),
		private.Handle("/cancel", menu),
		private.HandleForm("/plan", studyPlan()),
		private.OnMessage(maxi.TextIs("Привет", "Здравствуй"), func(c maxi.Context) error {
			return c.Send("Привет! Кнопка отправки сообщения работает.")
		}),
		private.OnMessage(maxi.HasAttachment("contact"), func(c maxi.Context) error { return c.Send("Контакт получен.") }),
		private.OnMessage(maxi.HasAttachment("location"), func(c maxi.Context) error { return c.Send("Геопозиция получена.") }),
		private.OnState("topic", topic),
		private.OnState("confirm", confirm),
		private.OnCallback("ping", func(c maxi.Context) error { return c.Answer("Понг!") }),
		private.OnCallbackPrefix("media:", media),
		private.OnCallbackPrefix("card:", onCard),
		private.On(maxi.MessageCreated, func(c maxi.Context) error {
			// Old message buttons can send a literal backslash before the slash.
			if name, ok := strings.CutPrefix(c.Text(), `\/`); ok && actions[name] != nil {
				return actions[name](c)
			}
			return c.Send("Выберите команду через /start.")
		}),
	)
}

func profile(c maxi.Context) error {
	u := c.Sender()
	return c.Send(fmt.Sprintf("Имя — %s\nID в MAX — %d", u.FirstName, u.UserID))
}

func dialog(c maxi.Context) error {
	if err := c.SetState("topic", nil); err != nil {
		return err
	}
	return c.Send("Какую тему изучим? Введите до 80 символов. Для выхода отправьте /cancel.")
}

func topic(c maxi.Context) error {
	text := strings.TrimSpace(c.Text())
	if text == "" || len([]rune(text)) > 80 {
		return c.Send("Введите тему от 1 до 80 символов.")
	}
	if err := c.SetState("confirm", map[string]string{"topic": text}); err != nil {
		return err
	}
	return c.SendKeyboard("Изучаем «"+text+"»?", maxi.Row(maxi.MessageButton("Да"), maxi.MessageButton("Нет")))
}

func confirm(c maxi.Context) error {
	switch strings.ToLower(strings.TrimSpace(c.Text())) {
	case "нет":
		return dialog(c)
	case "да":
		state, err := c.State()
		if err != nil {
			return err
		}
		if err = c.ClearState(); err != nil {
			return err
		}
		return c.Send("Тема выбрана — " + state.Data["topic"] + ". Диалог завершён.")
	default:
		return c.Send("Ответьте «Да» или «Нет».")
	}
}

func reminder(c maxi.Context) error {
	var text string
	if c.Update().Callback == nil {
		text = strings.Join(c.Args(), " ")
	}
	if text == "" {
		text = "Тестовое напоминание от maxibot."
	}
	if _, err := c.Schedule(time.Now().Add(5*time.Minute), maxi.Text(text)); err != nil {
		return err
	}
	return c.Send("MAX принял напоминание. Оно придёт через 5 минут.")
}

func admin(c maxi.Context) error {
	if c.Message().Recipient.ChatType != maxi.ChatTypeChat {
		return c.Send("Отправьте /admin в тестовой группе.")
	}
	member, err := c.SenderMember()
	if err != nil {
		return err
	}
	if strings.Join(c.Args(), " ") == "list" {
		if !member.IsOwner && !member.IsAdmin {
			return c.Send("Проверка доступна администраторам группы.")
		}
		id, err := c.ChatID()
		if err != nil {
			return err
		}
		admins, err := c.Bot().GetAdmins(c.Context(), id)
		if err != nil {
			return err
		}
		return c.Send(fmt.Sprintf("Администраторов в ответе MAX — %d.", len(admins)))
	}
	if strings.Join(c.Args(), " ") == "pin" {
		if !member.IsOwner {
			return c.Send("Закрепление в этом примере доступно только владельцу группы.")
		}
		if err := c.Pin(false); err != nil {
			return err
		}
		return c.Send("Команда закреплена.")
	}
	chat, err := c.Chat()
	if err != nil {
		return err
	}
	role := "участник"
	if member.IsOwner {
		role = "владелец"
	} else if member.IsAdmin {
		role = "администратор"
	}
	return c.Send(fmt.Sprintf("Участников — %d. Ваша роль — %s. Для подсчёта администраторов отправьте /admin list. Владелец может закрепить команду через /admin pin.", chat.ParticipantsCount, role))
}
