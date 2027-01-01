# maxibot

[Параллельный опрос, остановка и повторы](RELIABILITY.ru.md) · [Пример с воркерами](examples/workers/main.go)

[Тестовый бот с меню и медиа](examples/showcase/)

[Возможности и ограничения v0.7.0](STATUS.ru.md) · [Методы MAX](API.md)

Библиотека для ботов MAX на Go 1.25+. Основной пакет использует только стандартную библиотеку Go. Дополнительный пакет redisstore зависит от go-redis.

## Проверка без токена

[Пакет maxibottest](maxibottest/) позволяет проверить обработчики в памяти. Для существующего бота с зарегистрированными маршрутами используйте следующий сценарий в тесте Go.

~~~go
test := maxibottest.New(t, bot)
test.Send("/start")
test.ExpectText("Привет!")
test.Click("Профиль")
test.ExpectText("Ваш профиль")
~~~

[Полный пример с регистрацией команд](maxibottest/example_test.go) · [Офлайн-проверка /plan](examples/showcase/offline_test.go)

## Первый запуск

Получите токен на [платформе MAX](https://dev.max.ru/). Для запуска через Long Polling отключите вебхуки этого бота. В Bash введите токен скрыто.

~~~bash
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
read -rs -p 'MAX token: ' MAX_BOT_TOKEN
export MAX_BOT_TOKEN
go run ./examples/menu
~~~

Откройте диалог с ботом. Напишите `/start`, нажмите «Проверить связь» и отправьте `/echo привет`. Бот покажет уведомление и отправит ответ с цитатой. Для остановки нажмите Ctrl+C. Примеры читают переменные окружения. Только showcase дополнительно читает .env. Если система не доверяет сертификату MAX, см. [настройку TLS](#диагностика-сети-и-tls).

## Подключение к своему проекту

~~~bash
go mod init example.com/mybot
go get github.com/nullphosphor/maxibot
~~~

Сохраните код в main.go и запустите `go run .` с заданным MAX_BOT_TOKEN.

~~~go
package main

import (
	"context"
	maxi "github.com/nullphosphor/maxibot"
	"log"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := maxi.Run(ctx, maxi.Commands{
		"/start": func(c maxi.Context) error { return c.Send("Привет! Отправьте /ping.") },
		"/ping":  func(c maxi.Context) error { return c.Send("pong") },
	}); err != nil {
		log.Fatal(err)
	}
}
~~~

[Готовый пример](examples/quickstart/main.go) отвечает на /start и /ping. Для более сложных сценариев используйте `bot, err := maxi.NewFromEnv()` и регистрируйте middleware, события и команды. Для собственных настроек HTTP и хранилища используйте NewBot. [Изменения v0.8.0 и результаты замеров](RELEASE.ru.md).

## Клавиатуры, фильтры и формы

В [showcase](examples/showcase/) отправьте /buttons, затем /plan. Для проверки приоритета обработчиков введите «Привет» как тему. Бот должен перейти к вопросу о времени. Введите 0, затем 15. После завершения отправьте «Привет» ещё раз. Теперь сработает обычный фильтр приветствия.

### Клавиатура из списка

~~~go
func topics(c maxi.Context) error {
    var buttons []maxi.Button
    for _, topic := range []string{"Go", "SQL", "HTTP"} {
        buttons = append(buttons, maxi.MessageButton(topic))
    }
    return maxi.NewKeyboardBuilder().
        Grid(2, buttons...).
        Row(maxi.LinkButton("Документация", "https://go.dev/doc/")).
        Send(c, "Выберите тему")
}
~~~

Grid разбивает список на ряды заданной ширины, Row добавляет один ряд. Build возвращает готовое вложение, а Send проверяет раскладку и отправляет её. Если в ряд попала специальная кнопка, действует ограничение в три кнопки. Завершите сборку до использования в нескольких горутинах.

### Фильтры сообщений

~~~go
func greetings(bot *maxi.Bot) error {
    return bot.OnMessage(
        maxi.All(maxi.Private, maxi.Any(maxi.TextIs("привет", "здравствуй"), maxi.TextPrefix("👋"))),
        func(c maxi.Context) error { return c.Send("Привет!") },
    )
}
~~~

TextIs игнорирует регистр и пробелы по краям. TextPrefix чувствителен к регистру. TextMatches принимает скомпилированное регулярное выражение. Not инвертирует условие. Пустые All и Any или nil-фильтры отклоняются при регистрации.

Сначала выбирается зарегистрированная команда. Для текста без начального слеша проверяется активный шаг. Далее OnMessage проверяет фильтры в порядке регистрации до первого совпадения. В конце вызывается On(MessageCreated), если он задан. Фильтры выполняются до middleware. Если разные группы должны выбирать разные маршруты, включайте условия выбора в сам фильтр. Отклонение уже выбранного маршрута через Only не возобновляет поиск.

### Пошаговая форма

~~~go
func registerSurvey(bot *maxi.Bot) error {
    private := bot.Group(maxi.Only(maxi.Private))
    return private.HandleForm("/survey", maxi.Form{
        Questions: []maxi.Question{
            {Key: "topic", Prompt: "Какую тему изучаем?"},
            {Key: "day", Prompt: "В какой день начнём?"},
        },
        Complete: func(c maxi.Context, answers map[string]string) error {
            return c.Send(answers["topic"] + " — " + answers["day"])
        },
    })
}
~~~

Для проверки ответа укажите Validate. Пустая строка означает успех, другой текст бот отправит как подсказку и повторно ждёт ответ на тот же вопрос. [Пример с проверкой числа](examples/showcase/plan.go).

Форма использует текущее хранилище состояний. Повтор команды начинает её заново. Для выхода зарегистрируйте /cancel с вызовом ClearState. После успешного Complete библиотека очищает состояние. Если Complete вернул ошибку, последний шаг остаётся активным. Учитывайте повторную доставку при записи данных во внешнюю систему. Сохранение состояния и отправка сообщения выполняются отдельно. Для ветвлений используйте OnState.

## Выбор обработчика

| Задача | Метод |
| --- | --- |
| Запуск диалога через кнопку MAX | `bot.On(maxi.BotStarted, handler)` |
| Команда с аргументами | `bot.Handle("/echo", handler)` и `c.Args()` |
| Остальные новые сообщения пользователей | `bot.On(maxi.MessageCreated, handler)` |
| Кнопка с точным значением payload | `bot.OnCallback("ping", handler)` |
| Остальные нажатия | `bot.On(maxi.MessageCallback, handler)` |
| Произвольное событие | `bot.On("user_added", handler)` и `c.Update().Raw` |

На одно событие вызывается максимум один обработчик. Команда или кнопка имеет приоритет перед общим обработчиком. У события может отсутствовать сообщение. Проверяйте `c.Message()` и `c.Sender()` на nil. Для кнопки Sender возвращает нажавшего пользователя. Проверяйте права этого пользователя перед выполнением действий.

Подключайте `bot.Use` до регистрации обработчиков. По умолчанию ошибка обработчика останавливает Start. В [примере меню](examples/menu/main.go) middleware обрабатывает ошибки и позволяет продолжить опрос. Для собственного хранения marker используйте GetUpdates и сохраняйте marker после успешной обработки всей страницы.

## Отправка файлов

Внутри обработчика можно загрузить файл и отправить его с подписью.

~~~go
func sendPhoto(c maxi.Context) error {
    file, err := os.Open("photo.jpg")
    if err != nil { return err }
    defer file.Close()
    info, err := file.Stat()
    if err != nil { return err }
    photo, err := c.Bot().Upload(c.Context(), "image", info.Name(), file, info.Size())
    if err != nil { return err }
    _, err = c.SendBody(maxi.Text("Фото", photo))
    return err
}
~~~

Upload принимает image, file, video и audio. Для больших файлов настройте тайм-аут `Settings.Client`. Обработка на стороне MAX может занять время. Если API вернул `attachment.not.ready`, повторите отправку с тем же вложением после паузы. При сетевом сбое повторная отправка может создать дубликат.

## Вебхуки

1. Остановите опрос. Задайте MAX_BOT_TOKEN, MAX_WEBHOOK_URL с публичным HTTPS-адресом пути /max и отдельный MAX_WEBHOOK_SECRET. Подойдёт результат `openssl rand -hex 32`. Храните секрет вне Git.
2. Запустите `go run ./examples/webhook`. Настройте HTTPS-прокси на 127.0.0.1:8080/max с передачей заголовка X-Max-Bot-Api-Secret.
3. В другом терминале с теми же переменными выполните `WEBHOOK_ACTION=subscribe go run ./examples/webhook`. Проверьте команду /ping.
4. Для возврата к опросу выполните `WEBHOOK_ACTION=unsubscribe go run ./examples/webhook`.

Обработчики могут выполняться параллельно. Защитите общее состояние и учитывайте повторную доставку. Лимит тела запроса составляет 1 МиБ. При ошибке обработчика сервер отвечает HTTP 500. Подробности ошибок логируйте в middleware без токенов и содержимого личных сообщений.

[Документация API MAX](https://dev.max.ru/docs-api) · [Настройка TLS](README.md#tls-certificates) · [Все примеры](examples)

## Пошаговые диалоги

Запустите `go run ./examples/dialog` в режиме опроса. В личной переписке отправьте /start, имя и «да». Ответ «нет» возвращает к вводу имени, а /cancel очищает данные на любом шаге. [Полный пример](examples/dialog/main.go) использует срок хранения 15 минут после последней записи.

- `c.SetState("confirm", map[string]string{"name": name})` заменяет шаг и данные целиком.
- `bot.OnState("confirm", handler)` получает обычные сообщения на этом шаге. Команды со слешем обходят обработчик состояния. Если шаг не найден, проверяются фильтры OnMessage и затем общий обработчик события.
- `c.State()` возвращает копию состояния. Пустое имя означает отсутствие активного диалога. Для сохранения изменений вызовите SetState.
- `c.ClearState()` удаляет шаг вместе с данными.

Ключ включает чат и пользователя. Память по умолчанию принадлежит одному экземпляру бота, без автоматического истечения. Настройте срок через `Settings.Store` и `maxi.NewMemoryStore(15*time.Minute)`. При перезапуске память очищается.

При наличии OnState или HandleForm один экземпляр Bot обрабатывает события одного диалога последовательно. Не вызывайте Dispatch рекурсивно для того же диалога. При нескольких экземплярах направляйте события одного ключа на один обработчик. Redis хранит данные, распределённой блокировки нет. Повторная доставка вебхука по-прежнему возможна.

### Redis

Установите `go get github.com/nullphosphor/maxibot/redisstore`. Используйте импорты `github.com/redis/go-redis/v9` и `github.com/nullphosphor/maxibot/redisstore`. Для каждого бота задайте собственный префикс.

~~~go
opts, err := redis.ParseURL(os.Getenv("REDIS_URL"))
if err != nil { log.Fatal("Проверьте REDIS_URL") }
client := redis.NewClient(opts)
defer client.Close()
store, err := redisstore.New(client, "bot:feedback", 30*time.Minute)
if err != nil { log.Fatal(err) }
bot, err := maxi.NewBot(maxi.Settings{Token: os.Getenv("MAX_BOT_TOKEN"), Store: store})
if err != nil { log.Fatal(err) }
~~~

Для удалённого Redis используйте защищённое соединение rediss://. В состоянии храните только необходимые данные. При нулевом сроке записи живут до явного удаления.

### Фильтры и группы

~~~go
admins := bot.Group(maxi.Only(maxi.FromUsers(123), maxi.Private))
err := admins.Handle("/status", func(c maxi.Context) error {
    return c.Send("Бот работает")
})
if err != nil { log.Fatal(err) }
~~~

Only требует совпадения всех фильтров. Также доступны HasText, HasAttachment("image") и пользовательские функции вида `func(maxi.Context) bool`. Отклонённые события пропускаются без вызова другого маршрута. Группы разделяют общий реестр команд.

Глобальные middleware запускаются перед групповыми. Logger записывает тип события, длительность и признак ошибки. Recover с функцией отчёта позволяет продолжить работу после паники, а Recover(nil) возвращает ErrHandlerPanic. RateLimit ограничивает число вызовов одного пользователя в фиксированном окне в рамках процесса. Лимит общий для маршрутов с одним экземпляром RateLimit. Превышение лимита пропускает событие без ответа.

## Чаты и участники

Запустите `go run ./examples/chat` с токеном бота и отключёнными вебхуками. Команда /chat в группе показывает название и число участников. [Пример](examples/chat/main.go) не меняет настройки и права.

| Задача | Методы |
| --- | --- |
| Получить ID без запроса к MAX | `c.ChatID()` |
| Загрузить информацию о чате | `c.Chat()`, `bot.GetChat` |
| Изменить название, описание или аватар | `bot.EditChat` с `maxi.ChatPatch` |
| Показать индикатор активности | `c.Typing()`, `bot.SendChatAction` |
| Управлять закреплением | `c.Pin(false)`, `c.Unpin()`, `bot.GetPinnedMessage` |
| Узнать роль автора события или самого бота | `c.SenderMember()`, `bot.GetMembership` |
| Найти одного участника или список | `bot.GetMember`, `bot.GetMembers` |
| Управлять составом чата | `bot.AddMembers`, `bot.RemoveMember`, `bot.LeaveChat` |
| Проверить и изменить права | `bot.GetAdmins`, `bot.SetAdmins`, `bot.RevokeAdmin` |

В ChatPatch пропущенные поля сохраняются. Указатель на пустую строку в Description очищает описание. Если закреплённого сообщения нет, GetPinnedMessage возвращает nil без ошибки. Для события без ID чата ChatID возвращает ErrNoChatID.

### Постраничная выдача

~~~go
func countAdmins(ctx context.Context, bot *maxi.Bot, chatID int64) (int, error) {
    opts := maxi.MembersOptions{Count: 100}
    total := 0
    for {
        page, err := bot.GetMembers(ctx, chatID, opts)
        if err != nil { return 0, err }
        for _, member := range page.Members {
            if member.IsAdmin || member.IsOwner { total++ }
        }
        if page.Marker == nil { return total, nil }
        opts.Marker = page.Marker
    }
}
~~~

Если нужны только администраторы, быстрее вызвать GetAdmins. Чтобы найти конкретных пользователей, передайте `maxi.MembersOptions{UserIDs: []int64{11, 22}}` без Count и Marker.

### Доступ к командам

Перед изменением чата проверяйте право инициатора на конкретное действие. Например, следующий обработчик разрешает снять закрепление только владельцу. Боту также нужны собственные права на эту операцию.

~~~go
func unpin(c maxi.Context) error {
    actor, err := c.SenderMember()
    if err != nil { return err }
    if !actor.IsOwner { return c.Send("Команда доступна владельцу чата.") }
    return c.Unpin()
}
~~~

Для проверки подключения к MAX задайте MAX_BOT_TOKEN и MAX_CHAT_ID тестовой группы, где бот уже состоит. Команда `go test -tags=integration -run '^TestLiveChat$' -count=1 .` запрашивает сведения о группе и членство самого бота. Обычные тесты не обращаются к MAX.

## Оформление сообщений и кнопки

[Пример с меню и отправкой файла](examples/rich/main.go) запускается через `go run ./examples/rich` с MAX_BOT_TOKEN и отключёнными вебхуками. В диалоге отправьте /start, затем выберите /help или /file. Команда /file загружает в MAX текстовый файл, созданный в памяти.

~~~go
func welcome(c maxi.Context) error {
    keyboard, err := maxi.NewKeyboard(
        maxi.Row(maxi.MessageButton("/help"), maxi.CallbackButton("OK", "ok")),
        maxi.Row(maxi.ClipboardButton("Скопировать код", "ABC")),
    )
    if err != nil { return err }
    user := c.Sender()
    if user == nil { return c.Send("Привет!") }
    return c.SendHTML("<b>Привет, " + maxi.EscapeHTML(user.FirstName) + "!</b>", keyboard)
}
~~~

MessageButton отправляет текст от пользователя. CallbackButton вызывает обработчик, зарегистрированный через `bot.OnCallback("ok", handler)`. Для ответа используйте `c.Answer("Готово")`. Также доступны LinkButton, AppButton, ContactButton и LocationButton. Последняя запрашивает подтверждение перед передачей местоположения.

NewKeyboard и c.SendKeyboard проверяют ограничения MAX. Допустимо до 30 рядов по 7 кнопок. В ряду со ссылкой, приложением, запросом контакта или геопозиции допускается до 3 кнопок. Функция Keyboard сохраняет прежнее поведение без проверки.

Для HTML экранируйте пользовательские строки через EscapeHTML. MentionHTML формирует ссылку на профиль и экранирует имя. В SendMarkdown передавайте доверенную разметку. Для текста без разметки используйте Send. Для отправки ответа с цитатой без уведомления используйте `msg, err := c.ReplyBody(maxi.HTML("<b>Спасибо!</b>").Silent())`.

### Медиа и редактирование

- `c.SendMedia("Фото", maxi.ImageURL(url))` отправляет изображение по публичному URL. Передавайте пустую подпись для отправки без текста.
- `c.SendMedia("", maxi.Sticker(code))` отправляет один стикер. Share создаёт предпросмотр ссылки.
- SendUpload принимает тип, имя файла, io.Reader, точный размер в байтах и подпись. Читатель закрывает вызывающий код. По умолчанию при ошибке attachment.not.ready библиотека повторяет отправку с тем же токеном через 1, 2 и 4 секунды. Отмена контекста прекращает ожидание. Другие ошибки возвращаются сразу.
- Для повторного использования вложения получите его через Upload и передавайте в SendMedia. Максимум 12 вложений, включая клавиатуру.

**Изменение в v0.4.0.** При редактировании nil в Attachments сохраняет вложения. Явный пустой срез `maxi.NewMessageBody{Attachments: []maxi.Attachment{}}` удаляет **все** вложения, включая фото и кнопки. Чтобы убрать только клавиатуру, передайте оставшиеся вложения в формате запроса MAX.

[Клавиатура MAX](https://dev.max.ru/docs-api/use-cases/sending-messages/keyboard/) · [Форматирование текста](https://dev.max.ru/docs-api/use-cases/sending-messages/text-formatting/)

## История, комментарии и отложенная отправка

[Справочник методов](API.md) содержит ссылки на официальную документацию MAX и соответствующие методы библиотеки.

### История и меню

- GetMessages принимает MessageQuery. Задайте ChatID и интервал времени либо передайте IDs. Границы Before и After задаются в миллисекундах Unix. Count принимает значения от 1 до 100, ноль оставляет значение по умолчанию.
- GetVideo принимает токен видео. Ссылки из URLs временные. Если видео недоступно, URLs может быть nil.
- SetCommands заменяет подсказки команд в интерфейсе MAX. Пустой срез удаляет все подсказки. Обработчики команд по-прежнему регистрируются через Handle.

### Комментарии

Для событий CommentCreated, CommentEdited и CommentRemoved методы Send и Reply работают в ветке поста. Если нет идентификатора поста, они возвращают ошибку. Ответ в канал автоматически не перенаправляется. В комментариях MAX не поддерживает вложения, ссылки и упоминания.

~~~go
err := bot.On(maxi.CommentCreated, func(c maxi.Context) error {
    if c.Text() == "/help" {
        return c.Reply("Напишите боту в личные сообщения.")
    }
    return nil
})
if err != nil { log.Fatal(err) }
~~~

### Напоминания

[Пример](examples/reminder/main.go) запускается через `go run ./examples/reminder`. В личном диалоге отправьте `/remind проверить почту`. Бот создаст реальное отложенное сообщение в MAX на час вперёд. Остановка приложения его не отменит.

~~~go
func later(c maxi.Context) error {
    msg, err := c.Schedule(time.Now().Add(time.Hour), maxi.Text("Пора проверить почту"))
    if err != nil { return err }
    return c.Send("ID напоминания " + msg.Body.MID)
}
~~~

MAX принимает время в пределах следующих 365 дней. Ограничьте создание отложенных сообщений до двух в секунду на чат. После изменения времени используйте новый ID из ответа EditScheduledMessage. После отправки фактический ID доступен в событии MessageCreated. Для отмены используйте DeleteScheduledMessage.

При ручном повторе после сетевого сбоя вызывайте ScheduleMessage с тем же ScheduleOptions.IdempotencyKey. Создайте ключ один раз через NewIdempotencyKey и сохраните его вместе с исходным запросом. Если ключ не задан, при каждом вызове создаётся новый.

## Как проверить подключение

В окружении с MAX_BOT_TOKEN выполните `go test -tags=integration -run '^TestLiveBot$' -count=1 .`. Тест запрашивает профиль и список вебхуков без отправки сообщений и чтения очереди обновлений. Для отдельной проверки членства нужен MAX_CHAT_ID тестовой группы. Обычная команда `go test ./...` не использует токен MAX.

Тест `go test -run '^TestBotRoundTrip$' -count=1 .` запускает локальный HTTP-сервер и проверяет путь от команды до ответа на кнопку. Он не проверяет права конкретного бота, доставку или сетевой доступ к MAX.

## Диагностика сети и TLS

В каталоге проекта выполните `go run ./examples/diagnose`. Проверка обращается к GET /me без токена, не читает сообщения и не меняет подписки. Ожидаемый ответ — HTTP 401. Он подтверждает доступность маршрута без проверки конкретного бота.

При ошибке неизвестного издателя проверьте цепочку сертификатов. Если вам нужен Russian Trusted Root CA, включите встроенную копию только для клиента MAX. В том же терминале выполните

~~~bash
unset MAX_CA_FILE
export MAX_USE_BUNDLED_CA=1
go run ./examples/diagnose
~~~

Вместо встроенной копии можно использовать файл. Сначала выполните `unset MAX_USE_BUNDLED_CA`, затем скачайте [официальный корневой сертификат](https://www.gosuslugi.ru/crt) и повторите проверку.

~~~bash
curl -fsSL --proto '=https' https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt -o root.crt
export MAX_CA_FILE="$PWD/root.crt"
go run ./examples/diagnose
~~~

В PowerShell укажите путь через `$env:MAX_CA_FILE = "C:\certs\root.crt"`. Не отключайте проверку TLS. В приложении создайте отдельный клиент для бота.

~~~go
data, err := os.ReadFile(os.Getenv("MAX_CA_FILE"))
if err != nil { log.Fatal(err) }
client, err := maxi.NewMAXHTTPClient(data)
if err != nil { log.Fatal(err) }
bot, err := maxi.NewBot(maxi.Settings{
    Token: os.Getenv("MAX_BOT_TOKEN"),
    Client: client,
})
if err != nil { log.Fatal(err) }
~~~

NewMAXHTTPClient сверяет SHA-256 первого сертификата PEM с отпечатком Russian Trusted Root CA выпуска 2022 года. Дополнительные сертификаты из файла не импортируются. Системное хранилище остаётся без изменений. При замене корневого сертификата проверьте актуальную версию библиотеки. Оба варианта поддерживают Run, NewFromEnv, HTTPClientFromEnv, примеры и интеграционные тесты. NewBot сам не читает файлы.

Если прокси сам устанавливает TLS-соединение с MAX, сертификат на машине приложения не меняет доверие прокси. При HTTP 503 проверьте `errors.Is(err, maxi.ErrServiceUnavailable)`. Для известного ответа шлюза об обрыве до получения заголовков также сработает `errors.Is(err, maxi.ErrUpstreamConnection)`. Точная причина обрыва устанавливается по журналам шлюза. Произвольный текст ответа прокси в ошибку не попадает.

При временных ошибках опрос учитывает Retry-After в секундах или в формате HTTP-даты. Если ждать нужно больше минуты, Updates возвращает ошибку с полем RetryAfter. Повторная отправка сообщений при 503 автоматически не выполняется.

## Кнопки с параметрами

Запустите `go run ./examples/pages` с заданным MAX_BOT_TOKEN и отключёнными вебхуками. Отправьте /pages в личном диалоге. [Пример](examples/pages/main.go) перелистывает подсказки в одном сообщении.

~~~go
err := bot.OnCallbackPrefix("page:", func(c maxi.Context) error {
    n, err := strconv.Atoi(c.CallbackData())
    if err != nil || n < 1 || n > 10 {
        return c.Answer("Такой страницы нет")
    }
    return c.AnswerWithMessage(maxi.Text(fmt.Sprintf("Страница %d", n)), "")
})
if err != nil { log.Fatal(err) }
~~~

Для `page:3` обработчик получает строку `3`. Порядок выбора — точный OnCallback, самый длинный совпавший префикс, затем общий On(MessageCallback). В точном и общем обработчиках CallbackData возвращает всю строку. Групповые фильтры действуют после выбора маршрута. Отклонённое событие не переходит к следующему обработчику. Проверяйте параметры и права пользователя на каждое действие.

## Вложения и сообщения

- `c.Attachments()` возвращает вложения в порядке получения. Используйте их только для чтения. Для первого совпадения используйте `file, ok := c.Attachment("file")`.
- Для файлов доступны Filename и Size в байтах. DecodeMedia читает токен и URL, а ReuseMedia создаёт вложение для повторной отправки по токену без временного URL. Не передавайте полученное имя файла в файловую систему без проверки.
- `c.SendLocation(latitude, longitude)` отправляет координаты. У входящего вложения location вызовите `lat, lon, ok := a.Coordinates()`. Нулевые координаты допустимы.
- `c.SendContact(name, userID)` отправляет контакт MAX. VCard создаёт карточку из готовой строки VCF. DecodeContact извлекает данные контакта без подтверждения их подлинности. Не используйте их для авторизации.
- `c.MessageID()` даёт идентификатор сообщения. Edit и Delete учитывают, относится событие к сообщению или комментарию. Для изменения отложенной отправки используйте EditScheduledMessage с явным временем. ForwardTo пересылает опубликованное сообщение указанному получателю. До удаления и пересылки проверяйте права и получателя.

При обновлении до v0.6.0 используйте именованные поля в литералах Attachment и MessageBody. В этих структурах появились дополнительные поля. Для координат используйте Location. Одна карточка контакта может сопровождаться только клавиатурой.
