# ExecPlan: gRPC между gateway и content

- Ветка: `feat/platform-content-grpc`
- Шаг roadmap: R1.1
- Статус: done (ждёт push и PR с разрешения пользователя)
- Требования: FR-20 (сторис), `docs/c4.md` (клиент → gateway по HTTP, gateway → домен по gRPC)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Телефон по-прежнему читает четыре сторис по `GET /v1/stories` и `GET /v1/stories/{storyId}`, но уже через `api-gateway` на порту 8080. Gateway вызывает `content` по gRPC (`content.v1`). Доменный HTTP `content` больше не отдаёт `/v1/stories`: снаружи остаётся только `GET /ping` для healthcheck. Появляется общий каркас `platform/grpcx` и генерация из proto через buf, по которым в следующих шагах R1 подключатся остальные домены.

## Контекст

Сейчас `content` сам обслуживает HTTP-сторис на хост-порту 18092. `api-gateway` — заглушка `PingOnly`. Контракт HTTP — `backend/api/openapi.yaml`. JWT на gateway — шаг R1.3, полный strict-server по всему `openapi.yaml` — R1.2. В R1.1 gateway поднимает только тег `content` (плюс `/ping` из `httpserver`).

Решения, которые уже нельзя пересматривать:

- ADR 0001: гексагональные слои, сервисы не импортируют код друг друга.
- ADR 0005: gRPC = `google.golang.org/grpc` + buf managed mode. ConnectRPC и grpc-gateway не берём.
- Сгенерированный код коммитится. Плагины codegen пинятся в `go.mod` через `go tool`, как oapi-codegen.
- Образ `FROM scratch`, Docker HEALTHCHECK вызывает бинарник `healthcheck` → HTTP `/ping`. Этот путь сохраняется.
- Путь репозитория содержит пробел: в shell пути в кавычках, в Makefile только относительные пути.

Проверенные версии (2026-12-20):

| Что | Версия |
|---|---|
| buf CLI | 1.76.0 (`brew`, в CI `bufbuild/buf-action` SHA `37ac33d8960807670a6e9719080e885197b09cc6` = v1.7.0, `setup_only`) |
| `google.golang.org/grpc` | v1.86.0 |
| `google.golang.org/protobuf` и `protoc-gen-go` | v1.36.12 (v1.37.0-rc.1 не брать) |
| `protoc-gen-go-grpc` | v1.6.2 |

Раскладка:

```
backend/proto/content/v1/content.proto     исходник контракта
backend/buf.yaml, buf.gen.yaml             managed mode, без go_package в proto
backend/internal/gen/content/v1/           сгенерированные stubs (коммитятся)
backend/internal/platform/grpcx/           Server.Run, Dial, без доменного знания
backend/internal/content/internal/adapters/grpcserver/
backend/internal/gateway/                  корень api-gateway (имя пакета без дефиса)
  gateway.go
  internal/adapters/httpapi/               oapi-codegen, include-tags: [content]
  internal/adapters/contentgrpc/           клиент ContentService
```

Почему `internal/gen`, а не `internal/content/...`: gateway не может импортировать чужой сервис, а Dockerfile копирует только `cmd/` и `internal/`. Почему пакет `gateway`, а сервис `api-gateway`: в Go имя пакета без дефиса; `const Name = "api-gateway"` остаётся.

Порты: HTTP как сейчас (`LISTEN_ADDR`, внутри контейнера `:8080`). gRPC `content` слушает `GRPC_LISTEN_ADDR` (по умолчанию `:9090`) только внутри compose-сети, на хост не публикуется. Gateway читает `CONTENT_GRPC_ADDR` (в compose `content:9090`).

Ошибки: неизвестный `story_id` → gRPC `NotFound` → HTTP 404 `story_not_found`. Внутренняя ошибка не утекает клиенту. Каждый исходящий RPC получает короткий deadline (ориентир 2s). Клиент: `grpc.NewClient` + `insecure.NewCredentials()` внутри compose. Keepalive не включаем.

HTTP `/ping` остаётся у всех процессов. На gRPC-сервере дополнительно регистрируется `grpc.health.v1` — запас под будущие Kubernetes probes. JWT в R1.1 не проверяется: e2e и schemathesis по-прежнему снимают `security`.

Порядок шагов держит `make check` зелёным после каждого коммита: сначала появляется gRPC рядом с текущим HTTP, затем gateway, и только потом доменный HTTP сторис снимается.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. Тулчейн buf и proto `content.v1`: зависимости, `buf.yaml`/`buf.gen.yaml`, генерация в `internal/gen`, `make generate` вызывает `buf generate`, CI ставит buf, `.go-arch-lint.yml` знает `gen` и grpc/protobuf. Проверка: `buf lint`, `buf generate`, `test -f internal/gen/content/v1/content_grpc.pb.go`, `make -C backend check`.
- [x] 2. `platform/grpcx`: listen, graceful stop по ctx, health service, `Dial`. Unit-тесты на подъём, health и остановку. Проверка: `go test ./internal/platform/grpcx`.
- [x] 3. `content` отдаёт `ContentService` по gRPC и по-прежнему HTTP-сторис. HTTP и gRPC живут в одном процессе; `/ping` поднимается после того, как gRPC уже слушает. Проверка: unit grpcserver (list, get, not found, внутренняя ошибка без утечки).
- [x] 4. `api-gateway`: HTTP `/v1/stories*` → gRPC content. Compose: `CONTENT_GRPC_ADDR`, `depends_on: content`. Проверка: unit httpapi gateway с фейковым клиентом; `make up migrate ping`; `curl localhost:8080/v1/stories` возвращает 4 карточки.
- [x] 5. Снять HTTP-сторис с `content`, e2e и schemathesis ходят в gateway, отдельный тест: `content:18092/v1/stories` больше не 200. Удалить неиспользуемый `content` httpapi. Проверка: `make -C backend up migrate ping e2e`.
- [x] 6. Документация: ADR 0008 (раскладка proto/gen), `architecture.md`, `notes.md`, README backend, правило архитектуры, `backend/README.md`. Проверка: пути и команды в доках совпадают с репозиторием.
- [x] 7. verifier + `make -C backend check-all`. Замечания исправить и повторить.

