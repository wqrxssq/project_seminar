# 0015. Клиент API из OpenAPI: orval и fetch

- Статус: accepted
- Дата: 2026-12-25
- Заменяет выбор генератора в 0004

## Контекст и проблема

ADR 0004 выбрал Expo и назвал генерацию клиента `openapi-typescript` + `openapi-fetch`. С 2026-09-19 `openapi-typescript` в maintenance: обновлений нет, peer TypeScript `^5.x`. В `mobile/` стоит TypeScript `~6.0.3` (ADR 0007). Контракт — `backend/api/openapi.yaml`. Правила требуют `pnpm gen:api` и падение CI при drift. TanStack Query остаётся обёрткой над серверными данными: хуки генератора не нужны.

Проверено 2026-12-25: генерация по текущему `openapi.yaml` и `pnpm typecheck` на TypeScript 6.0.3.

## Рассмотренные варианты

1. Оставить `openapi-typescript` 7.13.0 — maintenance, peer `^5.x`, TS 6 официально не поддержан.
2. Форк `openapi-typesafe` — слишком новый, отдельная экосистема вместо одного генератора.
3. `@hey-api/openapi-ts` 0.99.0 — ещё pre-1.0, документация просит пинить из-за ломающих релизов.
4. `kubb` 5.43.0 и `swagger-typescript-api` 13.15.0 — живые, но хуже стыкуются с fetch-mutator без лишнего runtime.
5. `orval` 8.55.0, `client: 'fetch'`, свой mutator, без клиента `react-query`.

## Решение

Выбран вариант 5.

- Версия закреплена: `orval@8.55.0`. Скрипт `pnpm gen:api`.
- `client: 'fetch'`: нативный fetch, без axios. Клиент по умолчанию у orval — axios, его не используем.
- Хуки Query orval не генерирует: экраны вызывают функции клиента через TanStack Query.
- Mutator `apiFetch` в `src/api/mutator.ts` ставит base URL, bearer, `Idempotency-Key` и один refresh после 401.
- Выход: `mobile/src/api/generated/`. Файлы коммитятся, руками не правятся.
- Base URL в generated — runtime `getApiBaseUrl()` из `EXPO_PUBLIC_API_URL`.

### Последствия

- Хорошо:
  - клиент собирается на TypeScript 6.0.3;
  - нет runtime-зависимости HTTP-клиента;
  - CI сравнивает generated с спецификацией.
- Плохо:
  - orval тянет esbuild, в pnpm 12 нужен `allowBuilds.esbuild`;
  - generated многофайловый (`tags-split`), diff большой при смене контракта.

### Как проверяется

- `pnpm -C mobile gen:api && git diff --exit-code -- mobile/src/api/generated`
- CI job `mobile` гоняет ту же проверку.
- `pnpm typecheck` включает generated.

## Источники

- https://github.com/openapi-ts/openapi-typescript/issues/2874
- https://orval.dev/docs/guides/fetch/
- https://www.npmjs.com/package/orval
