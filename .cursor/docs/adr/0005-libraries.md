# 0005. Библиотеки и инструменты бэкенда

- Статус: accepted
- Дата: 2026-12-17

## Контекст и проблема

Чтобы не писать велосипеды и не спорить заново в каждом сервисе, фиксируем один стек. Версии проверены 2026-12-17.

## Решение

### Используется сейчас

| Задача | Выбор | Почему |
|---|---|---|
| HTTP | stdlib `net/http` (маршруты Go 1.22+) | Роутер-фреймворк не нужен |
| HTTP из OpenAPI | `oapi-codegen/v2` (strict server, std-http), `go tool` | Типизированный контракт, генерация по тегу |
| Postgres | `jackc/pgx/v5` + `pgxpool` | Стандарт де-факто, нужен River |
| SQL → Go | `sqlc` 1.31 | Типобезопасные запросы без ORM |
| Миграции | `golang-migrate` v4 (CLI-образ + библиотека в тестах) | Уже использовался, формат up/down |
| Конфиг | `caarlos0/env/v11` | Struct tags, без магии viper |
| Логи | `log/slog` | stdlib |
| Тесты | `testify`, `testcontainers-go` (+ `modules/postgres`) | Стандарт |
| Линт и формат | golangci-lint v2.16 (gofumpt, gci), go-arch-lint v1.19 | Стиль и архитектура проверяются машиной |
| E2E | Python 3.13+, uv, pytest, httpx, schemathesis, ruff | ADR 0002 |
| Хуки | lefthook | Один бинарник, без Node и Python |
| S3 локально | RustFS | ADR 0006 |

### Запланировано (брать, когда дойдём)

| Задача | Выбор |
|---|---|
| gRPC | `google.golang.org/grpc` + `buf` (managed mode) |
| События | `nats.go` пакет `jetstream` |
| Очередь задач | `riverqueue/river` + `riverpgxv5` (в транзакции с outbox) |
| Наблюдаемость | OpenTelemetry (`otelhttp`, `otelgrpc`, `otelpgx`, `otelriver`) |
| JWT | `golang-jwt/jwt/v5` |
| S3 | `aws-sdk-go-v2/service/s3` (presign) |
| Моки (если fakes станут большими) | `vektra/mockery` v3 |

### Запрещено (depguard)

- `pkg/errors` — вместо неё `fmt.Errorf` с `%w`;
- `lib/pq` и `pgx/v4` — вместо них `pgx/v5`;
- `zap` и `logrus` — вместо них `slog`;
- `gorm` — вместо него sqlc;
- `math/rand` — вместо него `math/rand/v2`;
- `io/ioutil`.

### Последствия

Новая библиотека, которая не входит в эти списки и меняет подход, требует нового ADR. Мелкие хелперы можно брать без ADR.

### Как проверяется

depguard в `.golangci.yml` и `vendors`/`canUse` в `.go-arch-lint.yml`.
