# ExecPlan: полный HTTP gateway по openapi.yaml

- Ветка: `feat/gateway-openapi-strict`
- Шаг roadmap: R1.2
- Статус: done
- Требования: `docs/c4.md` (телефон → gateway, маршруты, без бизнес-правил на краю), FR-20 (сторис уже живые)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Телефон по-прежнему читает сторис через `api-gateway` на `:8080`. Gateway поднимает strict-server по всему `backend/api/openapi.yaml`, а не только по тегу `content`. Каждый тег OpenAPI — отдельная группа обработчиков: `content` ходит в gRPC, остальные операции контракта отвечают `501` `not_implemented`. Любая ошибка HTTP — JSON схемы `Error`. Каждый ответ несёт `X-Request-ID`. JWT остаётся R1.3, хранение `Idempotency-Key` — R1.6.

## Контекст

R1.1 уже в `master` (`#6`): gateway отдаёт `/v1/stories*` и вызывает `content.v1`. `oapi-codegen.yaml` пока содержит `include-tags: [content]`. `GET /ping` обслуживает `platform/httpserver`, не OpenAPI-хендлер. Неизвестные пути (`/v1/stories/`) сейчас дают `text/plain` от ServeMux. `RequestErrorHandlerFunc` пишет `err.Error()` в тело 400.

Решения, которые уже нельзя пересматривать:

- ADR 0001: сервисы не импортируют код друг друга.
- ADR 0005: stdlib `net/http`, oapi-codegen strict + std-http. Chi/echo не берём.
- ADR 0008: gateway импортирует `internal/gen`, не код домена.
- Сгенерированный код коммитится. `GET /ping` остаётся у `httpserver` (healthcheck `FROM scratch`).
- Путь репозитория содержит пробел: в shell пути в кавычках.

Проверенные версии (2026-12-20):

| Что | Версия |
|---|---|
| oapi-codegen | v2.9.0 (последний релиз, 2026-11-21) |
| oapi-codegen/runtime | v1.10.0 |
| google/uuid | v1.6.0 (уже indirect через runtime; станет direct) |

Полная генерация с `exclude-tags: [operational]` даёт 39 методов `StrictServerInterface` (2 живых content + 37 unimplemented) и ~6400 строк `api.gen.go`. `GET /v1/stories/taxes` по-прежнему доходит до хендлера: enum `StoryId` на bind не проверяется, e2e ждёт 404 `story_not_found`. UUID в path и обязательный `Idempotency-Key` проверяются до хендлера и должны стать JSON 400.

Раскладка после шага:

```
backend/internal/platform/reqid/          X-Request-ID, context, middleware
backend/internal/platform/httpserver/     NewMux всегда ставит request id; Config.Wrap
backend/internal/platform/grpcx/dial.go   исходящий metadata x-request-id
backend/internal/gateway/internal/adapters/httpapi/
  oapi-codegen.yaml                       exclude-tags: [operational]
  handler.go                              Server, NewHandler, strict/std error handlers
  errors.go                               JSON Error, fallback 404/405
  content.go                              ListStories, GetStory
  unimplemented.go                        остальные теги → 501
```

Маршрутизация по тегам: файлы/методы сгруппированы по тегу OpenAPI. `listApartments` помечен и `passport`, и `membership` — живёт у membership (список квартир вызывающего). Тег `landlord` до R8 тоже `501`: склейка экрана ещё не строится. `operational`/`ping` не генерируется.

Ошибки (все JSON `Error`):

| Случай | HTTP | code |
|---|---|---|
| битый параметр, нет `Idempotency-Key`, битый JSON | 400 | `bad_request` |
| путь вне спецификации | 404 | `not_found` |
| известный story id не из колоды | 404 | `story_not_found` |
| метод не тот | 405 | `method_not_allowed` (+ `Allow`) |
| операция контракта ещё не сделана | 501 | `not_implemented` |
| сбой домена | 500 | `internal`, текст внутренностей не утекает |

`501` нет в продуктовом `openapi.yaml`: это временное поведение черновика, schemathesis по-прежнему гоняет только `IMPLEMENTED`. В `info.description` это сказано явно. Когда тег оживает, методы переезжают с `501` на клиент gRPC, в `IMPLEMENTED` добавляется тег.

Request id: заголовок `X-Request-ID`. Валидный входящий (`[A-Za-z0-9._-]{1,128}`) сохраняется, иначе gateway выдаёт UUID. Значение кладётся в context, в ответ и в логи ошибок. `grpcx.Dial` прокидывает его в metadata `x-request-id`. Клиентский id не используется как ключ идемпотентности.

