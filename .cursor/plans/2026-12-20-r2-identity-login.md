# ExecPlan: вход по телефону, сессии, refresh, устройства

- Ветка: `feat/identity-login-code`
- Шаг roadmap: R2
- Статус: done
- Требования: `docs/c4.md` (identity: User, Session, Device; SMS; access JWT 15 мин), `backend/api/openapi.yaml` (тег `auth`), SRS §2.3 и §3.3 (канал регистрации вне SRS; черновик c4/openapi — телефон и одноразовый код)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Пользователь запрашивает одноразовый код на телефон E.164, меняет телефон и код на пару access/refresh, обновляет access по refresh и завершает текущую сессию. Авторизованный клиент регистрирует push-токен устройства. В локальном стеке код не уходит в SMS: его пишет только log-адаптер. Gateway перестаёт отвечать `501` на пять операций тега `auth`.

## Контекст

R1 в `master` (`887a014`): gateway проверяет access JWT сам, identity выпускает stub JWT по gRPC `IssueAccessToken`, auth HTTP отвечает `501`. У identity есть `identity-db` и `DATABASE_URL` в compose, но процесс к Postgres не подключается. Миграция только `000001_init` (`app_meta`). Gateway ходит по gRPC только в content. E2e подписывает stub JWT тем же draft private key. `test_auth.py` ждёт `501` на `POST /v1/auth/codes`. Schemathesis `IMPLEMENTED = {"content": "api-gateway"}`.

Источники: `docs/c4.md`, `docs/SRS.md`, `backend/api/openapi.yaml`, ADR 0001, 0005, 0008. Правила: `20-backend-go.mdc` (не логировать телефон, токены, коды), `23-backend-data.mdc`, `24-api-contract.mdc`.

Не входит: M2 (UI входа), R3 membership, notification, настоящий SMS-провайдер, событие `device.changed`.

Раскладка после шага:

```
backend/migrations/identity/000002_login.up.sql     users, sign_in_codes, sessions, devices
backend/internal/identity/internal/domain/          Phone, OTP, Session, Device, ErrXxx
backend/internal/identity/internal/app/             RequestSignInCode, CreateSession, RefreshSession, RevokeSession, PutDevice
backend/internal/identity/internal/adapters/sms/    log-адаптер
backend/internal/identity/internal/adapters/postgres/
backend/proto/identity/v1/identity.proto            RPC логина рядом с IssueAccessToken
backend/internal/gateway/internal/adapters/identitygrpc/
backend/internal/gateway/internal/adapters/httpapi/auth операции
```

Публичные HTTP: `POST /v1/auth/codes`, `POST /v1/auth/sessions`, `POST /v1/auth/sessions/refresh`. Bearer нужен для `DELETE /v1/auth/sessions/current` и `PUT /v1/me/devices`.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan и ADR 0011 (сессии, refresh, OTP, log SMS). Проверка: файлы на месте, `make -C backend check`.
- [x] 2. Миграция `000002_login`, блок sqlc identity, `make generate`. Проверка: `make -C backend check`.
- [x] 3. Domain: телефон E.164, формат кода, платформа устройства. Unit. Проверка: `go test ./internal/identity/internal/domain`.
- [x] 4. Use case запроса кода: hash, TTL, cooldown, порт SMS, log-адаптер. Unit с fake. Проверка: `go test ./internal/identity/...`.
- [x] 5. Use case обмена кода на сессию: создание пользователя, JWT с `sid`, refresh hash. Unit. Проверка: `go test ./internal/identity/...`.
- [x] 6. Refresh с ротацией, logout текущей сессии, upsert устройства. Unit. Проверка: `go test ./internal/identity/...`.
- [x] 7. Postgres-репозиторий и integration-тесты (`pgtest`, ограничения схемы). Проверка: `make -C backend test-integration`.
- [x] 8. Proto RPC, grpcserver, composition root identity (Postgres, pepper, SMS log). Проверка: `make -C backend check`.
- [x] 9. Access JWT несёт `sid`. Stub `IssueAccessToken` без сессии остаётся для изолированных тестов. Проверка: `go test ./internal/platform/accesstoken`.
- [x] 10. Gateway: `IDENTITY_GRPC_ADDR`, клиент identity, пять HTTP-операций, `x-implemented`. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 11. Compose: gateway зависит от identity, `OTP_PEPPER`, `SMS_ADAPTER=log`. Проверка: стек поднимается.
- [x] 12. E2e: логин по коду из логов identity, refresh, logout, device, сторис с продуктовым токеном; `test_auth.py`; schemathesis `auth`. Проверка: `make -C backend up migrate ping e2e`.
- [x] 13. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 14. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.
- [x] 15. Гонки входа после verifier FAIL: один OTP — одна сессия, проигранный refresh — 401, CHECK попыток и unique phone не дают 500. Проверка: concurrent integration + e2e, `make -C backend check-all`.

## Приёмка

