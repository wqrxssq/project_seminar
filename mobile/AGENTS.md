# AGENTS.md — мобильный клиент

Expo SDK 58, Expo Router, TypeScript strict, pnpm. Правила — `.cursor/rules/30-mobile.mdc`, решения — ADR 0004, 0007 и 0015, проверка UI — `40-ui-verification.mdc`.

## Expo меняется каждый SDK — не верь памяти

Перед кодом, который трогает API Expo, EAS или React Native:

1. Посмотри мажорную версию `expo` в `package.json`.
2. Открой документацию этой версии: `https://docs.expo.dev/versions/v<major>.0.0/`.
3. Для остального начни с https://docs.expo.dev/llms.txt и иди по ссылкам. Отвечать по памяти нельзя.

## Команды (из `mobile/`)

```bash
pnpm expo install <pkg>   # добавить зависимость: подбирает версию под SDK
pnpm web                  # dev-сервер, web на http://localhost:8081
pnpm check                # typecheck, lint, format:check, test — перед каждым коммитом
pnpm doctor:expo          # expo-doctor перед PR (`pnpm doctor` — встроенная команда pnpm)
pnpm export:web           # смоук-сборка web-бандла
```

## Правила

- Роуты лежат в `src/app/`, каждый файл там — экран. Файлы роутов тонкие: они импортируют экран из `src/features/<f>/`.
- `ios/` и `android/` генерируются (CNG). Руками их не создавай и не правь: нативные настройки задаются в `app.json` и config plugins.
- В Expo Go есть только встроенные нативные модули. Библиотеке с нативным кодом нужен development build.
- Модули Expo предпочтительнее сторонних библиотек.
