# ExecPlan: профиль не-dev, отказ от draft-секретов

- Ветка: `feat/platform-prod-profile`
- Шаг roadmap: R9.4
- Статус: done
- Требования: R9.4 roadmap; локальный compose и e2e остаются на draft-секретах и `*_STUB_DEBUG`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Появляется профиль `APP_ENV=production`: процесс не стартует, если включён любой `*_STUB_DEBUG` или если JWT-ключи, пароль Postgres в `DATABASE_URL`, `OTP_PEPPER` либо ключи S3 совпадают с известными draft-значениями из compose. Локальный стек по умолчанию остаётся `local`: `make up migrate ping e2e` продолжает работать с draft-секретами и stub debug. Настоящие прод-секреты в репозиторий не кладутся; для стенда документируются нужные переменные. Kubernetes (H5) не входит.

## Контекст

База: `feat/identity-sms-adapter` (`c378098`), открытый стек PR #55 → #56 → #58. Compose сейчас:

- JWT draft PEM в `docker-compose.yml` (`JWT_PRIVATE_KEY` у identity, `JWT_PUBLIC_KEY` у gateway);
- `OTP_PEPPER=identity-otp-draft`;
- пароли Postgres `*-draft`, они же в `DATABASE_URL`;
- S3/RustFS: `kvartirnik` / `kvartirnik-draft`;
- `BILLING_STUB_DEBUG`, `MEMBERSHIP_STUB_DEBUG`, `CALENDAR_STUB_DEBUG`, `NOTIFICATION_STUB_DEBUG` = true;
- `SMS_ADAPTER=log`, `STORE_ADAPTER=fake`, `PUSH_ADAPTER=fake`.

Все 13 бинарников входят через `platform/process.Main`. Конфиг читается `caarlos0/env` в корне сервиса. Общая проверка секретов принадлежит `platform`: сервисы друг друга не импортируют.

Исследование 2026-12-25: для Go принято читать режим из `APP_ENV`, неизвестное значение отвергать, в production собирать все нарушения старта сразу и не печатать сами секреты. Новая библиотека не нужна: проверка — stdlib плюс уже существующий `platform/accesstoken`.

Правила: `20-backend-go.mdc`, `21-backend-architecture.mdc`, `22-backend-testing.mdc`, `50-docs-plans.mdc`.

Не входит: R9.1–R9.3, R10, M8–M13, P (живые адаптеры на стенде), H5, Dependabot, merge, отметка `roadmap.md`. `SMS_ADAPTER=log` / fake store / fake push в production этим пунктом не запрещаются: это P1–P3.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл на месте.
- [x] 2. `platform/profile`: `APP_ENV`, отказ production от draft-секретов и `*_STUB_DEBUG`. Unit: draft отвергается в production, те же значения принимаются в local/dev, stub debug true отвергается в production. Проверка: `go test ./internal/platform/profile/...`.
- [x] 3. `process.Main` и каждый `Run` вызывают проверку до работы с БД и ключами. Compose явно ставит `APP_ENV=local` и оставляет draft-секреты и stub debug. Проверка: `go test ./internal/platform/process/... ./internal/platform/profile/...`, в compose нет `APP_ENV=production`.
- [x] 4. ADR 0018, `architecture.md`, `notes.md`, `backend/README.md` (переменные стенда). Roadmap не отмечать. Проверка: файлы на месте, compose по-прежнему draft.
- [x] 5. `make -C backend check-all`. Стек остановить. verifier — у оркестратора. Push и PR после PASS.

## Приёмка

- Пустой или отсутствующий `APP_ENV` и `APP_ENV=local|dev`: draft JWT, пароли `*-draft`, `OTP_PEPPER=identity-otp-draft`, ключи S3 compose и `*_STUB_DEBUG=true` допустимы.
- `APP_ENV=production`: процесс возвращает ошибку старта, если любой `*_STUB_DEBUG` истинен или секрет — известное draft-значение. В тексте ошибки имя переменной, не значение секрета.
- Неизвестный `APP_ENV` — отказ старта.
- Локальный compose: `APP_ENV=local`, draft-секреты и stub debug на месте.
- `make -C backend check-all` зелёный, включая e2e.
- Документация стенда перечисляет обязательные переменные без реальных секретов.

## Progress

- [x] 2026-12-25 20:46 — ресёрч: draft-секреты и stub debug живут в compose; все процессы входят через `process.Main`; общей проверки профиля нет.
- [x] 2026-12-25 — шаг 1: ExecPlan.
- [x] 2026-12-25 — шаг 2: `platform/profile` и unit.
- [x] 2026-12-25 — шаг 3: проверка в `process.Main` и `Run`, compose `APP_ENV=local`.
- [x] 2026-12-25 — шаг 4: ADR 0018 и документация.
- [x] 2026-12-25 — шаг 5: `make -C backend check-all` зелёный, e2e 161 passed, стек остановлен.
- [x] 2026-12-25 — verifier FAIL: `DATABASE_URL` через `pgx.ParseConfig`; повторный `check-all` зелёный.

## Surprises & Discoveries

- 2026-12-25 — JWT в compose приходит с переводами строк YAML `|`. Сравнение draft-ключа идёт по разобранным байтам Ed25519, не по сырому PEM.
- 2026-12-25 — verifier: `url.Parse` пропускал draft-пароль в keyword и query DSN. Пароль теперь читается `pgx.ParseConfig`, как `postgres.Connect`.

## Decision Log

- 2026-12-25 — имя профиля: `APP_ENV`. Пустое значение и `local`/`dev` — разработка; `production` — не-dev. Неизвестное значение отвергается, чтобы опечатка не отключила проверки. Причина: один переключатель, локальный стек не ломается без переменной.
- 2026-12-25 — общая проверка в `platform/profile`, вызов из `process.Main` и из каждого `Run`. Сервисы друг друга не импортируют. `healthcheck` проверку не гоняет: Docker HEALTHCHECK только бьёт `/ping`.
- 2026-12-25 — в production отвергаются только пункты R9.4: `*_STUB_DEBUG`, draft JWT (private и public), пароли Postgres compose, `OTP_PEPPER`, ключи S3. Живые SMS/store/push остаются пунктами P.
- 2026-12-25 — compose явно получает `APP_ENV=local`. Настоящие секреты не коммитятся. ADR 0018: переключатель профиля — архитектурное решение.
- 2026-12-25 — `DATABASE_URL` разбирается `pgx.ParseConfig`, не `url.Parse`. Иначе keyword и query DSN с draft-паролем проходили production. OTP/S3 сравниваются после `TrimSpace`. ADR 0018 не переписывается.

## Outcomes & Retrospective

Сделано: профиль `APP_ENV=production`, общая проверка `platform/profile`, отказ старта при draft JWT/Postgres/OTP/S3 и `*_STUB_DEBUG`, compose остаётся `APP_ENV=local` с черновиками. Пароль `DATABASE_URL` читается `pgx.ParseConfig` (URL, query, keyword). Документированы переменные стенда без настоящих секретов. Живые SMS/store/push не запрещались. Kubernetes не входил. Roadmap не отмечен до merge.