- `POST /v1/auth/codes` `{"phone":"+79991234567"}` без токена → `202`.
- Тот же вызов с `"phone":"8999"` → `400` `bad_request`.
- Код из лога identity + `POST /v1/auth/sessions` с `Idempotency-Key` → `200` `{access_token, refresh_token, expires_in:900}`.
- Неверный код → `401` `unauthorized`.
- `GET /v1/stories` с access из логина → `200`.
- `POST /v1/auth/sessions/refresh` → новая пара; старый refresh → `401`.
- `DELETE /v1/auth/sessions/current` → `204`; refresh этой сессии → `401`.
- `PUT /v1/me/devices` с bearer → `204`.
- `GET /v1/apartments` с токеном по-прежнему `501`.
- `make -C backend check-all` зелёный.
- 8 параллельных `POST /v1/auth/sessions` с одним телефоном и кодом: ровно один `200`, остальные `401`, в базе одна сессия.
- 8 параллельных `POST /v1/auth/sessions/refresh` с одним refresh: один `200`, остальные `401`, без `500`.
- 8 параллельных неверных кодов: все `401`, без `500`.

## Progress

- [x] 2026-12-20 15:40 — ресёрч: R1 в master, auth HTTP 501, identity без Postgres в процессе, OTP-параметры сверены с OWASP/NIST 2025–2026.
- [x] 2026-12-20 15:45 — шаг 1: план и ADR 0011.
- [x] 2026-12-20 15:50 — шаг 2: миграция `000002_login`, sqlc identity, `make check` зелёный.
- [x] 2026-12-20 15:55 — шаг 3: domain Phone, OTP, platform, unit зелёные.
- [x] 2026-12-20 16:05 — шаг 4: запрос кода, HMAC, log SMS, unit зелёные.
- [x] 2026-12-20 16:15 — шаг 5: обмен кода на сессию, unit зелёные.
- [x] 2026-12-20 16:25 — шаг 6: refresh, logout, device, unit зелёные.
- [x] 2026-12-20 16:35 — шаг 7: postgres repository, integration зелёные.
- [x] 2026-12-20 16:45 — шаг 8: proto RPC, grpcserver, identity Run с Postgres.
- [x] 2026-12-20 16:50 — шаг 9: access JWT несёт `sid`, ParseSession.
- [x] 2026-12-20 17:05 — шаг 10–11: gateway вызывает identity, compose, `x-implemented`.
- [x] 2026-12-20 18:10 — шаг 12: e2e логин по логу, schemathesis `auth`, 49 passed.
- [x] 2026-12-20 18:20 — шаг 13: architecture, notes, README, правило контракта.
- [x] 2026-12-20 18:35 — шаг 14: `check-all` зелёный, e2e 49 passed, стек остановлен.
- [x] 2026-12-20 15:58 — verifier FAIL: concurrent login выдавал несколько сессий, concurrent refresh давал 500. Шаг 15: lock/consume/rotate, тесты гонок.
- [x] 2026-12-20 16:00 — шаг 15: `check`, `test-integration`, `check-all` зелёные, e2e 52 passed, стек остановлен.
- [x] 2026-12-20 16:10 — verifier PASS после гонок. PR #16 открыт: https://github.com/wqrxssq/project_seminar/pull/16. Merge нет, roadmap не отмечен.
- [x] 2026-12-20 — PR #16 влит в master (`4d97dcc` вместе с wrap-up #17). Roadmap R2 отмечается в wrap-up R3.

## Surprises & Discoveries

- `TxManager` откатывает транзакцию, если use case возвращает доменный отказ. Без коммита неверных попыток и revoke при reuse e2e refresh после reuse оставался 200. Unit с `nopTx` это не ловил.
- Schemathesis считает schema-valid любой string phone и пустой `push_token`, а 400 на такой ввод — отказ позитивных данных. В контракт добавлены E.164 pattern и `minLength: 1`. Повтор сгенерированного `Idempotency-Key` давал 422; тест подставляет новый UUID.
- Refresh без тела отвечает 400 bind; в спецификации refresh не было `400`.
- `ConsumeSignInCode` был `:execrows`, но репозиторий отбрасывал число строк. Параллельный обмен одного OTP выдавал несколько refresh. На живом стеке 8 запросов дали 8×200.
- `RotateSessionRefresh` на 0 строк возвращал `app.ErrNotFound`, use case оборачивал это как internal, grpcserver отвечал Internal, gateway — 500. В логе identity: `rotate refresh: not found`.
- Параллельный refresh текущего токена после чужой ротации выглядит как reuse: сервер не отличает опоздавший дубль от повтора старого токена. Последовательный reuse по-прежнему отзывает сессию; concurrent-тест требует один успех и остальные 401, без 500.

## Decision Log

