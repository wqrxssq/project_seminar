# ExecPlan: каркас мобильного клиента на Expo

- Ветка: `feat/mobile-scaffold`
- Шаг roadmap: M0
- Статус: done (смержен в #3)
- Требования: NFR-12 (одинаково на iOS и Android), ADR 0004, правила `30-mobile.mdc`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

В `mobile/` появляется приложение на Expo SDK 58 с Expo Router, строгим TypeScript, ESLint и Prettier, русской локализацией через i18next и токенами темы. Его можно запустить в web, iOS и Android. Одна команда `pnpm -C mobile check` прогоняет typecheck, lint, format и тесты. Та же проверка идёт в CI отдельным job и в lefthook. На главном экране — название продукта и описание; первая настоящая фича («Сторис») — шаг M1.

## Контекст

- ADR 0004 (Expo) и 0007 (стек клиента), правила `.cursor/rules/30-mobile.mdc` (структура `src/`), `40-ui-verification.mdc` (скриншот через Expo web).
- Xcode на машине нет, поэтому UI проверяется только через Expo web в браузере IDE. Node 26 и pnpm 12 ставятся через brew.
- Палитра взята из `one_pager/one-pager.html`: `#1c2b2a` для текста, `#3e514e` для вторичного текста, `#c9d2cc` для рамок, `#f4f1ea` для фона, `#fffcf8` для поверхностей.
- Шаблон `create-expo-app` (SDK 58) уже даёт `src/app`, typed routes, React Compiler и TypeScript `~6.0`. Демо-компоненты шаблона удалены.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. Каркас `mobile/` из шаблона SDK 58 без демо: `app.json` (имя, slug, scheme `kvartirnik`, web `single`), `_layout`, `index`, `+not-found`. Проверка: expo-doctor 20/20, `expo export --platform web`.
- [x] 2. Качество: `tsconfig` (`strict`, `noUncheckedIndexedAccess`), ESLint flat (`eslint-config-expo` + `eslint-config-prettier`, запрет `any` и hex вне токенов), Prettier, jest-expo. Проверка: `pnpm check`. Намеренные ошибки (тип, индекс без проверки, `any`, hex, формат) ловятся.
- [x] 2a. Host-порты доменных сервисов в compose переехали на 18081–18092: Metro нужен 8081. Проверка: `make up migrate ping e2e` — 19 passed.
- [x] 3. Токены, i18n (типизированные ключи, `intl-pluralrules`), `shared/ui`, экраны в `features/`. Проверка: 11 тестов. Без `_many` падают 3 теста, опечатка в ключе ломает `tsc`. Скриншоты Expo web 390×844.
- [x] 4. CI-job `mobile`, Dependabot npm (без пакетов SDK), lefthook. Проверка: actionlint; хуки на файле с плохим форматом; CI-сценарий в чистом клоне.
- [x] 5. Документация: ADR 0007, `architecture.md`, `testing.md`, `workflow.md`, `notes.md`, README, AGENTS.
- [x] 6. verifier + `make -C backend check` + `pnpm -C mobile check`. Вердикт PASS, замечания исправлены (см. Outcomes).

## Приёмка

- `pnpm -C mobile install --frozen-lockfile && pnpm -C mobile check` — зелёный.
- `pnpm -C mobile doctor:expo` — 20/20.
- `pnpm -C mobile web` → `http://localhost:8081`: «Квартирник» на русском. `/nope` показывает «Такой страницы нет», ссылка «На главную» (44 px) ведёт на `/`.

## Progress

- [x] 2026-12-18 01:10 — шаг 1, коммит `feat(mobile): scaffold expo sdk 58 app with expo router`.
- [x] 2026-12-18 01:20 — шаг 2, коммит `build(mobile): add strict typescript, eslint, prettier and jest`.
- [x] 2026-12-18 01:35 — шаг 2a, коммит `build(compose): move domain host ports off metro's 8081`.
- [x] 2026-12-18 01:45 — шаг 3, коммит `feat(mobile): add theme tokens, russian i18n and home screen`.
- [x] 2026-12-18 01:55 — шаг 4, коммиты `ci(mobile): ...` и `fix(mobile): run expo-doctor instead of pnpm's builtin doctor`.
- [x] 2026-12-18 02:05 — шаг 5, документация.
- [x] 2026-12-18 02:30 — verifier: PASS. Исправлены его замечания, коммит `fix(mobile): ...`.

## Surprises & Discoveries

- `@react-native/metro-config` разъезжался с React Native: peer `*` у `react-native-worklets` тянул 0.89.1. Закреплён через `overrides`.
- pnpm 12 падает на неодобренном build-скрипте `@parcel/watcher`. Решение записано в `allowBuilds`.
- ESLint 10 ломает peers плагинов `import` и `react` в `eslint-config-expo`; `expo lint` сам ставит `^9`.
- В RNTL 14 и `renderRouter` рендер асинхронный.
- Metro и identity в compose оба хотели порт 8081.
- `packageManager` в pnpm 12 добавляет в lockfile env-документ, и GitHub dependency graph перестаёт видеть зависимости. Обход — `pmOnFail: ignore`.
- `pnpm doctor` — встроенная команда pnpm, она перекрыла скрипт. Нашлось при имитации CI в чистом клоне.

Подробности — в `.cursor/docs/notes.md`.

## Decision Log

- 2026-12-18 — вместо вкладок пока одна главная страница: разделы и навигация между ними — продуктовое решение, их добавят M1 и следующие шаги.
- 2026-12-18 — TypeScript `~6.0`, а не 7: SDK 58 закрепляет 6.0.
- 2026-12-18 — web `output: single` (SPA): веб-клиента в продукте нет (NG-5), web нужен для проверки UI агентом.
- 2026-12-18 — `userInterfaceStyle: light`: тёмной темы в требованиях нет, непроверенную палитру не добавляем.
- 2026-12-18 — `expo-localization` не нужен: продукт только на русском.
- 2026-12-18 — двигаем порты бэкенда, а не Metro: на 8081 рассчитаны `adb reverse`, dev build и документация RN. Доменные host-порты нужны только для `make ping`.
- 2026-12-18 — `mobile/` — отдельный pnpm-проект без корневого workspace (ADR 0007).
- 2026-12-18 — иконки и сплэш пока из шаблона Expo; bundle id и EAS — в M4 вместе с аккаунтами магазинов.

## Outcomes & Retrospective

Каркас готов. Зелёные: `pnpm check` (12 тестов), expo-doctor 20/20, web-export в чистом клоне, `make -C backend check`, vuln, integration и e2e (19 passed) на новых портах, actionlint.

Verifier прошёл с вердиктом PASS. По его замечаниям сделано:

- тест полифила: без `intl-pluralrules` теперь падает с «5 квартиры»;
- Dependabot: SDK-пакеты перечислены явно, чтобы `expo-doctor` обновлялся; мажорные версии jest и `@types/jest` закреплены;
- ESLint: hex ловится и в template literal; `react/jsx-no-literals` запрещает текст прямо в JSX;
- у ссылки на 404 появился `minWidth` 44.

Осталось сознательно:

- `t()` с `defaultValue` обходит типизацию (записано в notes);
- hex в `app.json` дублирует токен: JSON не умеет импортировать, `app.config.ts` пока не нужен.

Что улучшить: имитацию CI в чистом клоне стоит делать до первого коммита CI — она нашла конфликт `pnpm doctor`.

PR #3 смержен в `master` 2026-12-19.
