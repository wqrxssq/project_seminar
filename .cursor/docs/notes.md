# Заметки агента: грабли и неочевидное

Новые пункты дописывай сверху. Формат: дата — факт — что делать.

- 2026-12-20 — **JetStream KV принимает в ключе только `[-/_=.a-zA-Z0-9]`**. Сырой `Idempotency-Key` из OpenAPI может быть любой строкой 1–200, поэтому в бакет пишем SHA-256 от `userID + key`.
- 2026-12-20 — **Gateway без `NATS_URL` не стартует**. Compose должен ждать healthy nats-1..3: бакет `IDEMPOTENCY` создаётся при старте, реплики как у `NATS_STREAM_REPLICAS`.
- 2026-12-20 — **OTLP exporter при пустом endpoint ходит на localhost:4318**, а не в no-op. Пока коллектора нет, `telemetry.Setup` ставит no-op, если не заданы `OTEL_TRACES_EXPORTER` и OTLP endpoint. Для отладки: `OTEL_TRACES_EXPORTER=console`.
- 2026-12-20 — **`otelpgx.NewTracer` снимает global TracerProvider в момент вызова**. `process.Main` должен вызвать `telemetry.Setup` до `postgres.Connect`.
- 2026-12-20 — **`otelriver` v0.12.0 в своём go.mod держит River v0.41.0**, но с нашим v0.51.3 собирается и пишет `river.insert_many`.
- 2026-12-20 — **River 004 и 006 нельзя в одной транзакции Postgres**: 004 добавляет enum `pending`, 006 строит по нему `IMMUTABLE` функцию. golang-migrate гоняет файл целиком в транзакции, поэтому каждая версия River — свой `NNNNNN_river_00N`.
- 2026-12-20 — **`make up` стартует content до `make migrate`**. Event pipeline ретраится, `/ping` не ждёт outbox. Иначе `compose up --wait` не дойдёт до migrate.
- 2026-12-20 — **JetStream stream с `Replicas: 3` на одном узле testcontainers не создаётся**. В тестах `EnsureStreams(..., 1)`, в compose `NATS_STREAM_REPLICAS=3`.
- 2026-12-20 — **sqlc видит все таблицы схемы**, включая River/outbox/inbox, и дописывает их в `sqlcgen/models.go`. После новой миграции нужен `make generate`.
- 2026-12-20 — **oapi-codegen не проверяет `securitySchemes`**. Gateway сам режет bearer в `httpapi.RequireAccessToken`. Публичные только три POST `/v1/auth/*` без `security: []` на logout/device.
- 2026-12-20 — **PEM в compose `environment: |`**. Identity читает `JWT_PRIVATE_KEY`, gateway — `JWT_PUBLIC_KEY`. Ключи draft, как пароли Postgres. Не логировать токен и ключ.
- 2026-12-20 — **e2e до R2 подписывает stub JWT** тем же private key (`PyJWT[crypto]`, `EdDSA`). Продуктовый login ещё `501`. Schemathesis больше не снимает `security`: в `call_and_validate` передаётся `Authorization`.
- 2026-12-20 — **Проверка JWT раньше bind**. `GET /v1/apartments/not-a-uuid` без токена даёт 401, не 400. Тесты 400/405/501 на защищённых путях шлют bearer.
- 2026-12-20 — **oapi-codegen не проверяет enum path-параметра `StoryId`**. `GET /v1/stories/taxes` доходит до хендлера и даёт 404 `story_not_found`, не 400. UUID в path проверяется на bind и даёт JSON 400.
- 2026-12-20 — **`mux.Handle("/", routes)` перехватывает `POST /ping`**, если `/ping` зарегистрирован как `GET /ping`. Регистрируй `/ping` без метода и сам отвечай 405 на остальные.
- 2026-12-20 — **ServeMux 404/405 пишет `text/plain`**. На gateway это перехватывает `httpapi.JSONErrors`; `Config.Wrap` нужен, чтобы покрыть ещё и `POST /ping`.
- 2026-12-20 — **gRPC тянет `golang.org/x/net`**. После добавления grpc v1.86.0 govulncheck поймал GO-2026-7051 в `x/net@v0.63.0`; чинится `go get golang.org/x/net@v0.64.0`.
- 2026-12-20 — **go-arch-lint glob `pkg/**` не матчит сам `pkg`**. Импорт `google.golang.org/grpc` и `github.com/google/uuid` требует vendor `in: [pkg, pkg/**]`. У pgx хватает `/**`, потому что импортируется `.../pgx/v5`.
- 2026-12-18 — **`t('key', 'fallback')` обходит типизацию ключей i18next**: срабатывает перегрузка с `defaultValue`. Значения по умолчанию не передавай, все строки держи в `ru.json`.
- 2026-12-18 — **В Node есть полный `Intl`**, поэтому обычные jest-тесты не заметят пропажу полифила Hermes. Тест plural-форм удаляет `Intl.PluralRules` и грузит i18n через `jest.isolateModules`. Динамический `import()` jest-expo не транспилирует, нужен `require`.
- 2026-12-18 — **`pnpm doctor` — встроенная команда pnpm 12**, она перекрывает одноимённый скрипт. expo-doctor запускай через `pnpm doctor:expo`. Встроенные команды: `pnpm help`.
- 2026-12-18 — **pnpm 12 пишет env-документ в lockfile**, если задан `packageManager`. GitHub dependency graph читает только первый документ и не видит зависимостей. Поэтому `pmOnFail: ignore` в `mobile/pnpm-workspace.yaml`. Если lockfile уже двухдокументный, восстанови его из git и сделай `pnpm install`: без изменений pnpm его не перепишет.
- 2026-12-18 — **pnpm 12 падает на неодобренных build-скриптах** (`ERR_PNPM_IGNORED_BUILDS`). Решение записывай в `allowBuilds` в `pnpm-workspace.yaml` (`pnpm approve-builds '!<pkg>'`), а не через интерактивный режим.
- 2026-12-18 — **RNTL 14 и `renderRouter`** асинхронные: `await render(...)`, `await renderRouter(...)`, `await fireEvent.press(...)`. Без `await` получишь «render function has not been called».
- 2026-12-18 — **Metro занимает 8081**, поэтому доменные сервисы в compose переехали на 18081–18092. Gateway остался на 8080.
- 2026-12-18 — **`expo start` создаёт `mobile/.gitignore`** с `expo-env.d.ts`, даже если корневой `.gitignore` его уже игнорирует. Файл закоммичен, иначе expo-cli будет пересоздавать его при каждом запуске.
- 2026-12-18 — **Скриншот при `Emulation.setDeviceMetricsOverride`** снимает всю панель браузера: справа от эмулируемых 390 px остаётся белое поле. Это не баг вёрстки; ширину проверяй через `innerWidth`.
- 2026-12-18 — **Xcode на машине нет** (только Command Line Tools), поэтому `simctl` недоступен. UI проверяется через Expo web.