- 2026-12-20 — OTP: 6 цифр, TTL 5 минут, 5 неверных попыток на код, повторная отправка не раньше 60 с и не чаще 5 раз за 15 минут на номер. При resend выпускается новый код, старый больше не принимается. Счётчик попыток на новый код начинается заново: иначе чужие ошибки запирают владельца номера. NIST «не сбрасывать счётчик при resend» закрываем лимитом отправок и cooldown. Источники: OWASP MFA Cheat Sheet, NIST SP 800-63B-4 (≥6 цифр, OOB ≤10 мин).
- 2026-12-20 — телефон только E.164 (`+[1-9]` и 8–15 цифр всего в номере без плюса — фактически `^\+[1-9]\d{7,14}$`). Иное → 400. Пример openapi: `+79991234567`.
- 2026-12-20 — код хранится как HMAC-SHA256 с `OTP_PEPPER`, не plaintext. Refresh — 32 байта CSPRNG, в базе только SHA-256. Access JWT по-прежнему EdDSA 15 мин; в продуктовый токен добавляется claim `sid` (id сессии), чтобы logout знал текущую сессию. Gateway по-прежнему не зовёт identity на проверку JWT.
- 2026-12-20 — refresh ротируется при каждом обновлении. Повтор уже ротированного refresh отзывает сессию. Срок refresh — 30 суток. Logout (`DELETE /v1/auth/sessions/current`) отзывает только сессию из `sid` текущего access. Access после logout живёт до `exp`: gateway identity не вызывает (c4).
- 2026-12-20 — SMS за портом `SMSSender`. Пока нет провайдера, `SMS_ADAPTER=log` (значение по умолчанию). Log-адаптер — единственное место, где код пишется в лог, вместе с телефоном, сообщение `dev sms dispatched`. E2e читает `docker compose -p kvartirnik logs identity`. Публичного HTTP, который отдаёт код, нет. Use case код не логирует.
- 2026-12-20 — устройство: одна строка на `(user_id, platform)`, PUT обновляет `push_token`. `device.changed` не публикуем: notification в R2 нет, c4 допускает чтение токенов в момент отправки.
- 2026-12-20 — новых библиотек нет: `crypto/rand`, `crypto/hmac`, `crypto/sha256`, pgx, sqlc, grpc, jwt/v5. Телефон проверяет regexp в domain, без phonenumbers.
- 2026-12-20 — `IssueAccessToken` остаётся stub RPC без записи пользователя: изолированные тесты JWT. Продуктовый вход — новые RPC. Gateway stub не вызывает.
- 2026-12-20 — пользователь создаётся при первом успешном вводе кода, не при запросе кода. Телефон — идентичность.
- 2026-12-20 — неверный, просроченный и уже использованный код, исчерпанные попытки, битый refresh → 401 `unauthorized` (как в openapi). Кулдаун и лимит отправок на `POST /v1/auth/codes` всё равно 202: спецификация не даёт 429, повтор не должен отличаться снаружи.
- 2026-12-20 — отказ входа, который пишет в базу (попытки, lock, revoke reuse), коммитит транзакцию: иначе `TxManager` откатывает защиту. Наружу по-прежнему 401.
- 2026-12-20 — OpenAPI: `Phone` с pattern E.164, `push_token` minLength 1, у refresh документирован 400. Иначе schemathesis шлёт schema-valid мусор и ждёт не-400.
- 2026-12-20 — обмен кода сериализуется `SELECT … FOR UPDATE` по `sign_in_codes` внутри login-транзакции. `ConsumeSignInCode` с 0 строк — отказ входа, сессия не пишется. `InsertUser` при конфликте телефона возвращает существующего пользователя. Инкремент попыток только при `attempts < 5`, чтобы CHECK не превращал шестую ошибку в 500.
- 2026-12-20 — проигранная ротация refresh (0 строк / `ErrNotFound`) — `domain.ErrRefreshRejected` и HTTP 401. Reuse detection не снимаем: предъявление уже ротированного refresh отзывает сессию.

## Outcomes & Retrospective

Сделано: телефонный OTP за портом SMS, в локальном стеке код пишет только log-адаптер. Identity хранит hashed OTP и refresh в Postgres. Первый успешный вход создаёт пользователя. Access JWT 15 мин с `sid`, refresh ротируется, reuse отзывает сессию, logout закрывает текущую сессию, PUT устройства пишет push-токен. Gateway вызывает identity по gRPC и больше не отвечает 501 на тег `auth`. E2e логинится кодом из логов identity; schemathesis включает `auth`. ADR 0011.

После verifier FAIL закрыты гонки: один OTP выдаёт одну сессию, проигранный refresh — 401, параллельные неверные коды и первый InsertUser не дают 500. Concurrent integration и e2e покрывают эти случаи.

Не входит: M2 UI, R3 membership, notification, настоящий SMS-провайдер, событие `device.changed`. После logout access живёт до `exp` (c4: gateway не зовёт identity). Параллельный refresh одного токена может отозвать сессию: опоздавший дубль для сервера неотличим от reuse. PR #16 влит: https://github.com/wqrxssq/project_seminar/pull/16.
