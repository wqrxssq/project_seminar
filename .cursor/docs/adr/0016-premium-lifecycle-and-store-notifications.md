# 0016. Срок Premium и уведомления магазинов

- Статус: accepted
- Дата: 2026-12-25

## Контекст и проблема

FR-19 продаёт Premium помесячно. После R9.1 успешный чек включал бессрочный тариф: в `entitlements` не было `expires_at`. Продление и отзыв магазина должны доходить без повторной отправки чека с телефона: App Store Server Notifications V2 и Google Play RTDN. Gateway остаётся единственным публичным HTTP-краем (`docs/c4.md`). Локальный compose не имеет аккаунтов Apple и Google. Открытый webhook без проверки позволил бы любому выдать Premium.

Исследование 2026-12-25: ASSN V2 шлёт `{ "signedPayload": "<JWS>" }`, JWS ES256 с цепочкой `x5c` до Apple Root CA G3. RTDN — Pub/Sub push с `message.data` (base64) и OIDC JWT в `Authorization`. Официальные библиотеки Apple — не Go. Новую Go-библиотеку для JWS в этом пункте не берём.

## Рассмотренные варианты

1. Оставить бессрочный Premium и принимать только повторный чек с телефона.
2. Принимать уведомления на billing напрямую, минуя gateway.
3. Публичный webhook без проверки подписи или секрета.
4. Сразу проверять JWS Apple и OIDC Pub/Sub, требуя секреты стенда.
5. Gateway принимает уведомления (`security: []`), billing проверяет подлинность. В `STORE_ADAPTER=fake` оба магазина требуют `X-Store-Notify-Secret`. Live без секретов отвечает unavailable и не выдаёт тариф.

## Решение

Выбран вариант 5, потому что телефон не должен повторно слать чек, край остаётся gateway, а локальный стек работает без секретов Apple и Google.

- Premium действует один календарный месяц от выдачи или от текущего `expires_at` при продлении. День клампится к последнему дню месяца.
- Истечение, `EXPIRED` / `REFUND` / `REVOKE` и RTDN 12/13 возвращают `base`. Отмена автопродления доступ до `expires_at` не снимает.
- После истечения существующие квартиры остаются читаемыми; создание новой сверх текущего лимита — `apartment_limit`. `same_side` и история гаснут через действующий Premium.
- Идемпотентность — `(store, notification_id)`. Неизвестный чек — успех без выдачи тарифа.
- Fake разбирает JSON внутри `signedPayload` / Pub/Sub `data`. Live-адаптер без проверки JWS/OIDC тело не принимает (P1).
- Новых модулей нет.

### Последствия

- Хорошо: месячный срок совпадает с FR-19; продление и отзыв не требуют телефона; compose не нуждается в секретах магазинов; открытый POST не выдаёт Premium.
- Плохо: fake не проверяет настоящую подпись Apple/Google; live-проверка отложена до P1.

### Как проверяется

- Unit: месячный срок, истечение, продление, отзыв, отказ без секрета, live без секретов — unavailable.
- Integration: CHECK `expires_at`, повтор `notification_id` внутри транзакции.
- E2e: `expires_at` после покупки, уведомление без секрета — 401, продление, отзыв, debug expire, квартиры сверх лимита читаются.

## Источники

- https://developer.apple.com/documentation/appstoreservernotifications/signedpayload
- https://developer.apple.com/documentation/appstoreservernotifications/responsebodyv2
- https://developer.apple.com/documentation/appstoreservernotifications/responsebodyv2decodedpayload
- https://developer.android.com/google/play/billing/rtdn-reference
- https://docs.cloud.google.com/pubsub/docs/authenticate-push-subscriptions
