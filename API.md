# MAX Bot API · maxibot

[Quick start](README.en.md) · [Examples](examples/) · [Go reference](https://pkg.go.dev/github.com/nullphosphor/maxibot)

This index maps 38 documented HTTP operations to Go methods. Live verification requires a MAX bot.

| MAX reference | Bot method |
| --- | --- |
| [`GET /me`](https://dev.max.ru/docs-api/methods/GET/me/) | [`GetMe`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetMe) |
| [`PATCH /me/commands`](https://dev.max.ru/docs-api/methods/PATCH/me/commands/) | [`SetCommands`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.SetCommands) |
| [`GET /updates`](https://dev.max.ru/docs-api/methods/GET/updates/) | [`GetUpdates`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetUpdates) |
| [`GET /subscriptions`](https://dev.max.ru/docs-api/methods/GET/subscriptions/) | [`GetSubscriptions`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetSubscriptions) |
| [`POST /subscriptions`](https://dev.max.ru/docs-api/methods/POST/subscriptions/) | [`Subscribe`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.Subscribe) |
| [`DELETE /subscriptions`](https://dev.max.ru/docs-api/methods/DELETE/subscriptions/) | [`Unsubscribe`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.Unsubscribe) |
| [`GET /chats/{chatId}`](https://dev.max.ru/docs-api/methods/GET/chats/-chatId-/) | [`GetChat`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetChat) |
| [`PATCH /chats/{chatId}`](https://dev.max.ru/docs-api/methods/PATCH/chats/-chatId-/) | [`EditChat`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.EditChat) |
| [`POST /chats/{chatId}/actions`](https://dev.max.ru/docs-api/methods/POST/chats/-chatId-/actions/) | [`SendChatAction`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.SendChatAction) |
| [`GET /chats/{chatId}/pin`](https://dev.max.ru/docs-api/methods/GET/chats/-chatId-/pin/) | [`GetPinnedMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetPinnedMessage) |
| [`PUT /chats/{chatId}/pin`](https://dev.max.ru/docs-api/methods/PUT/chats/-chatId-/pin/) | [`PinMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.PinMessage) |
| [`DELETE /chats/{chatId}/pin`](https://dev.max.ru/docs-api/methods/DELETE/chats/-chatId-/pin/) | [`UnpinMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.UnpinMessage) |
| [`GET /chats/{chatId}/members`](https://dev.max.ru/docs-api/methods/GET/chats/-chatId-/members/) | [`GetMembers`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetMembers) |
| [`POST /chats/{chatId}/members`](https://dev.max.ru/docs-api/methods/POST/chats/-chatId-/members/) | [`AddMembers`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.AddMembers) |
| [`DELETE /chats/{chatId}/members`](https://dev.max.ru/docs-api/methods/DELETE/chats/-chatId-/members/) | [`RemoveMember`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.RemoveMember) |
| [`GET /chats/{chatId}/members/me`](https://dev.max.ru/docs-api/methods/GET/chats/-chatId-/members/me/) | [`GetMembership`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetMembership) |
| [`DELETE /chats/{chatId}/members/me`](https://dev.max.ru/docs-api/methods/DELETE/chats/-chatId-/members/me/) | [`LeaveChat`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.LeaveChat) |
| [`GET /chats/{chatId}/members/admins`](https://dev.max.ru/docs-api/methods/GET/chats/-chatId-/members/admins/) | [`GetAdmins`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetAdmins) |
| [`POST /chats/{chatId}/members/admins`](https://dev.max.ru/docs-api/methods/POST/chats/-chatId-/members/admins/) | [`SetAdmins`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.SetAdmins) |
| [`DELETE /chats/{chatId}/members/admins/{userId}`](https://dev.max.ru/docs-api/methods/DELETE/chats/-chatId-/members/admins/-userId-/) | [`RevokeAdmin`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.RevokeAdmin) |
| [`GET /messages`](https://dev.max.ru/docs-api/methods/GET/messages/) | [`GetMessages`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetMessages) |
| [`GET /messages/{messageId}`](https://dev.max.ru/docs-api/methods/GET/messages/-messageId-/) | [`GetMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetMessage) |
| [`POST /messages`](https://dev.max.ru/docs-api/methods/POST/messages/) | [`SendMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.SendMessage) |
| [`PUT /messages`](https://dev.max.ru/docs-api/methods/PUT/messages/) | [`EditMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.EditMessage) |
| [`DELETE /messages`](https://dev.max.ru/docs-api/methods/DELETE/messages/) | [`DeleteMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.DeleteMessage) |
| [`POST /answers`](https://dev.max.ru/docs-api/methods/POST/answers/) | [`AnswerCallback`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.AnswerCallback) |
| [`POST /uploads`](https://dev.max.ru/docs-api/methods/POST/uploads/) | [`Upload`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.Upload), [`CreateUpload`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.CreateUpload) |
| [`GET /videos/{videoToken}`](https://dev.max.ru/docs-api/methods/GET/videos/-videoToken-/) | [`GetVideo`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetVideo) |
| [`GET /messages/{messageId}/comments`](https://dev.max.ru/docs-api/methods/GET/messages/-messageId-/comments/) | [`GetComments`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetComments) |
| [`GET /messages/{messageId}/comments/{commentId}`](https://dev.max.ru/docs-api/methods/GET/messages/-messageId-/comments/-commentId-/) | [`GetComment`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetComment) |
| [`POST /messages/{messageId}/comments`](https://dev.max.ru/docs-api/methods/POST/messages/-messageId-/comments/) | [`SendComment`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.SendComment) |
| [`PUT /messages/{messageId}/comments`](https://dev.max.ru/docs-api/methods/PUT/messages/-messageId-/comments/) | [`EditComment`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.EditComment) |
| [`DELETE /messages/{messageId}/comments`](https://dev.max.ru/docs-api/methods/DELETE/messages/-messageId-/comments/) | [`DeleteComment`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.DeleteComment) |
| [`GET /scheduled-messages`](https://dev.max.ru/docs-api/methods/GET/scheduled-messages/) | [`GetScheduledMessages`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetScheduledMessages) |
| [`GET /scheduled-messages/{messageId}`](https://dev.max.ru/docs-api/methods/GET/scheduled-messages/-messageId-/) | [`GetScheduledMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.GetScheduledMessage) |
| [`POST /scheduled-messages`](https://dev.max.ru/docs-api/methods/POST/scheduled-messages/) | [`ScheduleMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.ScheduleMessage) |
| [`PUT /scheduled-messages`](https://dev.max.ru/docs-api/methods/PUT/scheduled-messages/) | [`EditScheduledMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.EditScheduledMessage) |
| [`DELETE /scheduled-messages`](https://dev.max.ru/docs-api/methods/DELETE/scheduled-messages/) | [`DeleteScheduledMessage`](https://pkg.go.dev/github.com/nullphosphor/maxibot#Bot.DeleteScheduledMessage) |
