# ExecPlan: каркас данных мобильного клиента

- Ветка: `feat/mobile-data-scaffold`
- База: после merge #43 перебазирован на `origin/master` (`9c7f572`). Открытый PR [#44](https://github.com/wqrxssq/project_seminar/pull/44).
- Шаг roadmap: M1
- Статус: done
- Требования: ADR 0004 (генератор устарел), `30-mobile.mdc`, OpenAPI `backend/api/openapi.yaml`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Приложение умеет ходить в gateway типизированным клиентом из `openapi.yaml`, кэшировать серверные данные через TanStack Query, хранить токены сессии и один раз обновлять access JWT после 401. Экранов входа, сторис и квартир ещё нет: это M2–M4. Главный экран M0 не меняется.

## Контекст

- M0 уже влит: Expo SDK 58, Router, i18n, theme. Нет generated client, Query и сессии.
- ADR 0004 называет `openapi-typescript` + `openapi-fetch`. Пакет с 2026-09-19 в maintenance, peer TypeScript `^5.x`, в приложении `~6.0.3`. Ставить его нельзя. Новый ADR 0015 заменяет выбор генератора; принятый 0004 не переписываем, кроме статуса, если решение целиком снято. Здесь снимается только генератор — 0004 остаётся accepted, 0015 ссылается на него.
- Кандидат после проверки 2026-12-25: orval 8.55.0, `client: 'fetch'`, без react-query хуков. Генерация по `openapi.yaml` и `tsc` на месте — условие выбора.
- Правила: TanStack Query для серверных данных, токены в `expo-secure-store`, `pnpm gen:api`, CI падает при drift generated.
- `SecureStore.isAvailableAsync()` истинно только на Android и iOS. Проверка UI — Expo web, нужен документированный fallback.
- Access JWT живёт 15 минут. Refresh: `POST /v1/auth/sessions/refresh`. Небезопасный повтор несёт тот же `Idempotency-Key`.
- Gateway без CORS. Expo web на `:8081` иначе не достучится до `:8080`. Продуктового веб-клиента нет (NG-5); CORS только для localhost, чтобы агент и M2 могли вызвать API из web.
- База URL: `EXPO_PUBLIC_API_URL`, локально `http://localhost:8080`. Секретов в `EXPO_PUBLIC_*` нет.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan этого пункта — проверка: файл на месте, шаги проверяемые.
- [x] 2. ADR 0015: orval 8.55.0 + fetch, без хуков Query. Проверка: генерация `pnpm gen:api` и `pnpm typecheck`.
- [x] 3. `gen:api`, pin orval, generated в `src/api/generated/`. Проверка: `pnpm typecheck`, повторный `gen:api` без diff.
- [x] 4. Query, secure-store + web fallback, mutator: bearer, Idempotency-Key, refresh один раз. Проверка: `pnpm check`, unit-тесты refresh на mock fetch.
- [x] 5. CI: `pnpm gen:api && git diff --exit-code` по generated. CORS localhost на gateway. Проверка: actionlint; `make -C backend check`.
- [x] 6. Документация: `architecture.md`, `notes.md`, при необходимости `30-mobile.mdc`. Roadmap M1 не отмечать.
- [x] 7. `pnpm -C mobile check`, `doctor:expo`, `export:web`; `make -C backend check-all` если трогали gateway/CI. Скриншот только если UI изменился.

## Приёмка

- `pnpm -C mobile gen:api && git diff --exit-code -- mobile/src/api/generated` — пустой diff.
- `pnpm -C mobile check` зелёный; тест refresh: 401 → один refresh → повтор исходного запроса.
- CI job `mobile` падает, если generated разошёлся со спецификацией.
- Токены не логируются. На web сессия может жить в fallback-хранилище.
- Главный экран без нового UI. QueryProvider в `_layout` допустим.

## Progress

