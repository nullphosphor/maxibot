# Contributing

[Русский](CONTRIBUTING.ru.md)

We welcome issues and pull requests in English or Russian.

## Report a bug

[Open an issue](https://github.com/nullphosphor/maxibot/issues) with your maxibot version, `go version`, delivery method, a small reproduction and the expected and actual results. Remove tokens and user data. For vulnerabilities, follow the [security policy](SECURITY.md).

## Submit a change

1. Fork the repository and branch from `main`. Use Go 1.25 or later.
2. Cover the behavior with a regression test. Use [maxibottest](maxibottest/) for handlers and `httptest` or a custom `RoundTripper` for HTTP.
3. Document exported symbols and update affected [examples](examples/). Import maxibot as `maxi`.
4. Format your changes and run these checks from the repository root.

~~~sh
go mod verify
gofmt -l .
go vet ./...
go test -race ./...
~~~

The default tests run without a token. Set `MAXIBOT_TEST_REDIS` to a dedicated test instance for Redis checks. See the [guide](docs/guide.md#testing) for additional tests.

Describe the problem, how you tested the fix and any compatibility impact in your pull request. Contributions follow the [MIT license](LICENSE).
