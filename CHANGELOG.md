# Changelog

[Releases](https://github.com/nullphosphor/maxibot/releases) · [Upgrade guide](docs/guide.md) · [Руководство](README.ru.md)

## [v1.0.0](https://github.com/nullphosphor/maxibot/compare/v0.14.0...v1.0.0)

- First stable release. The 1.x series keeps the documented public Go API compatible. Use keyed struct literals and handle unknown event types.
- Continuous polling now stops with an error after consuming a nonempty page with a missing or unchanged marker to avoid replay loops.
- GetMessage rejects backslashes in path IDs. Upload rejects overflowing multipart lengths before requesting an upload URL.
- See the [release notes and remaining live checks](RELEASE.ru.md).

## [v0.14.0](https://github.com/nullphosphor/maxibot/compare/v0.13.0...v0.14.0)

- Start a command bot with `maxi.RunToken(token, commands)`. For custom handlers use `maxi.New(token)` and `bot.Run()`.
- Both entry points handle Ctrl+C and SIGTERM. Existing context-based APIs remain available.

## [v0.13.0](https://github.com/nullphosphor/maxibot/compare/v0.12.0...v0.13.0)

- Added optional per-bot API pacing and bounded duplicate suppression for new messages and callbacks.
- Added offline group sessions, sender switching and authenticated webhook delivery to maxibottest.
- API requests now stop at redirects. Webhooks reject duplicate secret headers.
- Added a reproducible 100,000-event polling test with per-user ordering checks.

[Setup and results (Russian)](https://github.com/nullphosphor/maxibot/blob/v0.13.0/RELIABILITY.ru.md) · [Example test](https://github.com/nullphosphor/maxibot/blob/v0.13.0/examples/chat/main_test.go)

## [v0.12.0](https://github.com/nullphosphor/maxibot/compare/v0.11.0...v0.12.0)

- Added a Russian landing page, an English quick start, an [example directory](examples/) and guides for contributors and security reports.
- Added the [MIT License](LICENSE).
- Switched the rich example's help and file buttons to callbacks so clients escaping leading slashes can use them. The typed commands still work.

## [v0.11.0](https://github.com/nullphosphor/maxibot/tree/v0.11.0)

Added [maxibottest](maxibottest/) for offline conversations and Bot.Clone for reusing handlers with new settings.

## [v0.10.0](https://github.com/nullphosphor/maxibot/tree/v0.10.0)

Added bounded parallel polling, graceful shutdown, retry policies, dispatch hooks and group mention handling. Dispatch converts panics to ErrHandlerPanic.

## [v0.9.0](https://github.com/nullphosphor/maxibot/tree/v0.9.0)

Added KeyboardBuilder, ordered message filters and multi-step forms with validation.

## [v0.8.0](https://github.com/nullphosphor/maxibot/tree/v0.8.0)

Added Run, NewFromEnv, opt-in bundled CA support and transport diagnostics. Improved concurrent dialog dispatch. [Benchmark notes](RELEASE.ru.md).

## [v0.7.0](https://github.com/nullphosphor/maxibot/tree/v0.7.0)

Added polling checkpoints, Mini App validation, launch links, contact verification, upload targets and photo maps. Use keyed literals for User, Attachment, ChatIcon and MediaPayload.

## [v0.6.0](https://github.com/nullphosphor/maxibot/tree/v0.6.0)

Added typed attachment helpers, dynamic callback prefixes and message actions. Use keyed literals for Attachment and MessageBody.

## [v0.5.1](https://github.com/nullphosphor/maxibot/tree/v0.5.1)

Added a dedicated TLS client and upstream connection diagnostics.

## [v0.5.0](https://github.com/nullphosphor/maxibot/tree/v0.5.0)

Added message history, comments, scheduling, bot command menus and video metadata. Send and Reply on comment events now target the comment thread.

## [v0.4.0](https://github.com/nullphosphor/maxibot/tree/v0.4.0)

Added rich text, keyboards and media helpers. When editing, nil attachments preserve existing media. An explicit empty slice removes all attachments.

## [v0.3.0](https://github.com/nullphosphor/maxibot/tree/v0.3.0)

Added chat and membership management, permissions and chat context helpers.

## [v0.2.0](https://github.com/nullphosphor/maxibot/tree/v0.2.0)

Added conversations, Redis storage, filters and handler groups.

## [v0.1.0](https://github.com/nullphosphor/maxibot/tree/v0.1.0)

Initial release with polling, webhooks, commands, callbacks and media.
