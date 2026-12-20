# ExecPlan: outbox, inbox, River и NATS JetStream

- Ветка: `feat/platform-outbox-nats`
- Шаг roadmap: R1.4
- Статус: done
- Требования: `docs/c4.md` (outbox в той же транзакции, что и факт; publisher River → JetStream; inbox на повторной доставке пустой), ADR 0005 (nats.go `jetstream`, River + riverpgxv5), ADR 0001 (порты, app без pgx)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Появляется платформенный конвейер событий: use case пишет факт и строку outbox в одной транзакции Postgres, River-publisher после коммита кладёт событие в JetStream, получатель пишет inbox и на второй доставке ничего не делает. Content один раз объявляет уже существующую колоду FR-20 событием `content.deck.ready` — без нового HTTP/gRPC и без продуктовых событий R3. Сторис и JWT на gateway работают как раньше.

## Контекст

R1.3 на `feat/identity-jwt-gateway` (`90e42bd`), PR #10 открыт, не мержить. База этой задачи — та же ветка. `content` — живой домен с Postgres, только чтение сторис. `passport` ещё `PingOnly`. В `docs/c4.md` у content нет событий; единственное событие passport — `appliance.replaced` (R3). Продуктовый write для примера нет, поэтому пример — платформенный: зафиксировать уже посеянную колоду, не выдумывать пользовательский сценарий.

NATS JetStream уже в compose (`nats-1..3`, без auth, порты не опубликованы). У content пока нет `NATS_URL`. Образ `nats:2.15-alpine`, внутри есть `wget` для `/healthz`.

Roadmap пишет `platform/pgx` TxManager. В коде пул уже `platform/postgres` на pgx/v5. Параллельный пакет `platform/pgx` не заводим: TxManager живёт в `platform/postgres`.

Решения, которые уже нельзя пересматривать:

- ADR 0001: app не импортирует pgx и adapters; транзакции — порт `TxManager`.
- ADR 0005: события — `nats.go` пакет `jetstream`; очередь — `riverqueue/river` + `riverpgxv5`. Нового ADR на эти библиотеки нет.
- ADR 0002: integration — testcontainers; позже NATS из `platform/testkit`.
- Домен не публикует в брокер из HTTP/gRPC handler (`docs/c4.md`).
- Сгенерированный код руками не править. Путь репозитория с пробелом.
- Не делать R1.5 OTel, R1.6 Idempotency-Key, R2 login, R3 passport, mobile.
- Compose project: `kvartirnik`. После e2e стек остановить.

Проверенные версии (2026-12-20, `go list -m -versions` и `git ls-remote --tags`):

| Что | Версия |
|---|---|
| `github.com/nats-io/nats.go` | v1.56.0 (релиз 2026-11-17) |
| `github.com/riverqueue/river` | v0.51.3 (2026-12-18) |
| `github.com/riverqueue/river/riverdriver/riverpgxv5` | v0.51.3 |
| `github.com/testcontainers/testcontainers-go/modules/nats` | v0.45.0 (как уже стоящий testcontainers-go) |
| `github.com/jackc/pgx/v5` | v5.13.0 (уже в go.mod) |
| NATS server в compose | `nats:2.15-alpine` (не меняем) |

River SQL берём через `river migrate-get --all --exclude-version 1`: таблица `river_migration` не нужна, версии ведёт golang-migrate. Версии River 004 (`ADD VALUE 'pending'`) и 006 (`IMMUTABLE` функция по этому enum) нельзя выполнять в одной транзакции Postgres, поэтому каждая версия River — отдельный файл golang-migrate.

Поток примера:

1. Старт content: проверить колоду (`domain.NewDeck`).
2. Транзакция: `app_meta.deck_ready_event_id` (один раз) + строка `outbox` + job River `publish_outbox`.
3. Worker публикует в stream `EVENTS`, subject `events.content.deck.ready`, `Nats-Msg-Id` = id события.
4. Durable consumer `content-deck-ready` пишет `inbox`; повтор той же доставки — no-op.
5. Handler content после inbox ничего продуктового не делает: слушателя из c4 у этого примера нет.

Периодический job River подчищает неопубликованный outbox, если мгновенный publish не прошёл. HTTP/gRPC handler сторис в NATS не ходит.

Раскладка:

```
backend/internal/platform/postgres/tx.go          TxManager, tx в context
backend/internal/platform/outbox/                 запись, publisher worker
backend/internal/platform/inbox/                  идемпотентная обработка
backend/internal/platform/natsx/                  connect, stream, publish, consume
backend/internal/platform/riverx/                 client + workers
backend/internal/platform/testkit/natstest/       JetStream в testcontainers
backend/migrations/content/000003…000010          River 002–008 и outbox/inbox
backend/internal/content/internal/app/announce_deck.go
```

