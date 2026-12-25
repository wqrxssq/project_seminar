# ExecPlan: вход по коду, сессия, выход, устройство

- Ветка: `feat/mobile-login-session`
- База: `feat/mobile-data-scaffold` @ `a6fab63` (открытый PR #44). Не от `master`: M1 ещё не влит.
- Шаг roadmap: M2
- Статус: done
- Требования: ADR 0011 (OTP, сессии, устройства), `30-mobile.mdc`, OpenAPI тег `auth`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Неавторизованный пользователь видит вход по телефону и одноразовому коду. После верного кода клиент сохраняет сессию, вызывает `PUT /v1/me/devices` с IANA timezone и показывает заглушку «вошли». Выход отзывает текущую сессию и возвращает на вход. Сторис и квартиры — M3 и M4, их не делаем.

## Контекст

- M1 на этой базе: orval-клиент, `apiFetch` (bearer, Idempotency-Key, один refresh после 401), SecureStore / localStorage, zustand `unknown | signedOut | signedIn`, Query в `_layout`.
- Verifier M1: публичный `POST /v1/auth/sessions` с неверным кодом отвечает 401, и mutator сейчас запускает refresh. Неверный код не должен обновлять и не должен стирать сессию. Сначала падающий тест, потом правка.
- API: `POST /v1/auth/codes` `{ phone E.164 }` → 202; `POST /v1/auth/sessions` `{ phone, code }` → 200 Session, нужен Idempotency-Key, неверный код 401; `DELETE /v1/auth/sessions/current` → 204; `PUT /v1/me/devices` `{ platform: ios|android, push_token, timezone? }` → 204.
- OTP (ADR 0011): 6 цифр, TTL 5 мин, 5 ошибок, cooldown 60 с. Повторный запрос кода в cooldown всё равно 202 и SMS не шлёт.
- Код в локальном стеке только в логе identity: JSON `msg=dev sms dispatched`. Публичного HTTP для кода нет.
- OpenAPI `platform` только `ios|android`. Expo web — ни то ни другое. Настоящий push-токен — M16. В M2 timezone берём с устройства; на web — контрактная платформа и stub `push_token`, не APNs/FCM. `expo-notifications` не ставим.
- Формы: react-hook-form + zod (`30-mobile.mdc`). Версии на 2026-12-25: `react-hook-form` 7.94.0, `zod` 4.6.7, `@hookform/resolvers` 7.0.29 (peer zod 4).
- Timezone: `Intl.DateTimeFormat().resolvedOptions().timeZone` (задача разрешает Intl или Expo API SDK 58). `expo-localization` не нужен: продукт только на русском (ADR 0007). Если значение не проходит pattern OpenAPI — `UTC`.
- Защита маршрутов: Expo Router `Stack.Protected` (документация SDK 58). Пока `status === 'unknown'`, стек не рисуем.
- Телефон между экранами не кладём в URL: модульное состояние фичи входа.
- UI-проверка: Expo web 390×844, код из `docker compose -p kvartirnik logs identity`. Xcode нет.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan этого пункта — проверка: файл на месте, шаги проверяемые.
- [x] 2. Падающий тест: 401 на `createSession` не вызывает refresh и не чистит сессию. Затем правка mutator: публичные `/v1/auth/codes`, `/v1/auth/sessions`, `/v1/auth/sessions/refresh` не refresh. Проверка: `pnpm -C mobile check`.
- [x] 3. Поставить `react-hook-form`, `zod`, `@hookform/resolvers`. Проверка: `pnpm -C mobile check`, `pnpm -C mobile doctor:expo`.
- [x] 4. Экраны входа, кода, заглушка после входа, выход, `PUT /v1/me/devices` с timezone. Строки в `ru.json`. Проверка: `pnpm -C mobile check`.
- [x] 5. Тесты RNTL: запрос кода, неверный код, успех пишет сессию, выход чистит сессию, PUT устройства с timezone. Навигация: без сессии виден вход. Проверка: `pnpm -C mobile check`.
- [x] 6. Документация: `architecture.md`, `notes.md`. Roadmap M2 не отмечать.
- [x] 7. Стек, Expo web, скриншот сценария вход → код из лога → выход. `pnpm -C mobile doctor:expo`, `export:web`. `make -C backend check`. После проверки `docker compose -p kvartirnik down`.

## Приёмка

- Неверный код: 401, без refresh, сессия на месте, на экране русская ошибка.
- Успешный вход: токены сохранены, PUT устройства с timezone, видна заглушка «вошли».
- Выход: локальная сессия очищена, снова форма входа.
- Без сессии `/` показывает вход, не домашнюю заглушку.
- Скриншот Expo web 390×844. Телефон и токен не логируются.

## Progress

- [x] 2026-12-25 15:40 — ресёрч: M1 mutator, OpenAPI auth, Expo SDK 58 `Stack.Protected`, npm `react-hook-form@7.94.0`, `zod@4.6.7`. Ветка `feat/mobile-login-session` от `feat/mobile-data-scaffold` @ a6fab63.
- [x] 2026-12-25 15:45 — шаг 1, коммит `docs(plans): add m2 login session execplan`.
- [x] 2026-12-25 15:50 — шаг 2, коммит `fix(mobile): skip refresh when public auth returns 401`.
- [x] 2026-12-25 15:55 — шаг 3, `react-hook-form@7.94.0`, `zod@4.6.7`, `@hookform/resolvers@7.0.26`.
- [x] 2026-12-25 16:10 — шаги 4–5, экраны, устройство, тесты: `pnpm -C mobile check` 26 тестов.
- [x] 2026-12-25 16:15 — шаг 6, `architecture.md` и `notes.md`.
- [x] 2026-12-25 15:47 — шаг 7, Expo web 390×844: вход, код из лога identity, заглушка, выход, повторный вход, reload сохраняет сессию. `pnpm -C mobile check` 26 тестов, `doctor:expo` 20/20, `export:web`, `make -C backend check`.

## Surprises & Discoveries

- Повторный `POST /v1/auth/codes` в cooldown 60 с отвечает 202 и новый код не шлёт. Для UI-проверки нужен уникальный номер.
- Cooldown на клиенте отдельным HTTP-кодом не виден.
- `Stack.Protected` без `redirectTo` оставляет пустой экран вместо `/sign-in`.
- Локальный `.expo/types/router.d.ts` не знал `/sign-in` и `/verify`, пока не вызвали `expo customize tsconfig.json`.
- `@hookform/resolvers@7.0.29` вышел меньше суток назад; pnpm добавил `minimumReleaseAgeExclude`. Взят `7.0.26`.

## Decision Log

- 2026-12-25 — timezone через `Intl`, без `expo-localization`: ADR 0007 уже отказался от пакета для языка, Intl даёт IANA-имя.
- 2026-12-25 — web: `platform=ios`, `push_token=web-ui-stub`. Native до M16: настоящая платформа и stub `m2-native-stub`. Не APNs/FCM.
- 2026-12-25 — формы: react-hook-form 7.94.0 + zod 4.6.7 + `@hookform/resolvers` 7.0.26. Отдельный ADR не нужен: стек уже в `30-mobile.mdc`.
- 2026-12-25 — маршруты: `/sign-in`, `/verify`, `/` только для signedIn. Телефон не в query.
- 2026-12-25 — `@hookform/resolvers` 7.0.26, не 7.0.29: свежий патч не проходит pnpm minimumReleaseAge.
- 2026-12-25 — `Stack.Protected` с `redirectTo`: без него signed-out `/` не открывает вход.

## Outcomes & Retrospective

Сделано: вход по телефону и OTP, сессия переживает reload, выход, `PUT /v1/me/devices` с timezone. Публичный 401 на неверном коде больше не запускает refresh. Живая проверка на Expo web: код читали из `docker compose -p kvartirnik logs identity` (`msg=dev sms dispatched`). На web устройство записалось как `platform=ios`, `timezone=Europe/Moscow`, stub `web-ui-stub`. Сторис и квартиры не трогали: это M3 и M4. Настоящий push-токен — M16. Roadmap M2 остаётся `[ ]` до merge. Открытый PR: https://github.com/wqrxssq/project_seminar/pull/45. Verifier PASS.
