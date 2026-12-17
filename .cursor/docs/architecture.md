# Архитектура — как устроен код

Предметная архитектура (домены, события, синхронные вызовы) описана в `docs/c4.md`. Здесь — как это разложено в коде. Решения: ADR 0001 и 0005.

## Процессы

- 13 бинарников `cmd/<svc>`, один `Dockerfile` (`--build-arg SERVICE=<svc>`), один `go.mod`.
- `platform/process.Main` даёт JSON-логи с полем `service`, завершение по SIGINT/SIGTERM и подкоманду `healthcheck`. Образы собраны `FROM scratch`, поэтому Docker HEALTHCHECK вызывает сам бинарник.
- `platform/httpserver` даёт `GET /ping`, таймауты и graceful shutdown. Маршруты домена подключаются через `Config.Routes`.
- Пока домен не реализован, сервис запускается как `process.PingOnly("<svc>")`.

## Слои сервиса (эталон — `internal/content`)

```
internal/content/content.go                     Config (env), Run: собирает граф зависимостей
internal/content/internal/domain/story.go       StoryID, Story, Deck (инвариант «ровно 4»), ErrXxx
internal/content/internal/app/ports.go          StoryRepository
internal/content/internal/app/list_stories.go   use case: Handle(ctx)
internal/content/internal/app/get_story.go      use case: Handle(ctx, rawID), неизвестный id -> ErrStoryNotFound
internal/content/internal/adapters/postgres/    queries/*.sql -> sqlcgen/ (sqlc), Repository
internal/content/internal/adapters/httpapi/     oapi-codegen.yaml -> api.gen.go, Server (StrictServerInterface)
migrations/content/000002_stories.up.sql        таблица + CHECK-и инварианта + сид
```

Поток запроса: `httpserver` → `httpapi.Server` (DTO) → `app.ListStories` → порт `StoryRepository` → `postgres.Repository` (sqlc) → `domain.NewDeck` проверяет инвариант → ответ.

## Рецепт: новый use case

1. Если нужно новое правило, добавь тест в `domain/*_test.go`, затем само правило.
2. Создай `app/<verb>_<noun>.go` со структурой, `New...` и `Handle`. Если нужен новый метод порта, добавь его в `ports.go`. Тест с fake-портом — в `app/*_test.go`.
3. Адаптеры:
   - SQL: допиши `queries/*.sql`, запусти `make generate`, реализуй метод в `Repository`, напиши интеграционный тест;
   - HTTP: правь `api/openapi.yaml`, запусти `make generate`, реализуй метод `StrictServerInterface` и тест через `httptest`.
4. Подключи use case в корне сервиса (`<svc>.go`).
5. Допиши e2e: `backend/tests/e2e/test_<tag>.py`, а в `IMPLEMENTED` в `test_contract.py` добавь новый тег.
6. Прогони `make check`, `make test-integration`, `make up migrate e2e`.

## Рецепт: оживить сервис-заглушку

1. `internal/<svc>/<svc>.go` — `const Name`, `Config`, `Run` (скопируй структуру из `content`).
2. `internal/<svc>/internal/{domain,app,adapters}`.
3. В `cmd/<svc>/main.go` замени `process.PingOnly(...)` на `process.Main(<svc>.Name, <svc>.Run)`.
4. Новая миграция в `migrations/<svc>/` и новый блок в `sqlc.yaml`.
5. Внешней библиотеке нужен свой vendor в `.go-arch-lint.yml`, иначе `make arch` упадёт.

## Мобильный клиент (`mobile/`)

ADR 0004 и 0007, правила `30-mobile.mdc`. Отдельный pnpm-проект, с бэкендом связан только через `openapi.yaml`.

```
src/app/_layout.tsx                        корневой Stack; первым импортирует shared/i18n
src/app/index.tsx, +not-found.tsx          тонкие роуты: export default экрана из features
src/features/<f>/screens/*-screen.tsx      экраны фичи
src/features/<f>/__tests__/                RNTL: ищем по роли и подписи
src/shared/theme/tokens.ts                 цвета, отступы, типографика, minTouchTarget
src/shared/i18n/{index.ts,ru.json}         i18next-инстанс, ключи типизированы через i18next.d.ts
src/shared/ui/{screen,text,card}.tsx       примитивы поверх токенов
src/__tests__/navigation.test.tsx          renderRouter с настоящим _layout
```

Рецепт нового экрана:

1. Строки добавь в `ru.json`; plural-формы — `_one`, `_few`, `_many`, `_other`.
2. Экран положи в `features/<f>/screens/`, собирай его из `shared/ui` и токенов.
3. Роут в `src/app/` — одна строка `export default`.
4. Тест: render, затем `getByRole` и `getByText`. Для переходов — `renderRouter` в `src/__tests__/`.
5. Прогони `pnpm check`, сними скриншот Expo web 390×844 (`40-ui-verification.mdc`).

Порты: Metro и Expo web слушают 8081, gateway — 8080, доменные сервисы — 18081–18092.

## Что ещё не построено

Порядок постройки — в `.cursor/plans/roadmap.md`:

- gateway и маршрутизация;
- gRPC (buf);
- JWT;
- outbox/inbox и River;
- NATS;
- S3-presign;
- OpenTelemetry.

Каждый пункт сначала появляется в `platform/`, потом в сервисе.