- 2026-12-17 — **Не передавай сигнальный ctx в `http.Server.BaseContext`.** По SIGTERM он отменяет запросы в полёте, и graceful shutdown перестаёт быть мягким. Регрессию ловит `TestShutdownLetsInFlightRequestFinish`.
- 2026-12-17 — **Между `make up` и `make migrate`** `content` уже healthy, но `GET /v1/stories` на gateway отвечает 500 (таблицы нет). Порядок в CI и в `check-all` — up, migrate, e2e. Миграции при старте сервиса — кандидат в R1.
- 2026-12-20 — **`content` после R1.1 не отдаёт `/v1/stories` по HTTP**: ответ 404 от ServeMux. Читать сторис нужно с gateway `:8080`. gRPC content слушает `:9090` только в compose-сети.
- 2026-12-20 — **Пути вне спецификации** на gateway (`/v1/stories/`) отдают JSON `Error` с `code=not_found`. Доменный HTTP по-прежнему только `/ping`.
- 2026-12-17 — **Интеграционные подтесты** изолированы транзакцией с rollback (`inTx`): один контейнер на пакет, без зависимости от порядка.
- 2026-12-17 — **Путь к репозиторию содержит пробел** (`project seminar`). В shell пути всегда бери в кавычки. В Makefile используй только относительные пути: `dir` и `patsubst` режут по пробелам. golang-migrate в тестах читает файлы через `iofs`, а не через `file://` URL.
- 2026-12-17 — **MinIO больше не публикует образы** (archived 2026, `quay.io` отвечает 401). В compose вместо него RustFS (`rustfs/rustfs:1.0.7`), сервис называется `s3` (ADR 0006).
- 2026-12-17 — **go-arch-lint `deepScan`** принимает внедрение адаптера в use case за зависимость `app → adapters`. Он выключен, проверяются только импорты.
- 2026-12-17 — **go-arch-lint** требует у каждого компонента хотя бы один `mayDependOn`, поэтому у `domain` стоит `[domain]`.
- 2026-12-17 — **schemathesis** генерирует негативный случай «нет `Authorization`», потому что в спецификации стоит `bearerAuth`. С R1.3 gateway отвечает на него `401`, обход `security` в `test_contract.py` снят.
- 2026-12-17 — **golangci-lint `noctx`** требует `httptest.NewRequestWithContext` и `net.ListenConfig` даже в тестах. Это сделано намеренно, отключать не нужно.
- 2026-12-17 — **sqlc** понимает формат golang-migrate и сам пропускает `*.down.sql`. В CI sqlc запускается через `go run …@v1.31.1` (около 50 с, нужен cgo), локально — бинарник из brew.
- 2026-12-17 — **actionlint 1.7.12** не знает раннер `ubuntu-26.04`, поэтому в workflows стоит `ubuntu-latest`.
- 2026-12-17 — **astral-sh/setup-uv** не публикует плавающий тег `v10`, поэтому action закреплён по SHA с комментарием версии.
- 2026-12-17 — **На remote есть ветка `main`** с одним «first commit». Trunk — `master`, `main` подлежит удалению (с разрешения).
