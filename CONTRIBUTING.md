# Участие в maxibot

Начните с [примеров](examples/) или [справочника Bot API](API.md). Обсуждения и pull requests можно писать на русском или английском.

## Сообщить об ошибке

В [Issues](https://github.com/nullphosphor/maxibot/issues) укажите версию maxibot, вывод `go version`, тип доставки событий и минимальные шаги воспроизведения. Опишите ожидаемый и полученный результат. Для проблемы безопасности следуйте [SECURITY.md](SECURITY.md).

## Подготовить изменение

1. Создайте fork и ветку от main. Для сборки используйте Go 1.25 или новее.
2. Добавьте тест, который воспроизводит исходную проблему. Для команд, кнопок и форм используйте [maxibottest](maxibottest/). Для HTTP-клиента подойдут httptest или собственный RoundTripper.
3. Обновите пример и документацию, если изменилось поведение. В примерах импортируйте библиотеку с псевдонимом `maxi`. Дайте новым экспортируемым символам комментарии GoDoc.
4. Отформатируйте изменённые файлы и запустите проверки из корня репозитория.

~~~bash
go mod verify
gofmt -l .
go vet ./...
go test -race ./...
~~~

Для обычных тестов токен не нужен. Проверки Redis запускаются с MAXIBOT_TEST_REDIS на отдельном тестовом экземпляре. Для интеграционных проверок с настоящим MAX см. [руководство](README.ru.md#как-проверить-подключение). Не используйте данные реальных пользователей в тестовых примерах.

В PR опишите проблему, способ проверки и влияние на существующий код. Вклад в проект распространяется на условиях [MIT](LICENSE).

## English

Branch from main and open a focused pull request. Include a regression test, describe compatibility implications and run the checks above. Use the `maxi` import alias in examples. Never submit tokens or real user data. See [security reporting](SECURITY.md) for sensitive issues.
