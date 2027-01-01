# Безопасность

## Сообщить о проблеме

Проверьте раздел [Security](https://github.com/nullphosphor/maxibot/security). Если доступна кнопка Report a vulnerability, воспользуйтесь ей. Если приватная отправка недоступна, создайте [Issue](https://github.com/nullphosphor/maxibot/issues/new) с просьбой предоставить закрытый канал связи. В публичном сообщении достаточно заголовка «Запрос закрытого канала связи».

Не публикуйте детали уязвимости, рабочие токены, секреты Webhook, строки подключения Redis, подписанные URL или данные пользователей. В закрытом сообщении укажите версии Go и maxibot, затронутый компонент и возможные последствия.

## Запуск бота

- Передавайте MAX_BOT_TOKEN через окружение или менеджер секретов. Если токен попал в открытый доступ, замените его на платформе MAX.
- Не отключайте проверку сертификатов. Для дополнительного доверия к корневому сертификату MAX используйте [настройки клиента](README.ru.md#диагностика-сети-и-tls).
- Для Webhook используйте HTTPS и отдельный секрет. Проверяйте права пользователя перед действиями с участниками и сообщениями.
- Проверяйте подпись и возраст данных Mini Apps на сервере. Для одноразовых операций предусмотрите защиту от повторной обработки.

## English

Use GitHub's private vulnerability reporting on the [Security tab](https://github.com/nullphosphor/maxibot/security) if available. Otherwise open an issue requesting a private contact channel without any details. Do not disclose vulnerability details, credentials, signed URLs or personal information in public issues or pull requests.