API и worker content в R1.4 живут в одном процессе: отдельный worker-бинарь из c4 — позже, PgBouncer в compose ещё нет.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan (этот файл). Проверка: файл на месте, шаблон заполнен.
- [x] 2. `platform/postgres.TxManager`, tx в context, unit + integration commit/rollback. Проверка: `go test ./internal/platform/postgres`, `make -C backend check`.
- [x] 3. `platform/natsx` + `testkit/natstest`, зависимость nats.go v1.56.0, vendor в go-arch-lint. Integration: publish/consume на JetStream. Проверка: `go test -tags=integration ./internal/platform/natsx ./internal/platform/testkit/natstest`, `make -C backend check`.
- [x] 4. Outbox, inbox, River client, миграции content (River по файлу на версию + outbox/inbox). Integration: запись outbox в tx, publisher в JetStream, inbox на повтор — no-op, rollback не оставляет job. Проверка: `go test -tags=integration ./internal/platform/outbox ./internal/platform/inbox`, `make -C backend check`.
- [x] 5. Content: `AnnounceDeck`, consumer inbox, compose `NATS_URL` и healthcheck NATS, API+worker в `Run`. Unit use case. Integration: после announce в outbox есть опубликованное событие и inbox. Проверка: `go test ./internal/content/...`, `make -C backend check`.
- [x] 6. E2e: JWT и сторис без регрессии; после migrate в content-db outbox `content.deck.ready` опубликован и inbox записан. Проверка: `make -C backend up migrate ping e2e`.
- [x] 7. Документация: `architecture.md`, `notes.md`, `backend/README.md`, правило архитектуры (пакеты platform). Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 8. verifier + `make -C backend check-all`. `check-all` зелёный, стек остановлен. verifier — у оркестратора.

## Приёмка

- `make -C backend check-all` зелёный.
- `GET /v1/stories` с stub JWT по-прежнему 200 и четыре карточки; без токена 401.
- В content Postgres: одна строка outbox `content.deck.ready` с `published_at`, одна строка inbox с тем же id.
- Повторная доставка того же id не создаёт вторую строку inbox (integration).
- Rollback транзакции не оставляет ни outbox, ни River job (integration).

## Progress

- [x] 2026-12-20 14:40 — ресёрч: content без write/событий c4, passport R3 не трогаем; версии nats.go v1.56.0, river v0.51.3, testcontainers nats v0.45.0; TxManager в `platform/postgres`; River 004 и 006 нельзя в одной транзакции.
- [x] 2026-12-20 14:50 — шаг 1: план записан, ветка `feat/platform-outbox-nats`.
- [x] 2026-12-20 14:55 — шаг 2: `TxManager` в `platform/postgres`, unit и integration зелёные, `make check` зелёный.
- [x] 2026-12-20 15:05 — шаг 3: `natsx` и `natstest`, publish/consume и дедуп по MsgID, `make check` зелёный.
- [x] 2026-12-20 15:20 — шаг 4: outbox/inbox/River, миграции content, integration rollback/publish/inbox, `make check` зелёный.
- [x] 2026-12-20 15:35 — шаг 5: content объявляет колоду, consumer пишет inbox, compose NATS_URL, `make check` зелёный.
- [x] 2026-12-20 15:50 — шаг 6: e2e 35 passed, outbox опубликован, inbox записан, JWT 401 без токена.
- [x] 2026-12-20 15:55 — шаг 7: architecture, notes, README, правила platform/testkit.
- [x] 2026-12-20 16:05 — `make -C backend check-all` зелёный, e2e 35 passed, стек остановлен. verifier — у оркестратора.
- [x] 2026-12-20 16:20 — verifier PASS, PR #11 открыт в стеке с #10: https://github.com/wqrxssq/project_seminar/pull/11. Merge нет, roadmap не отмечен.
- [x] 2026-12-20 16:15 — PR #11 влит в master (`a21b023`). Roadmap R1.4 отмечен в wrap-up R2.

## Surprises & Discoveries

- golang-migrate выполняет файл в одной транзакции, а River 004 добавляет enum `pending`, который River 006 использует в `IMMUTABLE` функции — один общий SQL-файл упадёт.
- У `nats:2.15-alpine` есть `wget`, healthcheck может ходить на `:8222/healthz`.
- Compose уже содержит NATS, но у content нет `NATS_URL`; у passport URL есть, сервис при этом `PingOnly`.

## Decision Log

- 2026-12-20 — TxManager в `platform/postgres`, не новый `platform/pgx` — пул уже там, второй стек pgx не нужен.
- 2026-12-20 — пример на content: `content.deck.ready` после проверки колоды FR-20 — продуктового write у content нет, `appliance.replaced` относится к R3.
- 2026-12-20 — API и River worker в одном процессе content — в compose нет PgBouncer и отдельного worker-сервиса.
- 2026-12-20 — схема River в миграциях сервиса через golang-migrate, без `river_migration` — один инструмент миграций, как в ADR 0005.
- 2026-12-20 — библиотеки nats.go v1.56.0 и river v0.51.3 — уже в плане ADR 0005, версии сверены 2026-12-20.

## Outcomes & Retrospective

Сделано: `TxManager` в `platform/postgres`; outbox/inbox; River v0.51.3 + riverpgxv5; `platform/natsx` на nats.go v1.56.0 `jetstream`; `testkit/natstest`. Content один раз пишет `content.deck.ready` после проверки колоды FR-20, publisher кладёт событие в `EVENTS`, inbox глотает повтор. JWT и сторис без регрессии. `make -C backend check-all` зелёный, e2e 35 passed.

Не входит: OTel (R1.5), хранение `Idempotency-Key` (R1.6), продуктовые события metering/passport, отдельный worker-процесс, NATS auth. PR #11 влит: https://github.com/wqrxssq/project_seminar/pull/11.

Для R1.5: трейсы вешать на HTTP/gRPC/pgx и позже на River/`natsx`; pipeline уже несёт `context`. Для R1.6: `TxManager` готов принять запись ключа в той же транзакции, что и команда; отдельного хранилища ключей ещё нет.
