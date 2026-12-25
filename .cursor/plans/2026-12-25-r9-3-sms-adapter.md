# ExecPlan: боевой SMS-адаптер identity

- Ветка: `feat/identity-sms-adapter`
- Шаг roadmap: R9.3
- Статус: done
- Требования: вход по телефону и OTP (черновик канала в `docs/c4.md`, ADR 0011); публичный контракт код не отдаёт

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Identity умеет слать одноразовый код через боевой SMS-провайдер за портом `SMSSender`. Локальный compose по-прежнему ставит `SMS_ADAPTER=log`, поэтому e2e читает код из лога identity. Без ключа провайдера процесс с `SMS_ADAPTER=live` не стартует и на log не откатывается. Живой адаптер не пишет в лог код и полный номер телефона.

## Контекст

База: `feat/billing-premium-lifecycle` (`d13db0d`), открытый стек PR #55 → #56. Сейчас `identity.Run` принимает только `SMS_ADAPTER=log`. Адаптер `internal/identity/internal/adapters/sms/log.go` пишет `dev sms dispatched` с телефоном и кодом. Compose identity: `SMS_ADAPTER=log`. Порт уже есть в `app/ports.go`.

Продукт: телефон E.164, пример `+79991234567`. C4: `identity` → SMS. Платных SMS-аккаунтов в этой среде нет. P3 (живой SMS на стенде) не входит: ключи не регистрировать и настоящие SMS не слать.

Исследование 2026-12-25:

- Twilio SMS на +7: с 2023 без заранее зарегистрированного Sender ID доставка не идёт; новая регистрация для России на паузе. Для OTP в РФ/СНГ не подходит.
- SMS.ru: HTTP POST `https://sms.ru/sms/send`, `api_id`, `to`, `msg`, `json=1`. Документация обновлена 2026-12-05. Официального Go SDK нет; сторонние клиенты не обновлялись с 2021.
- SMSC.ru и SMS Aero тоже дают простой HTTP. У SMS Aero есть официальный Go SDK v2.1.0 и Mobile ID, но Mobile ID сменил бы контракт входа. Правило стека: простой HTTP POST — stdlib `net/http`.
- Новых модулей нет. Выбор провайдера — ADR 0017. ADR 0011 не переписывать.

Правила: слои `21-backend-architecture.mdc`, логи без персональных данных `20-backend-go.mdc`, тесты `22-backend-testing.mdc`. OpenAPI не менять, если контракт входа тот же.

Не входит: R9.4, P3, R9.1/R9.2, M8–M13, R10, H, merge, отметка `roadmap.md`. Секреты SMS в репозиторий не класть.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл на месте.
- [x] 2. Live-адаптер SMS.ru на `net/http`: POST, разбор JSON, таймаут, без лога кода и телефона. Unit с `httptest`: успех, ошибка провайдера, таймаут, пустой `api_id` без сети. Проверка: `go test ./internal/identity/internal/adapters/sms/...`.
- [x] 3. `identity.Run`: `SMS_ADAPTER=log|live`. Live без `SMSRU_API_ID` — ошибка старта. Compose остаётся `log`. Проверка: `go test ./internal/identity/...`, в `docker-compose.yml` по-прежнему `SMS_ADAPTER: "log"`.
- [x] 4. ADR 0017, `architecture.md`, `notes.md`, `backend/README.md`. Roadmap не отмечать. Проверка: файлы на месте, `SMS_ADAPTER=log` в compose.
- [x] 5. `make -C backend check-all`. Стек остановить. verifier — у оркестратора. Push и PR после PASS.

## Приёмка

- `SMS_ADAPTER=log` (compose и значение по умолчанию): код по-прежнему в логе `dev sms dispatched`.
- `SMS_ADAPTER=live` без `SMSRU_API_ID`: `Run` возвращает ошибку, log-адаптер не подставляется.
- Live шлёт POST на SMS.ru; unit не ходит в сеть провайдера.
- Ошибка и таймаут провайдера возвращаются вызывающему; в тексте ошибки и в логе live нет OTP и полного номера.
- Публичный OpenAPI входа не меняется.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-25 20:27 — ресёрч: порт и log уже есть; Twilio на +7 закрыт; SMS.ru — простой POST; compose должен остаться `log`.
- [x] 2026-12-25 — шаг 1: ExecPlan.
- [x] 2026-12-25 — шаг 2: live-адаптер SMS.ru и httptest.
- [x] 2026-12-25 — шаг 3: `SMS_ADAPTER=live` в `identity.Run`, compose остаётся `log`.
- [x] 2026-12-25 — шаг 4: ADR 0017 и документация.
- [x] 2026-12-25 — шаг 5: `make -C backend check-all` зелёный, e2e 161 passed, стек остановлен.

## Surprises & Discoveries

- 2026-12-25 — testifylint запрещает `require` внутри HTTP handler. В httptest форму разбираем без testify, ошибку отдаём 400.

## Decision Log

- 2026-12-25 — боевой провайдер SMS.ru, адаптер `SMS_ADAPTER=live`, клиент на stdlib `net/http`. Причина: номера +7, Twilio в 2026 не регистрирует Sender ID для России, API SMS.ru — один POST, официального Go SDK нет. SMS Aero SDK и Mobile ID не берём: новая библиотека не нужна, контракт входа не меняем. ADR 0017.
- 2026-12-25 — нет `SMSRU_API_ID` при `live` — отказ на старте, без отката на `log`. Иначе прод мог бы писать коды в лог.
- 2026-12-25 — compose и envDefault остаются `log`. P3 с ключами владельца не входит в R9.3.

## Outcomes & Retrospective

Сделано: live-адаптер SMS.ru за портом `SMSSender`, `SMS_ADAPTER=live` в `identity.Run`, отказ старта без `SMSRU_API_ID`, unit на httptest, compose остаётся `SMS_ADAPTER=log`. OpenAPI не менялся. P3 с ключами владельца не входил. Roadmap не отмечен до merge.
