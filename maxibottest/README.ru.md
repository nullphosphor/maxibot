# maxibottest

[English](README.md)

Пакет проверяет синхронные обработчики личного чата и группы через настоящий Dispatch. Запросы тестового бота к MAX остаются в памяти. Для запуска не требуются токен, сервер Webhook или Redis.

## Первый тест

Сохраните [пример](example_test.go) в файле `profile_test.go`. Если у вашего приложения другое имя пакета, замените первую строку. Установите библиотеку командой `go get github.com/nullphosphor/maxibot@v1.0.0` и выполните `go test -v .`.

~~~go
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
~~~

## Уже есть бот

Если обработчики зарегистрированы заранее, передайте бота вторым аргументом.

~~~go
test := maxibottest.New(t, bot)
test.Send("/start")
test.ExpectText("Привет!")
test.Click("Профиль")
test.ExpectText("Ваш профиль")
~~~

New копирует зарегистрированные маршруты через Bot.Clone. Каждая сессия получает собственный HTTP-клиент, фиктивный токен и пустое хранилище состояний. Регистрация новых маршрутов на исходном боте после создания сессии на неё не влияет. Функции обработчиков и замыкания middleware могут разделять состояние. Цепочка Pre собирается заново.

Внешние зависимости приложения по-прежнему вызываются. Если обработчик использует захваченный в замыкании исходный бот, запрос может уйти через него. Используйте c.Send и c.Bot() либо регистрируйте обработчики сразу на test.Bot() и передавайте тестовые реализации внешних сервисов.

## Проверки

| Вызов | Поведение |
| --- | --- |
| `Send(text, attachments...)` | Генерирует message_created от пользователя Tester с ID 1 в диалоге 100 |
| `Click(label)` | Ищет точную подпись в последней отправленной или изменённой карточке. Для callback передаёт payload, для message отправляет текст кнопки |
| `ExpectText(text)` | Забирает первое сообщение или изменение из очереди и сравнивает текст целиком |
| `NextMessage()` | Забирает тот же элемент для проверки ID, Edited, Format, Link и Attachments |
| `ExpectNoMessage()` | Проверяет, что очередь отправок и изменений пуста |
| `ExpectNotification(text)` | Проверяет следующее непустое всплывающее уведомление |
| `ExpectDeleted(id)` | Проверяет ID следующего удалённого сообщения |

Уведомления и удаления учитываются отдельно. Чтение ответа не убирает клавиатуру. Не вызывайте NextMessage и ExpectText для одного и того же ответа. Если кнопок с одинаковой подписью несколько, Click сообщит о неоднозначности.

## Границы симуляции

Сессия моделирует один личный диалог или группу. Выполняйте шаги из тестовой горутины. Поддерживаются отправка сообщения, ответ, пересылка внутри диалога, изменение, удаление и ответы на callback. Неподдерживаемый метод API завершит сценарий с ошибкой. Для проверки входящего контакта, изображения или координат передайте вложение в Send. Симулятор не воспроизводит интерфейс MAX, загрузку файлов, доставку отложенных сообщений, публичную доставку через HTTPS.

[Сценарии showcase](../examples/showcase/offline_test.go) проверяют меню, ошибки ввода в /plan и изменение карточки. В репозитории выполните

~~~bash
go test -v ./maxibottest
go test -v ./examples/showcase -run '^TestOffline'
~~~

## Группа и Webhook

[Тест команды /chat](../examples/chat/main_test.go) задаёт название группы и число участников через NewGroup. Меняйте отправителя методом AsUser перед Send или Click. Вызов ViaWebhook("test_secret") направляет события через HTTP-обработчик бота в памяти. Для проверки выполните `go test -v ./examples/chat`.
