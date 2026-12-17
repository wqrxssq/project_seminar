# 0007. Стек и инструменты мобильного клиента

- Статус: accepted
- Дата: 2026-12-18

## Контекст и проблема

ADR 0004 выбрал Expo, но оставил открытыми конкретные версии, менеджер пакетов, тесты, i18n и CI. Каркас `mobile/` (roadmap M0) фиксирует их, чтобы следующие шаги не спорили заново. Версии проверены 2026-12-18 через `npm view` и `git ls-remote`.

## Рассмотренные варианты

1. Шаблон `create-expo-app` SDK 58 со своими настройками качества поверх.
2. Шаблон `blank-typescript` и ручная сборка Expo Router.
3. Монорепозиторий pnpm workspace в корне с `mobile/` как пакетом.

## Решение

Выбран вариант 1: шаблон SDK 58 уже даёт `src/app`, typed routes и React Compiler, а `mobile/` остаётся отдельным pnpm-проектом. Корневой workspace не нужен: общего JS-кода с бэкендом нет, а клиент API генерируется из `openapi.yaml`.

| Задача | Выбор | Почему |
|---|---|---|
| Платформа | Expo SDK 58 (React Native 0.88, React 19.3), Expo Router 58 | Последний stable SDK |
| Node, пакеты | Node 26 (`mobile/.node-version`), pnpm 12 (`packageManager`) | LTS; pnpm — по правилам проекта |
| TypeScript | `~6.0` (закреплён SDK), `strict` и `noUncheckedIndexedAccess` | TypeScript 7 SDK 58 не поддерживает: `expo install --check` требует 6.0 |
| Линт | ESLint 9, `eslint-config-expo/flat`, `eslint-config-prettier` | Плагины `import` и `react` внутри конфига Expo не поддерживают ESLint 10; `expo lint` сам ставит `^9` |
| Формат | Prettier отдельной командой (`format:check`) | Без `eslint-plugin-prettier`: две проверки быстрее и понятнее одной смешанной |
| Тесты | jest 30, `jest-expo`, React Native Testing Library 14, `expo-router/testing-library` | Официальный путь Expo; в RNTL 14 и `renderRouter` рендер асинхронный |
| i18n | i18next 27, react-i18next 18, `intl-pluralrules` | Типизированные ключи из `ru.json`; в Hermes нет `Intl.PluralRules`, без полифила работают только `_one` и `_other` |
| Тема | `src/shared/theme/tokens.ts`, палитра one-pager | ESLint запрещает hex-литералы вне токенов |
| Web | `react-native-web`, `web.output: single` | Веб-клиента нет (NG-5), web нужен только для проверки UI агентом |

Настройки pnpm (`mobile/pnpm-workspace.yaml`):

- `pmOnFail: ignore` — lockfile остаётся одним YAML-документом. Если в нём есть env-документ pnpm 12, dependency graph GitHub не видит зависимостей, и security-алерты молчат (pnpm/pnpm#13805). Версию pnpm в CI задаёт `packageManager`.
- `overrides` для `@react-native/metro-config` — та же линия, что у `react-native`. Peer `*` у `react-native-worklets` иначе тянет более новую версию.
- `allowBuilds: '@parcel/watcher': false` — у пакета есть готовые бинарники; pnpm 12 без явного решения падает на установке.

### Последствия

- Хорошо:
  - одна команда `pnpm check` локально, в lefthook и в CI;
  - Dependabot не трогает пакеты SDK по одному, их обновляет `pnpm expo install --fix` при переходе на новый SDK;
  - security-алерты по `mobile/` работают.
- Плохо:
  - ESLint 9 помечен как deprecated, переход на 10 ждёт `eslint-config-expo`;
  - pnpm не переключается на версию из `packageManager` сам: локально нужен pnpm 12 (`brew install pnpm`).

### Как проверяется

- CI-job `mobile`: `pnpm install --frozen-lockfile`, `pnpm check`, `pnpm doctor:expo` (expo-doctor), `pnpm export:web`.
- lefthook: prettier, eslint и typecheck на pre-commit, `pnpm check` на pre-push.
- `tsc` падает на неизвестном ключе перевода. ESLint падает на `any`, на hex-цветах (в том числе в template literal) и на тексте прямо в JSX (`react/jsx-no-literals`).
- Тест `plurals.test.ts` удаляет `Intl.PluralRules`, как на Hermes, и проверяет формы `few` и `many` через полифил.

## Источники

- https://docs.expo.dev/versions/v58.0.0/
- https://docs.expo.dev/guides/using-eslint/
- https://docs.expo.dev/develop/unit-testing/
- https://www.i18next.com/react/react-native
- https://github.com/pnpm/pnpm/issues/13805
- https://github.com/dependabot/dependabot-core/issues/15904
