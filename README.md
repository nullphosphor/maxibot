# maxibot

[Interactive showcase bot](examples/showcase/)

A simple and idiomatic Go framework for building MAX bots,
inspired by Telebot.

[Быстрый старт на русском](README.ru.md) · [Interactive menu](examples/menu/main.go) · [Webhook server](examples/webhook/main.go)

[MAX API method index](API.md) · [Scheduled reminder](examples/reminder/main.go)

## Status

The project is under active development.
The public API may change before the first stable release.

## Features

- HTTP client with context support
- Custom HTTP client configuration
- Structured API errors
- Bot information retrieval (GetMe)
- Sending messages to users and chats (`SendMessage`)
- Receiving a batch of events (`GetUpdates`)
- Continuous long polling (`Updates`)
- Commands, event handlers, middleware and authenticated webhooks
- Inline keyboards, callback answers, quoted replies and message editing
- Streaming multipart uploads for images, files, audio and video

## Installation
Requires Go 1.25 or newer. The core package uses only the standard library at runtime. The optional redisstore package imports go-redis.

```bash
go get github.com/nullphosphor/maxibot
```

## Offline handler tests

Use [maxibottest](maxibottest/) from a Go test. The [complete example](maxibottest/example_test.go) registers handlers on a fresh offline bot. To reuse existing routes, pass a bot as the second argument.

~~~go
test := maxibottest.New(t, bot)
test.Send("/start")
test.ExpectText("Привет!")
test.Click("Профиль")
test.ExpectText("Ваш профиль")
~~~

The simulated private chat supports callback and message buttons, notifications, replies, edits and deletions. Messages and edits are consumed in order. Each test bot uses its own in-memory transport and state store. Existing handler closures may share state or access external services. Use c.Bot() inside handlers and inject fakes for other clients. See the [showcase tests](examples/showcase/offline_test.go).

## Getting started

Obtain a bot token from the MAX developer platform.

Set the `MAX_BOT_TOKEN` environment variable and disable webhooks for this bot. Save this [example](examples/quickstart/main.go) as main.go and run `go run .`. Send /ping to get pong.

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

Run reads environment variables and stops on cancellation, a terminal polling error or the first handler failure. NewFromEnv gives you a Bot for middleware, events and callbacks. NewBot accepts explicit settings. See the [v0.8.0 review](RELEASE.ru.md) for migration and benchmark notes.

Clone the repository:

```bash
git clone https://github.com/nullphosphor/maxibot.git
cd maxibot
```

Run the example:

```bash
go run ./examples/getme
```

To send a real message to a chat, set `MAX_CHAT_ID` and `MAX_BOT_TOKEN`, then run `go run ./examples/sendmessage`.

With webhooks disabled, run `go run ./examples/getupdates` to wait for one batch of new messages. The example prints message text to the terminal.

For subsequent requests, pass `page.Marker` as `GetUpdatesOptions.Marker` after processing the batch. The default HTTP client times out after one minute. For longer polls, configure `Settings.Client` with a timeout greater than the requested wait.

## Keyboards, filters and forms

- [NewKeyboardBuilder](examples/showcase/keyboard.go) supports chained Row and Grid calls. Build returns a checked attachment. Send validates and sends it directly.
- [OnMessage](examples/showcase/handlers.go) runs the first matching filter after registered commands and active conversation steps, before the MessageCreated fallback. Combine TextIs, TextPrefix, TextMatches and custom filters with All, Any and Not. Middleware runs after selection.
- [HandleForm](examples/showcase/plan.go) registers a command and its text questions together. Validate returns a retry prompt or an empty string. A successful Complete clears the conversation. Register /cancel separately to call ClearState. Use OnState for branching.

