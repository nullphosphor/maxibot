# Examples

[Home](../README.md) · [Guide](../docs/guide.md) · [Русский](README.ru.md)

Run each program from the repository root. Stop it with Ctrl+C before starting another. For long polling, disable webhooks and stop other consumers of the same token.

To try the handlers offline, run `go test -v ./examples/showcase -run '^TestOffline'`. For a live test, set `MAX_BOT_TOKEN` using the [setup instructions](../README.en.md#first-bot). Only showcase also reads a local `.env` file.

Use a test chat. Some examples send real messages and print message content. The demo bots use Russian prompts.

| Example | Run | What to try |
| --- | --- | --- |
| [diagnose](diagnose/main.go) | `go run ./examples/diagnose` | Check connectivity without a token. Expect HTTP 401. |
| [getme](getme/main.go) | `go run ./examples/getme` | Print the bot name and ID. |
| [getupdates](getupdates/main.go) | `go run ./examples/getupdates` | Fetch one batch. Message text appears in the terminal. |
| [polling](polling/main.go) | `go run ./examples/polling` | Print event types and timestamps continuously. |
| [quickstart](quickstart/main.go) | `go run ./examples/quickstart` | Send /start and /ping. |
| [ping](ping/main.go) | `go run ./examples/ping` | Send /ping and check the middleware log. |
| [menu](menu/main.go) | `go run ./examples/menu` | Send /start, try the connection button and send /echo hello. |
| [pages](pages/main.go) | `go run ./examples/pages` | Send /pages, turn a page and close the menu. |
| [dialog](dialog/main.go) | `go run ./examples/dialog` | Send /start in private, enter a name and confirm or decline. |
| [showcase](showcase/) | `go run ./examples/showcase` | Try /plan or explore the menu with /start. |
| [rich](rich/main.go) | `go run ./examples/rich` | Send /start and choose help or file. |
| [chat](chat/main.go) | `go run ./examples/chat` | Send /chat in a group the bot can read. |
| [sendmessage](sendmessage/main.go) | `go run ./examples/sendmessage` | Set MAX_CHAT_ID first. The bot sends a message immediately. |
| [reminder](reminder/main.go) | `go run ./examples/reminder` | Send /remind check mail in private. MAX schedules it for one hour later, even if the bot stops. |
| [workers](workers/main.go) | `go run ./examples/workers` | Try /ping concurrently. Set MAX_BOT_USERNAME for group mentions. |
| [webhook](webhook/main.go) | `go run ./examples/webhook` | Read the [webhook guide](../docs/guide.md#webhooks) before testing /ping over HTTPS. |

[Offline tests](../maxibottest/) · [TLS troubleshooting](../docs/guide.md#tls-certificates)
