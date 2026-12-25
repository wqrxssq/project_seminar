# 0014. Collapse id провайдера короче ключа доставки

- Статус: accepted
- Дата: 2026-12-25
- Заменяет решение collapse id в 0013

## Контекст и проблема

C4 просит слать пуш с ключом доставки как collapse id. Ключ `(user UUID, task UUID, local due day, type)` занимает 93–103 байта. APNs отвергает `apns-collapse-id` длиннее 64 байт (`BadCollapseId`). FCM на notification-сообщениях игнорирует `collapse_key` и одновременно хранит не больше четырёх collapse key на устройство: уникальный ключ на задачу может вытеснить другие пуши того же дня.

## Рассмотренные варианты

1. Слать сырой ключ доставки — APNs отвечает 400, живая iOS-доставка не работает.
2. Обрезать ключ до 64 байт — разные задачи могут совпасть.
3. SHA-256 hex ключа доставки: ровно 64 байта, стабилен для того же ключа.
4. Уникальный FCM `collapse_key` на задачу — упирается в лимит четырёх ключей.
5. Не ставить FCM `collapse_key`; повтор той же доставки держит UNIQUE Postgres и Android `tag`.

## Решение

Выбраны варианты 3 и 5.

- Уникальный ключ доставки в Postgres остаётся `(user_id, task_id, local_due_day, type)`.
- Провайдеру уходит SHA-256 hex этого ключа. APNs получает его как `apns-collapse-id`.
- FCM не ставит `collapse_key`. Notification `tag` равен тому же хешу: повтор той же доставки заменяет уведомление в шторке.
- Второй пользовательский пуш не создаётся, потому что `InsertDelivery` на повторном `task.due` не проходит уникальный ключ.

### Последствия

- Хорошо: APNs принимает collapse id; несколько задач в один день не делят четыре FCM-ключа; повтор не плодит строку доставки.
- Плохо: по collapse id нельзя прочитать user/task без своей таблицы; FCM offline может схлопнуть notification-сообщения по правилам провайдера.

### Как проверяется

- Unit: сырой ключ длиннее 64 байт; `CollapseID` ≤ 64 и стабилен; FCM-сообщение без `collapse_key` и с `tag`.
- Повтор `task.due` не вызывает sender второй раз.

## Источники

- ADR 0013
- https://developer.apple.com/documentation/usernotifications/sending-notification-requests-to-apns
- https://firebase.google.com/docs/cloud-messaging/customize-messages/collapsible-message-types
