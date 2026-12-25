# ExecPlan: жизнь Premium — срок, продление, отзыв, уведомления магазинов

- Ветка: `feat/billing-premium-lifecycle`
- Шаг roadmap: R9.2
- Статус: done
- Требования: FR-19, FR-18, FR-5, FR-16, NFR-8, NFR-11; US-18, US-20

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Успешная покупка Premium действует один календарный месяц, а не бессрочно. Продление магазина сдвигает `expires_at` вперёд. Отзыв, возврат или истечение срока возвращают тариф `base`: лимит квартир 1, `same_side` и история снова требуют Premium. App Store Server Notifications V2 и Google Play RTDN доходят до billing без повторной отправки чека с телефона. Локальный compose остаётся на `STORE_ADAPTER=fake` без секретов Apple и Google.

## Контекст

База: `feat/membership-invite-link` (`73c861d`), PR #55. Сейчас `entitlements` хранит `user_id`, `plan`, `updated_at`. Успешный чек `ok:…` включает вечный Premium. `GET /v1/me/entitlement` отдаёт `plan` и `apartment_limit`. Уведомлений магазина нет.

Домен — `billing` (`docs/c4.md`). Gateway — единственный публичный HTTP-край. Billing говорит gRPC. Чужой код сервиса не импортировать. Снаружи billing в C4 названы App Store и Google Play: это исходящая проверка чека и входящие уведомления; входящий HTTP всё равно принимает gateway.

Продукт: Premium продаётся помесячно (PRD WHAT-12, SRS FR-19, цена 199–499 ₽ в месяц). Документы молчат, что делать с квартирами сверх лимита после истечения: существующие остаются читаемыми, создание новой сверх текущего лимита — `403` `apartment_limit`. Совместный доступ и история гаснут, потому что `HasPremium` смотрит действующий тариф.

Исследование 2026:

- Apple ASSN V2: `POST` с `{ "signedPayload": "<JWS>" }`. JWS ES256, цепочка `x5c` до Apple Root CA G3. Типы: `SUBSCRIBED` / `DID_RENEW` продлевают; `EXPIRED` / `GRACE_PERIOD_EXPIRED` / `REFUND` / `REVOKE` снимают доступ. Отмена (`DID_CHANGE_RENEWAL_STATUS`) доступ до `expiresDate` не снимает. Ответ 200–206; иначе Apple повторяет.
- Google Play RTDN: Pub/Sub push `{ message: { data: base64(DeveloperNotification), messageId } }`. Уведомление — сигнал: полное состояние даёт `purchases.subscriptionsv2.get`. Типы 1/2/4/7 продлевают или подтверждают; 12 revoked и 13 expired снимают; 3 canceled оставляет доступ до expiry. Push без OIDC JWT может подделать кто угодно.
- Официальные библиотеки Apple — Node/Python/Java/Swift, не Go. Сторонние Go-порты молодые. Новую библиотеку в этом пункте не берём: fake разбирает JSON, live без секретов не ходит в сеть (как текущие адаптеры чека). Проверка JWS/OIDC — P1.

Правила: contract-first `24-api-contract.mdc`, слои `21-backend-architecture.mdc`, данные `23-backend-data.mdc`, тесты `22-backend-testing.mdc`. Generated руками не править.

Не входит: R9.3, R9.4, M8–M13, M17 paywall, R10, P1 live на стенде, H, merge, отметка `roadmap.md`. R9.1 не переделывать.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл на месте.
- [x] 2. Миграция `000003_premium_lifecycle`: `expires_at`, таблица обработанных уведомлений. sqlc. Проверка: `make -C backend generate`, схема читается.
- [x] 3. Домен: месячный срок, действующий Premium только пока `expires_at` в будущем. Unit. Проверка: `go test ./internal/billing/internal/domain/...`.
- [x] 4. Use cases: покупка ставит срок, чтение гасит истёкший Premium, продление и отзыв по уведомлению, идемпотентность `notification_id`. Unit. Проверка: `go test ./internal/billing/internal/app/...`.
- [x] 5. Порт уведомлений: fake (секрет + JSON), live без секретов — unavailable. Postgres, gRPC, debug expire. Unit + integration. Проверка: `go test ./internal/billing/...`, `make -C backend test-integration`.
- [x] 6. OpenAPI: `expires_at` у `Entitlement`; публичные `POST /v1/billing/notifications/app-store` и `.../google-play`. Gateway без bearer, billing проверяет секрет. `pnpm -C mobile gen:api`. Проверка: `make -C backend check`, `pnpm -C mobile check`.
- [x] 7. E2e: срок после покупки, продление, отзыв, истечение (debug), отказ без секрета, квартиры сверх лимита читаются, новая не создаётся, `same_side` и история после истечения — `premium_required`. `IMPLEMENTED` + новые operationId. Проверка: `make -C backend up migrate ping e2e`.
- [x] 8. Документация: ADR 0016, `architecture.md`, `notes.md`, `24-api-contract.mdc`, `backend/README.md`. Roadmap не отмечать.
- [x] 9. `make -C backend check-all`, `pnpm -C mobile check`, `pnpm -C mobile doctor:expo`. Стек остановить. verifier — у оркестратора. Push и PR после PASS.