Порядок шагов держит `make check` зелёным после каждого коммита.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. `platform/reqid` + request id на всём HTTP (`httpserver`) и проброс в `grpcx.Dial`. Unit: генерация, валидный входящий id, отброс мусора, metadata на gRPC. Проверка: `go test ./internal/platform/reqid ./internal/platform/httpserver ./internal/platform/grpcx`, `make -C backend check`.
- [x] 2. Полный strict-server: `exclude-tags: [operational]`, generate, обработчики по тегам, content без регрессии, остальные операции `501`. Проверка: `go test ./internal/gateway/...`, `make -C backend check`.
- [x] 3. Единая JSON-ошибка: 400/404/405/500/501, неизвестный путь больше не `text/plain`, внутренности не утекают, `Allow` на 405 сохраняется. Проверка: unit httpapi, `make -C backend check`.
- [x] 4. E2e gateway: request id, 501, JSON 404/405/400, сторис как раньше. Schemathesis по-прежнему только `content`. Проверка: `make -C backend up migrate ping e2e`.
- [x] 5. Документация: `architecture.md`, `notes.md`, правило `24-api-contract.mdc`, `backend/README.md`, описание в `openapi.yaml`. R1.1 в roadmap отметить (уже в master). Проверка: пути и команды совпадают с репозиторием.
- [x] 6. verifier + `make -C backend check-all`. Замечания исправить и повторить.

## Приёмка

- `curl -fsS http://127.0.0.1:8080/v1/stories` → 200, четыре id, заголовок `X-Request-ID`.
- `curl -sS -D- http://127.0.0.1:8080/v1/apartments` → 501, `error.code=not_implemented`, JSON.
- `curl -sS -D- http://127.0.0.1:8080/v1/stories/` → 404, `error.code=not_found`, не `text/plain`.
- `curl -sS -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:8080/v1/stories` → 405.
- `curl -sS http://127.0.0.1:8080/v1/apartments/not-a-uuid` → 400, `error.code=bad_request`.
- `curl -sS -H 'X-Request-ID: client-1' -D- http://127.0.0.1:8080/ping` → в ответе `X-Request-ID: client-1`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 13:10 — ресёрч: R1.1 в `origin/master`, oapi-codegen v2.9.0, полная генерация в `/tmp` даёт 39 операций.
- [x] 2026-12-20 13:20 — ветка `feat/gateway-openapi-strict` от актуального `master`.
- [x] 2026-12-20 13:35 — шаг 1: `platform/reqid`, HTTP `X-Request-ID`, gRPC metadata; `make check` зелёный.
- [x] 2026-12-20 13:50 — шаг 2: полный strict-server, 37 операций `501`, сторис без регрессии.
- [x] 2026-12-20 14:05 — шаг 3: JSON 404/405/400, `Allow` на месте, wrap на всём mux gateway.
- [x] 2026-12-20 14:15 — шаг 4: e2e 28 passed, curl-приёмка совпала.
- [x] 2026-12-20 14:25 — шаг 5: документация и правило контракта обновлены, redocly lint зелёный.
- [x] 2026-12-20 14:40 — `POST /ping` при смонтированных routes давал 404; `/ping` зарегистрирован без метода, e2e 29 passed.
- [x] 2026-12-20 14:50 — шаг 6: verifier PASS, `make -C backend check-all` зелёный, e2e 29 passed. R1.2 в roadmap не отмечен до merge.

## Surprises & Discoveries

- Локальный `master` отставал от `origin/master` на squash R1.1 (`#6`) и отметки roadmap (`#5`). R1.1 в `roadmap.md` на master всё ещё не отмечен.
- Roadmap R1.1 в рабочем дереве до pull ещё выглядел как до merge; после `git pull --ff-only` код R1.1 на месте.
- go-arch-lint glob `github.com/google/uuid/**` не матчит сам пакет; нужен `[github.com/google/uuid, github.com/google/uuid/**]`, как у grpc.
- `mux.Handle("/", routes)` перехватывал `POST /ping`, пока `/ping` был зарегистрирован как `GET /ping`. После монтирования полного gateway это давало 404 вместо 405.

## Decision Log

- 2026-12-20 — `exclude-tags: [operational]`, ping остаётся у httpserver — healthcheck не должен зависеть от oapi-codegen.
- 2026-12-20 — unimplemented → 501 `not_implemented`, без правки каждой операции в спецификации — 501 временный, продуктовый контракт описывает готовое API.
- 2026-12-20 — request id в `platform/reqid`, UUID через `google/uuid` v1.6.0 — пакет уже в графе модулей, мелкий хелпер без нового ADR.
- 2026-12-20 — принимать валидный входящий `X-Request-ID` — так клиент и поддержка склеивают логи; мусор отбрасывается, чтобы не было log injection.
- 2026-12-20 — JWT и запись Idempotency-Key не входят в R1.2.

## Outcomes & Retrospective

Gateway на `:8080` поднимает strict-server по всему `openapi.yaml` кроме `operational`. Сторис по-прежнему идут в content по gRPC; остальные 37 операций отвечают `501` `not_implemented`. Ошибки HTTP — JSON `Error`, каждый ответ несёт `X-Request-ID`, валидный входящий id сохраняется и уходит в gRPC metadata.

Не входит в этот шаг: JWT (R1.3), хранение `Idempotency-Key` (R1.6), копирование request id в context на gRPC-сервере (R1.5). `400` `bad_request` пока отдаёт текст bind oapi-codegen. Доменный HTTP по-прежнему только `/ping`; JSON 404/405 — поведение gateway.

Улучшения на потом: в e2e зафиксировать формат UUID у подменённого request id; в `test_stories.py` ждать именно 404 от content HTTP. R1.2 в roadmap отмечается после merge.
