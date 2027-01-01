# Примеры maxibot

[English](README.md)

[Главная](../README.md) · [Руководство](../README.ru.md) · [English quick start](../README.en.md)

Каждая папка — отдельная программа. Запускайте команды из корня клонированного репозитория. Для остановки нажмите Ctrl+C.

## С чего начать

**Без токена.** Выполните `go test -v ./examples/showcase -run '^TestOffline'`. Тесты используют [maxibottest](../maxibottest/README.ru.md) и не обращаются к MAX.

**С токеном.** Остановите другие экземпляры бота и отключите его Webhook перед Long Polling. В Bash или Zsh введите токен в терминале. Не вставляйте его в исходники или историю команд.

~~~bash
printf 'MAX token: '
read -rs MAX_BOT_TOKEN
export MAX_BOT_TOKEN
go run ./examples/quickstart
~~~

Отправьте боту `/ping`. Получив `pong`, остановите пример и переходите к следующему. Только showcase читает локальный файл .env. Для остальных программ используйте переменные окружения.

## Выберите задачу

### Подключение и события

| Код | Запуск | Результат |
| --- | --- | --- |
| [diagnose](diagnose/main.go) | `go run ./examples/diagnose` | Проверяет сеть без токена. Ожидает HTTP 401 |
| [getme](getme/main.go) | `go run ./examples/getme` | Выводит имя и ID бота |
| [getupdates](getupdates/main.go) | `go run ./examples/getupdates` | Получает одну порцию событий. Текст сообщений попадёт в терминал |
| [polling](polling/main.go) | `go run ./examples/polling` | Непрерывно выводит тип и время событий |

### Команды, меню и диалоги

| Код | Запуск | Действие в MAX |
| --- | --- | --- |
| [quickstart](quickstart/main.go) | `go run ./examples/quickstart` | Отправьте /start и /ping |
| [ping](ping/main.go) | `go run ./examples/ping` | Отправьте /ping и проверьте запись middleware в терминале |
| [menu](menu/main.go) | `go run ./examples/menu` | Отправьте /start, нажмите «Проверить связь», попробуйте /echo привет |
| [pages](pages/main.go) | `go run ./examples/pages` | Отправьте /pages, перелистните подсказку и закройте меню |
| [dialog](dialog/main.go) | `go run ./examples/dialog` | В личном чате отправьте /start, имя, затем «да» или «нет» |
| [showcase](showcase/README.ru.md) | `go run ./examples/showcase` | Откройте /start или составьте план через /plan. [Все сценарии](showcase/README.ru.md) |

### Файлы, группы и отправка

Используйте тестовый чат. Эти программы могут отправлять реальные сообщения.

| Код | Запуск | Действие |
| --- | --- | --- |
| [rich](rich/main.go) | `go run ./examples/rich` | Отправьте /start и нажмите «Помощь» или «Файл» |
| [chat](chat/main.go) | `go run ./examples/chat` | Отправьте /chat в группе, где бот может получать сообщения |
| [sendmessage](sendmessage/main.go) | `go run ./examples/sendmessage` | Укажите MAX_CHAT_ID заранее. При запуске бот сразу отправляет сообщение |
| [reminder](reminder/main.go) | `go run ./examples/reminder` | Отправьте /remind проверить почту в личном чате. MAX сохранит напоминание на час даже после остановки программы |

### Развёртывание

| Код | Запуск | Особенности |
| --- | --- | --- |
| [workers](workers/main.go) | `go run ./examples/workers` | Параллельная обработка /ping. Для групповых упоминаний задайте MAX_BOT_USERNAME. [Порядок и остановка](../RELIABILITY.ru.md) |
| [webhook](webhook/main.go) | `go run ./examples/webhook` | Для /ping нужен HTTPS, секрет и подписка. Сначала прочтите [настройку Webhook](../README.ru.md#вебхуки) |

Если запуск не удался, проверьте [настройки TLS](../README.ru.md#диагностика-сети-и-tls) и [частые ошибки](../QUICKSTART.ru.md#если-бот-не-отвечает).
