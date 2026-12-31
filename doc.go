// Package maxibot builds MAX bots using long polling or authenticated webhooks.
//
// Create a Bot with NewBot. Register middleware with Bot.Use before adding
// commands with Bot.Handle, events with Bot.On and buttons with Bot.OnCallback.
// Start polling with Bot.Start, or serve the handler returned by Bot.Webhook.
// Webhook handlers may run concurrently. Protect shared application state.
//
// Use Bot.GetUpdates and Bot.Dispatch for applications that store their own
// cursor. Update.Raw preserves event fields that lack typed accessors.
package maxibot
