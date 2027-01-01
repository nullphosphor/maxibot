package main

import maxi "github.com/nullphosphor/maxibot"

func menu(c maxi.Context) error {
	if c.Message() != nil && !maxi.Private(c) {
		return c.Send("Для проверки группы отправьте /admin. Остальные тесты доступны в личном чате.")
	}
	if c.Message() != nil {
		if err := c.ClearState(); err != nil {
			return err
		}
	}
	return c.SendKeyboard("Выберите тест. /dialog запускает диалог, /reminder планирует сообщение через 5 минут. Для проверки группы отправьте /admin в группе.",
		maxi.Row(maxi.MessageButton("/buttons"), maxi.MessageButton("/profile")),
		maxi.Row(maxi.MessageButton("/media"), maxi.MessageButton("/dialog")),
		maxi.Row(maxi.MessageButton("/reminder"), maxi.CallbackButton("Проверить связь", "ping")))
}

func buttons(app string) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		rows := [][]maxi.Button{
			maxi.Row(maxi.CallbackButton("Пинг", "ping"), maxi.MessageButton("/start")),
			maxi.Row(maxi.LinkButton("GitHub", "https://github.com/nullphosphor/maxibot"), maxi.ClipboardButton("Копировать", "maxibot")),
			maxi.Row(maxi.ContactButton("Контакт"), maxi.LocationButton("Геопозиция")),
		}
		if app != "" {
			rows = append(rows, maxi.Row(maxi.AppButton("Открыть приложение", app, "showcase")))
		}
		return c.SendKeyboard("Контакт и геопозиция отправят личные данные в чат. Для теста их можно пропустить.", rows...)
	}
}

func received(c maxi.Context) error {
	if _, ok := c.Attachment("contact"); ok {
		return c.Send("Контакт получен.")
	}
	if _, ok := c.Attachment("location"); ok {
		return c.Send("Геопозиция получена.")
	}
	return c.Send("Выберите команду через /start.")
}
