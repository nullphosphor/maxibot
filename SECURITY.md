# Security

[Русский](SECURITY.ru.md)

## Report a vulnerability

Open the [Security tab](https://github.com/nullphosphor/maxibot/security) and select **Report a vulnerability** if available. Otherwise, [open an issue](https://github.com/nullphosphor/maxibot/issues/new) asking for a private contact channel. Keep the public request free of technical details.

In private, include your Go and maxibot versions, the affected component, the impact and steps to reproduce with dummy data. Never post credentials, webhook secrets, Redis URLs, signed links or personal data in issues or pull requests.

## Run a bot safely

- Store `MAX_BOT_TOKEN` in the environment or a secret manager. Rotate exposed tokens on the MAX platform.
- Keep certificate verification enabled. See the [TLS guide](docs/guide.md#tls-certificates) for custom trust settings.
- Use HTTPS and a separate webhook secret. Check permissions before acting on a chat or its members.
- Verify Mini App signatures and data freshness on the server. Protect one-time actions against replay.
