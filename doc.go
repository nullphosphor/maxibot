// Package maxibot builds MAX Messenger bots using long polling or authenticated webhooks.
//
// Start a command bot with [RunToken] and a [Commands] map. For custom routes,
// create a bot with [New], register handlers and call [Bot.Run]. To read
// MAX_BOT_TOKEN from the environment, use [Run] or [NewFromEnv]. These
// entry points support MAX_USE_BUNDLED_CA=1 or MAX_CA_FILE.
//
// Use [NewBot] for explicit settings. Register middleware with [Bot.Use]
// before adding commands with [Bot.Handle], events with [Bot.On] or buttons
// with [Bot.OnCallback]. Test handlers offline with [maxibottest].
//
// Use [Bot.Start] to control polling with a context, or serve the handler
// returned by [Bot.Webhook]. Webhook handlers may run concurrently.
// Protect shared application state.
//
// Use [Bot.GetUpdates] and [Bot.Dispatch] to manage your own cursor.
// Update.Raw preserves event fields that lack typed accessors.
//
// [maxibottest]: https://pkg.go.dev/github.com/nullphosphor/maxibot/maxibottest
package maxibot