Try /plan in showcase. The form works with both memory and Redis state stores. See the [Russian guide](README.ru.md#клавиатуры-фильтры-и-формы).

## Concurrent polling and reliability

See the [worker example](examples/workers/main.go) and [Russian guide](RELIABILITY.ru.md). StartConcurrent limits worker count per page and keeps each user's events in order. Actorless events use the chat ID. A failed page is left uncommitted. Make side effects idempotent. Cancellation stops intake and grants active handlers ShutdownTimeout before canceling their contexts. Workers must honor cancellation. StartConcurrent waits for them to return.

Dispatch now recovers panics as ErrHandlerPanic. OnError observes dispatch failures without swallowing them. Polling failures are returned by the polling method. Pre runs before routing. Use StripBotMention with your own bot username for group commands. HandleWith adds command-specific middleware. Context.Set and Get share values within a single dispatch.

SetRetryPolicy configures Poll, RateLimit and Upload delays. Nil uses defaults and an explicit empty slice disables retries. RateLimit retries explicit HTTP 429 responses from Bot API requests other than /updates only when configured. Upload reuses an already uploaded token. Ambiguous message writes are not automatically replayed after network failures or HTTP 5xx responses.

## Long polling

With webhooks disabled and `MAX_BOT_TOKEN` set, run `go run ./examples/polling`. Press Ctrl+C to stop.

Use `for update, err := range bot.Updates(ctx)` and check `err` before handling each event. The next batch is requested after the loop processes the current one. Breaking the loop or canceling the context stops polling without an error. Each new loop starts without a saved marker.

By default timeouts, HTTP 429 and 5xx responses trigger up to three retries with minimum delays of 1, 2 and 4 seconds, subject to Retry-After. Other errors end the loop after yielding the error once.

## Handling a message

Run `go run ./examples/ping` with webhooks disabled and `MAX_BOT_TOKEN` set. The bot sends a real `pong` message when a user sends `/ping`.

After registering commands, call `bot.Start(ctx)` to poll and dispatch updates in order. Cancel the context to stop cleanly. A terminal polling error or the first handler error stops the loop and is returned to the caller. For custom error handling, use `Updates` and `Dispatch` directly.

Register a command with `bot.Handle("/ping", handler)` and check the returned error. Call `bot.Dispatch(ctx, update)` for each event. Commands match the first word of new user messages, so `/ping hello` reaches the same handler as `/ping`. The handler receives the full text.

Inside the polling loop, call `c := bot.NewContext(ctx, update)`. Use `c.Text()` to read text and `c.Send("pong")` to post to the same chat. For a direct message without a chat ID, `Send` uses the sender ID. Events without a destination return an error.

## Middleware

Call `bot.Use(first, second)` before registering commands and check the returned error. Each subsequent `Handle` wraps its handler once. The first middleware runs first and can call `next(c)` or return early to stop processing. Earlier registrations keep their original chain. See `examples/ping` for a logging example.

## Events and buttons

Register `bot.On(maxi.BotStarted, welcome)` to handle the start event. Use `bot.On(maxi.MessageCreated, fallback)` for unmatched user messages. `bot.OnCallback("ping", handler)` matches the exact payload of `maxi.CallbackButton("Ping", "ping")`. Use `c.Answer("Pong")` to acknowledge it. See [the menu example](examples/menu/main.go).

## Webhooks

Use a dedicated random `MAX_WEBHOOK_SECRET` and serve [the webhook example](examples/webhook/main.go) behind an HTTPS reverse proxy forwarding /max to 127.0.0.1:8080. Set `MAX_WEBHOOK_URL` to the public URL including /max. Run `WEBHOOK_ACTION=subscribe go run ./examples/webhook` once after the server is reachable. Use `WEBHOOK_ACTION=unsubscribe` before switching back to polling. Requests are limited to 1 MiB. Concurrent delivery and retries require thread-safe, idempotent handlers.

## Conversations and filters

Run `go run ./examples/dialog` and send /start in a private chat. The [example](examples/dialog/main.go) uses OnState for step routing, Group for local middleware and Only for filters. Commands bypass state handlers. Use SetState to replace the step and its string map, State to read a snapshot and ClearState to end a conversation.

The default per-bot memory store has no expiry. Use NewMemoryStore with a positive TTL or redisstore.New with a separate key prefix per bot. With OnState, one Bot serializes events per chat and actor. Route each conversation to one worker across replicas. Redis persistence does not provide distributed locking.

Run Redis integration tests with `MAXIBOT_TEST_REDIS=127.0.0.1:6379 go test -race ./...` against an isolated Redis instance.

## Chats and members

Run `go run ./examples/chat` to try /chat in a group. Use ChatID for local routing, Chat for fresh metadata, and SenderMember to check the actor before privileged operations. The bot also needs the corresponding MAX permissions. ChatPatch preserves omitted fields. GetMembers accepts either specific UserIDs or a Count (1–100) and optional Marker. A nil response marker ends pagination.

For an opt-in read-only smoke test, set MAX_BOT_TOKEN and MAX_CHAT_ID for a test group and run `go test -tags=integration -run TestLiveChat -count=1 .`. See [the chat guide](README.ru.md#чаты-и-участники) for examples.

## Rich messages

Run `go run ./examples/rich` and send /start to try validated keyboard rows, HTML, Markdown and an in-memory file upload. Use EscapeHTML for user input and Send for untrusted plain text. NewKeyboard checks button limits, while Keyboard accepts unchecked layouts. SendUpload reuses the token on attachment.not.ready with minimum delays of 1, 2 and 4 seconds, subject to Retry-After. Other errors return immediately.

**Migration to v0.4.0**. On edits, nil Attachments preserves existing attachments. An explicit empty slice removes every attachment, including media and keyboard. Use nil if you previously passed an empty slice to leave attachments unchanged.

## History, comments and scheduled messages

Use GetMessages with a chat ID and time window or an explicit list of IDs. SetCommands replaces the MAX command menu independently of Handle. GetVideo resolves a video token to temporary URLs.

**Migration to v0.5.0**. Send and Reply on comment events target the post thread. Missing post IDs fail closed. Use SendMessage with an explicit destination for separate channel posts.

ScheduleMessage accepts a future time up to 365 days ahead. Reuse a stable UUID v4 IdempotencyKey on retries. Editing a scheduled time may change the message ID. Use the returned ID to cancel or edit it again. See the [reminder example](examples/reminder/main.go).

With MAX_BOT_TOKEN set, run `go test -tags=integration -run TestLiveBot -count=1 .` to read the bot profile and subscriptions without consuming updates. Run `go test -run TestBotRoundTrip .` for the offline HTTP scenario.

## Dynamic callbacks and incoming attachments

Run `go run ./examples/pages` and send /pages in a private dialog. OnCallbackPrefix matches the longest registered prefix after exact callbacks. CallbackData gives the remaining suffix. Validate it before use. AnswerWithMessage acknowledges and updates the message in one request.

Use Context.Attachment to find a file, contact or location. ReuseMedia produces a token-only attachment. DecodeContact does not verify identity. Coordinates preserves zero values. Edit and Delete choose the message or comment endpoint from the event. Check permissions before editing, deleting or forwarding content.

For v0.6.0 use keyed Attachment and MessageBody literals because new fields were added. Use Location for coordinates. A contact can only be paired with a keyboard.

## TLS certificates

The default client uses system trust. For an unknown issuer, check the certificate chain. To explicitly trust the bundled [Russian Trusted Root CA](https://www.gosuslugi.ru/crt) for the MAX client, run these commands in the same shell as your bot.

~~~bash
unset MAX_CA_FILE
export MAX_USE_BUNDLED_CA=1
go run ./examples/diagnose
~~~

Alternatively, use a local copy of the official certificate.

~~~bash
unset MAX_USE_BUNDLED_CA
export MAX_CA_FILE="$HOME/.config/maxibot/certs/root.crt"
go run ./examples/diagnose
~~~

HTTP 401 is expected for this unauthenticated probe. In your application, pass the PEM bytes to `maxi.NewMAXHTTPClient` and set `Settings.Client` to the result. Run, NewFromEnv, HTTPClientFromEnv, the examples and live tests support both options. Set only one. NewBot ignores environment variables. The library does not change system trust. A TLS-terminating proxy may need its own trust configuration.

A 503 response matches `maxi.ErrServiceUnavailable`. A recognized gateway failure before upstream headers also matches `maxi.ErrUpstreamConnection`. For polling, Retry-After is a minimum delay. A delay above one minute returns the error immediately so the application can decide when to resume.

Official certificates: https://www.gosuslugi.ru/crt

Never disable TLS certificate verification.

## Testing

```bash
go test ./...
go test -race ./...
go vet ./...
```

## Documentation

- [MAX API](https://dev.max.ru/docs-api)
- [Go package documentation](https://pkg.go.dev/github.com/nullphosphor/maxibot)
## v0.7.0

Use keyed literals for User, Attachment, ChatIcon and MediaPayload. A file can only be paired with one keyboard. CreateUpload exposes temporary upload targets for custom clients. Upload sends a single multipart request without automatic resume.

StartWithOptions and UpdatesWithOptions accept PollOptions with filters and a starting marker. SaveMarker runs after each fully processed page with a changed marker. Make handlers idempotent because an interrupted page can be replayed.

BotLink, AppLink and ShareLink build [MAX links](https://dev.max.ru/help/deeplinks/). On the server, call `miniapp.Validate(initData, token, 5*time.Minute)` from `github.com/nullphosphor/maxibot/miniapp` to verify [WebAppData](https://dev.max.ru/docs/webapps/validation/). Enforce replay protection separately. VerifyContact checks the exact vCard bytes against a hex signature. It does not authenticate other contact fields.