## Приёмка

- `curl -fsS http://127.0.0.1:8080/v1/stories` → 200, четыре id в порядке `utilities`, `electricity_modes`, `insurance`, `registration`.
- `curl -fsS http://127.0.0.1:8080/v1/stories/insurance` → 200 и та же карточка, что в списке.
- `curl -sS -o /tmp/story.json -w '%{http_code}' http://127.0.0.1:8080/v1/stories/taxes` → 404, `error.code=story_not_found`.
- `curl -sS -o /dev/null -w '%{http_code}' http://127.0.0.1:18092/v1/stories` → не 200.
- `curl -fsS http://127.0.0.1:18092/ping` → `{"service":"content","status":"ok"}`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 12:20 — ресёрч и сверка версий: buf 1.76.0, grpc v1.86.0, protobuf v1.36.12, protoc-gen-go-grpc v1.6.2.
- [x] 2026-12-20 12:25 — ветка `feat/platform-content-grpc` от актуального `master`.
- [x] 2026-12-20 12:35 — шаг 1: buf 1.76.0, proto `content.v1`, stubs в `internal/gen`, `make check` зелёный.
- [x] 2026-12-20 12:45 — шаг 2: `platform/grpcx`, health, graceful stop, panic → Internal.
- [x] 2026-12-20 13:00 — шаг 3: content слушает gRPC `:9090`, HTTP-сторис пока на месте.
- [x] 2026-12-20 13:15 — шаг 4: gateway отдаёт `/v1/stories` через gRPC; curl на 8080 вернул 4 карточки.
- [x] 2026-12-20 13:25 — шаг 5: HTTP-сторис сняты с content, e2e 20 passed.
- [x] 2026-12-20 13:30 — шаг 6: ADR 0008, architecture.md, README, правила.
- [x] 2026-12-20 13:40 — `make -C backend check-all` зелёный, e2e 20 passed. Первый verifier PASS.
- [x] 2026-12-20 13:50 — закрыты пробелы verifier: GetStory leak, Internal/DeadlineExceeded, content GetStory HTTP 404, live 500 при остановленном content.
- [x] 2026-12-20 14:00 — повторный `check-all` и verifier PASS, стек оставлен поднятым. Roadmap R1.1 не отмечен: отметка после merge.

## Surprises & Discoveries

- Локальная ветка `docs/plans-mark-merged` опережает `master` на коммит с отметками roadmap; в работу R1.1 она не входит, стартуем от `master`.
- `go list -m -versions google.golang.org/grpc` показывает ещё `v1.87.0-dev` — это не релиз, берём v1.86.0.
- Researcher не смог выполнить `go list` (ask mode); версии перепроверены командами в этом плане.
- grpc v1.86.0 тянет `golang.org/x/net@v0.63.0` с GO-2026-7051; чинится `v0.64.0`.
- Первый verifier PASS оставил непроверенными GetStory leak, Internal/DeadlineExceeded и 500 при остановленном content. Это закрыто тестами и повторной проверкой.

## Decision Log

- 2026-12-20 — proto в `backend/proto/`, stubs в `backend/internal/gen/` — gateway импортирует контракт, не код `content`; Dockerfile уже копирует `internal/`.
- 2026-12-20 — корень gateway в `internal/gateway`, `Name = "api-gateway"` — имя пакета Go без дефиса.
- 2026-12-20 — плагины через `go tool`, buf CLI через brew/buf-action — как уже сделано для oapi-codegen; buf в `go tool` официально не рекомендуется.
- 2026-12-20 — HTTP `/ping` остаётся, `/v1/stories` с домена снимается — scratch-healthcheck и `make ping` завязаны на HTTP.
- 2026-12-20 — в R1.1 gateway генерирует только тег `content` — полный `openapi.yaml` это R1.2.
- 2026-12-20 — JWT не включаем — это R1.3; иначе сломается текущий обход security в schemathesis.

## Outcomes & Retrospective

R1.1 готов на ветке `feat/platform-content-grpc`. Сторис читаются с `http://127.0.0.1:8080/v1/stories`; gateway ходит в content по gRPC `content.v1`; HTTP content больше не отдаёт `/v1/stories`. Появились `platform/grpcx`, buf и ADR 0008.

Зелёные: `make -C backend check-all` (e2e 20 passed), verifier PASS. При остановленном content gateway отвечает 500 `internal` без утечки адреса.

Не входит в этот шаг: полный OpenAPI gateway (R1.2), JWT (R1.3). Roadmap R1.1 остаётся пустым до merge. Push и PR — только после явного «да».

Что улучшить позже: e2e не останавливает compose-сервисы; `contentgrpc` DeadlineExceeded покрыт для ListStories, не для GetStory; единая ошибка 400 — R1.2.
