# 0004. Мобильный клиент на Expo (React Native + TypeScript)

- Статус: accepted
- Дата: 2026-12-17

## Контекст и проблема

По PRD клиент — приложение для iOS и Android, веб-клиент в первую версию не входит (NG-5). Нужны:

- push-уведомления;
- покупка Premium через App Store и Google Play;
- камера для фото показаний и чеков.

Код в основном пишет агент, и ему нужно самому проверять UI.

## Рассмотренные варианты

1. Expo (React Native, TypeScript, Expo Router, EAS).
2. Flutter (Dart).
3. Kotlin Multiplatform + Compose Multiplatform.
4. Нативные Swift и Kotlin.
5. PWA на React и Vite.

## Решение

Выбран Expo (решение пользователя):

- одна кодовая база;
- у TypeScript и React больше всего обучающих данных для агента;
- зрелая генерация клиента из OpenAPI (openapi-typescript + openapi-fetch);
- RevenueCat для покупок, `expo-notifications`, `expo-image-picker`.

UI агент проверяет через Expo web в браузере IDE, iOS-симулятор и Maestro.

PWA отклонён: покупки через магазины и web-push на iOS не подходят под PRD.

### Последствия

- Хорошо:
  - быстрый цикл: hot reload, web-превью;
  - клиент генерируется из того же контракта, что и сервер.
- Плохо:
  - покупки и пуши требуют development build (не работают в Expo Go);
  - нужны Node, Xcode и Android Studio.

### Как проверяется

Правила `.cursor/rules/30-mobile.mdc` и `40-ui-verification.mdc`. CI для `mobile/` (`tsc`, `expo lint`, `jest`) появится вместе с каркасом приложения (roadmap, этап M).

## Источники

- https://docs.expo.dev/
- https://www.revenuecat.com/docs/getting-started/installation/expo
- https://openapi-ts.dev/openapi-fetch/
