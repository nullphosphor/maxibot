package main

import maxi "github.com/nullphosphor/maxibot"

const (
	sample = "Это тестовое сообщение. Выберите действие с ним."
	edited = "Текст изменён. Кнопки остались на месте."
)

func card(text string) maxi.NewMessageBody {
	return maxi.Text(text, maxi.Keyboard(
		maxi.Row(maxi.CallbackButton("Изменить", "card:edit"), maxi.CallbackButton("Удалить", "card:delete")),
		maxi.Row(maxi.CallbackButton("Цитировать", "card:reply"), maxi.CallbackButton("Переслать сюда", "card:forward")),
		maxi.Row(maxi.CallbackButton("В меню", "menu:start"))))
}

func messages(c maxi.Context) error {
	_, err := c.SendBody(card(sample))
	return err
}

// Only operate on the demo card attached to this private callback.
// Never accept a target message or destination from the payload.
func onCard(c maxi.Context) error {
	msg := c.Message()
	if c.Sender() == nil || c.Sender().UserID <= 0 || msg == nil || msg.Sender == nil || !msg.Sender.IsBot || c.MessageID() == "" || (c.Text() != sample && c.Text() != edited) {
		return c.Answer("Откройте новую карточку через /messages")
	}
	if err := c.Answer("Принято"); err != nil {
		return err
	}
	switch c.CallbackData() {
	case "edit":
		if c.Text() == edited {
			return c.Edit(card(sample))
		}
		return c.Edit(card(edited))
	case "delete":
		return c.Delete()
	case "reply":
		return c.Reply("Ответ с цитатой тестового сообщения.")
	case "forward":
		_, err := c.ForwardTo(maxi.SendMessageOptions{UserID: &c.Sender().UserID})
		return err
	}
	return nil
}

func format(c maxi.Context) error {
	if err := c.SendHTML("<b>HTML</b> · <i>курсив</i> · <code>maxibot</code>"); err != nil {
		return err
	}
	return c.SendMarkdown("**Markdown** · *курсив* · `maxibot`")
}

func location(c maxi.Context) error {
	// A public landmark, independent of the user's device location.
	return c.SendLocation(55.7539, 37.6208)
}

func miniApp(app string) maxi.HandlerFunc {
	return func(c maxi.Context) error {
		if app == "" {
			return c.Send("Для запуска укажите MAX_APP в .env и перезапустите бота.")
		}
		link, err := maxi.AppLink(app, "showcase")
		if err != nil {
			return c.Send("В MAX_APP укажите имя бота без URL.")
		}
		return c.SendKeyboard("Оба способа передают параметр showcase.", maxi.Row(
			maxi.AppButton("Приложение", app, "showcase"), maxi.LinkButton("По ссылке", link)))
	}
}