- [x] 2026-12-25 15:20 — ресёрч: orval 8.55.0 сгенерировал клиент из `openapi.yaml`, `pnpm typecheck` зелёный на TypeScript 6.0.3. Ветка `feat/mobile-data-scaffold` от `docs/plans-roadmap-detail` @ 99dbd54.
- [x] 2026-12-25 15:25 — шаг 1, коммит `docs(plans): add m1 data scaffold execplan`.
- [x] 2026-12-25 15:30 — шаг 2, ADR 0015, коммит `docs(adr): choose orval fetch client from openapi`.
- [x] 2026-12-25 15:40 — шаг 3, `pnpm gen:api`, generated в `src/api/generated/`, коммит `feat(mobile): generate fetch client from openapi`.
- [x] 2026-12-25 16:10 — шаг 4, Query, SecureStore + web fallback, refresh, коммит `feat(mobile): add query client and session refresh`.
- [x] 2026-12-25 16:40 — шаг 5, CORS localhost на gateway (`feat(gateway): allow localhost origins for expo web`) и CI drift (`ci(mobile): fail when generated api client drifts`).
- [x] 2026-12-25 16:50 — шаг 6, документация, коммит `docs(mobile): describe generated client and session storage`. Concurrent refresh покрыт тестом `test(mobile): share one refresh across concurrent 401s`.
- [x] 2026-12-25 17:05 — шаг 7: `pnpm gen:api` без diff, `pnpm check` (18 тестов), `doctor:expo` 20/20, `export:web`, actionlint, `make -C backend check-all` (152 e2e). Главный экран не менялся, скриншот не нужен.

## Surprises & Discoveries

- pnpm 12 после добавления orval падает с `ERR_PNPM_IGNORED_BUILDS`: у esbuild есть postinstall. Нужно `allowBuilds.esbuild: true`.
- orval по умолчанию ставит axios; без явного `client: 'fetch'` клиент потянет лишнюю зависимость.
- lefthook `mobile-lint` гоняет ESLint по staged generated: ignore даёт warning, `--max-warnings 0` валит хук. Нужен exclude `generated/*` и `generated/**`.
- Повтор после refresh должен заново читать access из хранилища, иначе уходит старый bearer.
- `POST /v1/auth/sessions/refresh` в OpenAPI без обязательного `Idempotency-Key`; `POST /v1/auth/sessions` ключ требует.
- Первый `check-all` после холодного `compose up` дал два e2e 500 (`DeadlineExceeded` на passport/content). Повтор на прогретом стеке и второй полный `check-all` зелёные. CORS к этому не относится: позже те же маршруты отвечали.

## Decision Log

- 2026-12-25 — генератор orval 8.55.0, `client: 'fetch'`, без хуков react-query: пакет живой, fetch без runtime-зависимости, mutator закрывает bearer/refresh/Idempotency-Key, вывод типизируется на TS 6.0.3. ADR 0015.
- 2026-12-25 — не брать `openapi-typescript`: maintenance и peer `^5.x`. Не брать `@hey-api/openapi-ts` 0.99: ещё pre-1.0. kubb и swagger-typescript-api запасные, если orval не соберётся — собрался.
- 2026-12-25 — TanStack Query оборачивает сгенерированные fetch-функции; хуки orval не генерируем.
- 2026-12-25 — CORS на gateway для origin `http://localhost:*` и `http://127.0.0.1:*`: иначе Expo web не вызовет API. Metro proxy не нужен.
- 2026-12-25 — web fallback токенов: `localStorage`, иначе память процесса (jest). SecureStore только когда `Platform.OS` не web и `isAvailableAsync()`.
- 2026-12-25 — refresh в mutator идёт сырым `fetch`, чтобы 401 на refresh не запускал второй refresh.

## Outcomes & Retrospective

Сделано: ADR 0015 (orval 8.55.0, fetch), `pnpm gen:api`, generated в `src/api/generated/`, TanStack Query, SecureStore + web fallback, refresh после 401, CI drift, CORS localhost на gateway. Экраны входа и сторис не трогали. Roadmap M1 остаётся `[ ]` до merge. Открытый PR: https://github.com/wqrxssq/project_seminar/pull/44. Verifier PASS.
