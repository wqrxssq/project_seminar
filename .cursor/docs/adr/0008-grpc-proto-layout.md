# 0008. Контракт gRPC: proto в `backend/proto`, stubs в `internal/gen`

- Статус: accepted
- Дата: 2026-12-20

## Контекст и проблема

По `docs/c4.md` телефон ходит только в `api-gateway`, а gateway вызывает домен по gRPC. Сервисы не импортируют код друг друга (ADR 0001). Нужна раскладка `.proto` и сгенерированного Go, которую видят и домен, и gateway, и которую не ломает Dockerfile (`COPY cmd/` и `COPY internal/`). Стек уже выбран в ADR 0005: `google.golang.org/grpc` + buf managed mode.

## Рассмотренные варианты

1. Proto и stubs внутри `internal/<svc>/internal/` — gateway их не увидит из-за вложенного `internal`.
2. Отдельный Go-модуль контрактов — лишняя граница для одного репозитория.
3. `backend/proto/<svc>/v1/*.proto`, генерация buf в `backend/internal/gen/<svc>/v1`.
4. ConnectRPC или grpc-gateway вместо чистого gRPC — противоречит ADR 0005 и c4.

## Решение

Выбран вариант 3.

- Исходники: `backend/proto/<domain>/v1/*.proto`, пакет `<domain>.v1`, без `option go_package`.
- `buf.yaml` v2, lint STANDARD. `buf.gen.yaml`: managed mode, `go_package_prefix` = `github.com/wqrxssq/project_seminar/backend/internal/gen`, плагины через `go tool` (`protoc-gen-go`, `protoc-gen-go-grpc`).
- Сгенерированный код коммитится в `internal/gen/`. Править руками нельзя.
- Домен поднимает `adapters/grpcserver`. Gateway держит HTTP по `openapi.yaml` и клиент в `adapters/<domain>grpc`.
- Общий listen/shutdown/health/dial — `platform/grpcx`. HTTP `GET /ping` остаётся: образы `FROM scratch`, healthcheck вызывает бинарник.
- Доменный HTTP наружу не публикуется. Исключение — `/ping` на хост-портах 18081–18092.

Первый контракт: `content.v1` (`ListStories`, `GetStory`).

### Последствия

- Хорошо: один контракт на домен; gateway не зависит от кода сервиса; codegen пинится в `go.mod`.
- Плохо: два представления одной операции (OpenAPI и proto), маппинг пишется руками на gateway и в `grpcserver`.

### Как проверяется

- `make -C backend generate` вызывает `buf generate`; CI `generate-check` ловит устаревшие stubs.
- `buf lint` и `buf format --diff` входят в `make lint`.
- go-arch-lint: компонент `gen`, vendors `grpc` и `protobuf`.
- e2e: `/v1/stories` отвечает на gateway `:8080`; `content:18092/v1/stories` больше не 200.

## Источники

- ADR 0005
- https://buf.build/docs/configuration/v2/buf-yaml/
- https://buf.build/docs/generate/managed-mode/
