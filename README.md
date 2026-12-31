# maxibot

A simple and idiomatic Go framework for building MAX bots,
inspired by Telebot.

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

## Installation

```bash
go get github.com/nullphosphor/maxibot
```

## Getting started

Obtain a bot token from the MAX developer platform.

Set the `MAX_BOT_TOKEN` environment variable.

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

## Long polling

With webhooks disabled and `MAX_BOT_TOKEN` set, run `go run ./examples/polling`. Press Ctrl+C to stop.

Use `for update, err := range bot.Updates(ctx)` and check `err` before handling each event. The next batch is requested after the loop processes the current one. Breaking the loop or canceling the context stops polling without an error. Each new loop starts without a saved marker.

Timeouts, HTTP 429 and 5xx responses trigger up to three retries after 1, 2 and 4 seconds. Other errors end the loop after yielding the error once.

## Handling a message

Run `go run ./examples/ping` with webhooks disabled and `MAX_BOT_TOKEN` set. The bot sends a real `pong` message when a user sends `/ping`.

After registering commands, call `bot.Start(ctx)` to poll and dispatch updates in order. Cancel the context to stop cleanly. A terminal polling error or the first handler error stops the loop and is returned to the caller. For custom error handling, use `Updates` and `Dispatch` directly.

Register a command with `bot.Handle("/ping", handler)` and check the returned error. Call `bot.Dispatch(ctx, update)` for each event. Commands match the first word of new user messages, so `/ping hello` reaches the same handler as `/ping`. The handler receives the full text.

Inside the polling loop, call `c := bot.NewContext(ctx, update)`. Use `c.Text()` to read text and `c.Send("pong")` to post to the same chat. For a direct message without a chat ID, `Send` uses the sender ID. Events without a destination return an error.

## Middleware

Call `bot.Use(first, second)` before registering commands and check the returned error. Each subsequent `Handle` wraps its handler once. The first middleware runs first and can call `next(c)` or return early to stop processing. Earlier registrations keep their original chain. See `examples/ping` for a logging example.

## TLS certificates

The MAX API uses certificates issued by the Russian
Trusted Certificate Authority.

If you encounter an `x509: certificate signed by unknown
authority` error on Linux, download the official root
certificate:

```bash
mkdir -p ~/.config/maxibot/certs

curl -fL \
  https://gu-st.ru/content/lending/russian_trusted_root_ca_pem.crt \
  -o ~/.config/maxibot/certs/root.crt
```

Run the example with the certificate:

```bash
SSL_CERT_FILE="$HOME/.config/maxibot/certs/root.crt" \
  go run ./examples/getme
```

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