## Приёмка

- После `POST /v1/billing/purchases` с `ok:…`: `plan=premium`, `apartment_limit=5`, `expires_at` примерно через календарный месяц.
- Уведомление продления с тем же чеком и верным `X-Store-Notify-Secret` сдвигает `expires_at`. Без секрета или с чужим — `401`, тариф не меняется.
- Уведомление отзыва или `POST billing:18082/debug/entitlements/expire` → `plan=base`, лимит 1. Существующие квартиры в списке остаются. Новая сверх лимита — `403` `apartment_limit`. `same_side` и история — `403` `premium_required`.
- Повтор того же `notification_id` — успех без второго сдвига срока.
- `STORE_ADAPTER=fake` в compose. Секреты Apple/Google не нужны.
- `make -C backend check-all` зелёный. Generated mobile совпадает с OpenAPI.

## Progress

- [x] 2026-12-25 19:56 — ресёрч: billing без срока, ASSN V2 и RTDN 2026, gateway — единственный край, fake-чек `ok:…`, debug expire как у membership.
- [x] 2026-12-25 — шаг 1: ExecPlan.
- [x] 2026-12-25 — шаг 2: миграция `000003`, sqlc.
- [x] 2026-12-25 — шаг 3: домен, календарный месяц с клампом дня.
- [x] 2026-12-25 — шаг 4: покупка, истечение, продление, отзыв.
- [x] 2026-12-25 — шаг 5: fake/live уведомления, gRPC, debug expire.
- [x] 2026-12-25 — шаг 6: OpenAPI, gateway, generated mobile. `make -C backend check` и `pnpm -C mobile check` зелёные.
- [x] 2026-12-25 — шаг 7: e2e lifecycle, 161 passed.
- [x] 2026-12-25 — шаг 8: ADR 0016 и документация.
- [x] 2026-12-25 — шаг 9: check-all, mobile check, doctor:expo.

## Surprises & Discoveries

- 2026-12-25 — oapi-codegen не отвергает тело без обязательного `signedPayload`. Gateway сам отвечает 400, если `signedPayload` или `message.data`/`messageId` пустые.
- 2026-12-25 — `time.AddDate(0, 1, 0)` на 31 января даёт 3 марта. `NextExpiry` клампит день к последнему дню следующего месяца.
- 2026-12-25 — повтор `notification_id` внутри `WithinTx` через unique violation давал 500: транзакция уже aborted, commit становился rollback. `INSERT … ON CONFLICT DO NOTHING` оставляет транзакцию живой.

## Decision Log

- 2026-12-25 — срок Premium — один календарный месяц от момента выдачи или от текущего `expires_at` при продлении; день клампится к последнему дню месяца. Причина: FR-19 и PRD говорят «в месяц»; в fake магазин дату окончания не присылает. `time.AddDate(0, 1, 0)` на 31 января даёт 3 марта.
- 2026-12-25 — после истечения существующие квартиры остаются читаемыми, создание новой сверх текущего лимита — `apartment_limit`. Причина: SRS/TC-22 описывают отказ в сохранении новой квартиры, не удаление и не сокрытие уже сохранённых. Совместный доступ и история гаснут через `HasPremium`.
- 2026-12-25 — уведомления принимает gateway (`security: []`), проверяет billing. В fake оба магазина требуют общий секрет `X-Store-Notify-Secret` (`STORE_NOTIFY_SECRET`). Live без проверки JWS Apple и OIDC Pub/Sub не принимает тело: без секретов адаптер отвечает unavailable. Не оставляем открытый endpoint, которым можно выдать Premium. ADR 0016.
- 2026-12-25 — новую Go-библиотеку для JWS не добавляем: официального Apple SDK на Go нет, сторонние порты 2026 незрелые. P1 закроет live-проверку.
- 2026-12-25 — отмена подписки (`DID_CHANGE_RENEWAL_STATUS`, RTDN type 3) доступ до `expires_at` не снимает. Снимают expiry, refund, revoke, expire.
- 2026-12-25 — неизвестный чек в уведомлении — 204 без выдачи Premium: магазин не должен ретраить вечно, а выдать тариф некому.
- 2026-12-25 — e2e состаривает entitlement через `BILLING_STUB_DEBUG` `POST /debug/entitlements/expire`, как membership expire invite.

## Outcomes & Retrospective

Premium живёт один календарный месяц. Продление и отзыв приходят уведомлениями магазина через gateway; fake требует `X-Store-Notify-Secret`. Истечение возвращает базу, уже созданные квартиры остаются читаемыми. Live JWS/OIDC отложен до P1. `roadmap.md` не отмечался. Push и PR — после verifier PASS у оркестратора.
