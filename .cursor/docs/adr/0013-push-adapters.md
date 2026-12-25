# 0013. Доставка пушей: fake, APNs HTTP/2, FCM Admin SDK

- Статус: accepted (collapse id superseded by 0014)
- Дата: 2026-12-24

## Контекст и проблема

C4: `notification` шлёт пуш в APNs или FCM. Платных аккаунтов Apple и Google в этой среде нет. Локальный стек уже ставит SMS за портом (`SMS_ADAPTER=log`) и магазин за портом (`STORE_ADAPTER=fake`). Нужны боевые адаптеры, которые без секретов не ходят в сеть, и наблюдаемая заглушка для e2e. Сырой push-токен в лог писать нельзя.

## Рассмотренные варианты

1. `github.com/sideshow/apns2` — последний релиз v0.25.0 (2024-10-25), за 12 месяцев до 2026-12 нет коммитов.
2. Свежие форки `apns2` (в том числе beta 2026) — мало пользователей, нет зрелой поддержки.
3. APNs HTTP/2 на `net/http` и JWT ES256 через уже принятый `golang-jwt/jwt/v5`.
4. FCM legacy HTTP — снят Google.
5. Официальный `firebase.google.com/go/v4` messaging, релиз v4.23.0 (2026-11-11), HTTP v1.
6. Писать свой FCM HTTP v1 клиент — велосипед рядом с официальным SDK.

## Решение

Выбраны варианты 3, 5 и порт с fake-адаптером.

- Порт `PushSender`. Compose: `PUSH_ADAPTER=fake`. Fake пишет JSON `dev push dispatched` с `user_id`, `task_id`, `type`, `collapse_id`, `platform` и не пишет токен. Дополнительно `GET /debug/deliveries` при `NOTIFICATION_STUB_DEBUG`.
- Боевой режим `PUSH_ADAPTER=live`: iOS → APNs, Android → FCM. Пустой ключ APNs или пустой JSON сервисного аккаунта FCM — адаптер не создаёт HTTP-клиент провайдера и возвращает ошибку без сетевого вызова.
- Collapse id совпадает с ключом доставки (пользователь, задача, локальный день, тип).
- Новые модули: `firebase.google.com/go/v4` v4.23.0. APNs новой библиотеки не добавляет.

### Последствия

- Хорошо: e2e видит доставку без телефона; прод не стучится в Apple/Google без секретов; FCM остаётся на официальном SDK.
- Плохо: APNs-клиент свой, его нужно держать рядом с HTTP/2 Apple; Firebase тянет транзитивные модули Google.

### Как проверяется

- Unit: fake не требует секретов; live без секретов не ходит в сеть; выключенный тип не вызывает sender.
- E2e: после debug today в логах notification есть `dev push dispatched` без `push_token`.
- `make arch`: vendors `firebase` и `jwt` у adapters notification.

## Источники

- `docs/c4.md` notification → APNs, FCM
- ADR 0005, ADR 0011 (SMS за портом)
- https://firebase.google.com/support/release-notes/admin/go
- https://github.com/sideshow/apns2/releases/tag/v0.25.0
- `go list -m -versions firebase.google.com/go/v4` → v4.23.0
