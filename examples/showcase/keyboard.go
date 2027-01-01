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
	return c.SendKeyboard("Выберите тест. /plan составляет план занятий. /dialog запускает диалог, /reminder планирует сообщение через 5 минут. Для проверки группы отправьте /admin в группе.",
		maxi.Row(maxi.CallbackButton("Кнопки", "menu:buttons"), maxi.CallbackButton("Профиль", "menu:profile")),
		maxi.Row(maxi.CallbackButton("Медиа", "menu:media"), maxi.CallbackButton("Диалог", "menu:dialog")),
		maxi.Row(maxi.CallbackButton("Напомнить через 5 мин", "menu:reminder"), maxi.CallbackButton("Проверить связь", "ping")),
		maxi.Row(maxi.CallbackButton("Сообщения", "menu:messages"), maxi.CallbackButton("HTML и Markdown", "menu:format")),
		maxi.Row(maxi.CallbackButton("Точка на карте", "menu:location"), maxi.CallbackButton("Mini App", "menu:app")))
}

func buttons(app string) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		kb := maxi.NewKeyboardBuilder().
			Row(maxi.CallbackButton("Пинг", "ping"), maxi.MessageButton("Привет"), maxi.CallbackButton("В меню", "menu:start")).
			Grid(2, maxi.LinkButton("GitHub", "https://github.com/nullphosphor/maxibot"), maxi.ClipboardButton("Копировать", "maxibot"),
				maxi.ContactButton("Контакт"), maxi.LocationButton("Геопозиция"))
		if app != "" {
			kb.Row(maxi.AppButton("Открыть приложение", app, "showcase"))
		}
		return kb.Send(c, "Контакт и геопозиция отправят личные данные в чат. Для теста их можно пропустить.")
	}
}
