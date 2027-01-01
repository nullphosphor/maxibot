# Showcase

[Examples](../README.md) · [Русский](README.ru.md)

Run a test bot with Go 1.25+ from the repository root. For an offline check, run `go test ./examples/showcase`. The live demo uses Russian prompts.

## Start polling

Disable webhooks and stop other pollers for this token. Set `MAX_BOT_TOKEN` or create a local `.env` in the repository root using [.env.example](.env.example). Keep it private. Set `MAX_APP` to the bot name for a connected Mini App if available. Only these two settings are read from the file.

~~~sh
go run ./examples/showcase
~~~

Stop with Ctrl+C. Stop the previous process before switching modes.

## Private chat

| Command | Expected behavior |
| --- | --- |
| /start | Open the menu and try the connection check. This resets the conversation. |
| /buttons | Try message, callback, link and clipboard buttons. Sharing contacts or location sends personal data to the chat. You can skip both. |
| /profile | Show the sender’s name and ID. |
| /media | Upload a bundled photo, video, audio clip or file. No local FFmpeg installation is required. |
| /messages | Edit, quote, forward and delete a test message. |
| /format | Compare HTML and Markdown. |
| /location | Receive a fixed map location without sharing your own. |
| /app | Open a configured Mini App by button or link. |
| /plan | Enter a topic, then 0 and 15. Expect a validation prompt followed by a weekly plan. |
| /dialog | Enter a topic and confirm it or go back. |
| /cancel | Clear the current conversation and return to the menu. |
| /reminder check mail | Schedule a message for five minutes later. Check for delivery before retrying. |

## Groups and channels

Use a test group where the bot can read members and pin messages. Send `/admin` to check the member count and your role. Admins and owners can use `/admin list`. The owner can use `/admin pin` to pin the command itself, potentially replacing an existing pin.

For comments, supply a test channel ID and your user ID from /profile. Give the bot permission to read and reply to comments. Post `/testcomment` below a channel post. The reply is visible to readers. Both IDs are required.

~~~sh
MAX_CHANNEL_ID=-123456 MAX_TEST_USER_ID=123456 go run ./examples/showcase
~~~

## Redis

Use a dedicated prefix for each bot. Start /dialog, enter a topic and restart with the same command. Confirm within ten minutes without sending /start. The bot should remember the topic.

~~~sh
MAX_REDIS_URL=redis://127.0.0.1:6379 MAX_REDIS_PREFIX=showcase-test go run ./examples/showcase
~~~

## Webhook

Proxy a public HTTPS endpoint to `http://127.0.0.1:8080/max`. In both Bash terminals set the same URL and a random secret of 5–256 letters, digits, underscores or hyphens. Redelivery can run a command twice. Use a test bot.

~~~bash
export MAX_WEBHOOK_URL=https://example.org/max
read -rs -p 'Webhook secret: ' MAX_WEBHOOK_SECRET
export MAX_WEBHOOK_SECRET
~~~

Start the server in the first terminal.

~~~sh
MAX_WEBHOOK_MODE=serve go run ./examples/showcase
~~~

Subscribe once in the second terminal. Test /start and the buttons. Unsubscribe and stop the server before returning to polling.

~~~sh
MAX_WEBHOOK_MODE=subscribe go run ./examples/showcase
# After testing
MAX_WEBHOOK_MODE=unsubscribe go run ./examples/showcase
~~~

## Troubleshooting

The bot continues after individual command errors. Polling stops on terminal errors. Run `go run ./examples/diagnose` without a token and expect HTTP 401. For HTTP 503, check API availability from your network. For an unknown issuer, follow the [TLS guide](../../docs/guide.md#tls-certificates).
