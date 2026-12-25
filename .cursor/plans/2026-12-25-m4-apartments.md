# ExecPlan: список квартир и создание по роли

- Ветка: `feat/mobile-apartments`
- База: `feat/mobile-stories` @ `788a063` (открытый PR #47, стек на #46). Не от `master`: M3 ещё не влит.
- Шаг roadmap: M4
- Статус: in progress
- Требования: US-1, US-3, частично US-2 (список, создание, открытие), FR-1, FR-3, FR-18, `30-mobile.mdc`, OpenAPI теги `passport` и `membership`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

После входа пользователь видит список своих квартир. Пустой список предлагает создать паспорт ролью нанимателя, арендодателя или «живу сам». Создание открывает пустой паспорт: роль, признак owner своей стороны, комнат пока нет. Вторая квартира на базовом тарифе показывает русское сообщение `apartment_limit`, без paywall. Сторис и выход остаются доступны. Без сессии список и паспорт ведут на вход. Комнаты, техника, счётчики, файлы и приглашения — M5 и дальше, их не делаем.

## Контекст

- M1: orval-клиент, TanStack Query, `queryKeys.apartments` и `queryKeys.apartment` уже есть в `mobile/src/api/client.ts`. Сгенерированы `listApartments`, `createApartment`, `getApartment`. `Apartment { id, role, status, rooms?, appliances?, members? }`. Роли: `landlord | tenant | resident`. Поля адреса в схеме нет — клиент его не выдумывает.
- M2: вход, сессия, выход. M3: `/stories`. Домашний экран пока заглушка со сторис и выходом.
- `POST /v1/apartments` требует `Idempotency-Key`; mutator уже ставит его на небезопасные методы. База: одна квартира. Повторное создание — `403` `apartment_limit`.
- Правила: серверные данные только через TanStack Query; тонкие роуты в `src/app/`; экраны в `src/features/apartments/`; стили из токенов; тесты RNTL ищут по роли и подписи; `render`/`fireEvent` ждать через `await`. Форма не обязательна: роль выбирают три кнопки.
- Expo SDK 58: `Stack.Protected` с `redirectTo` именем маршрута; динамический сегмент `apartments/[apartmentId]`. После новых файлов в `src/app/` typed routes обновляет `pnpm exec expo customize tsconfig.json`. Документация: https://docs.expo.dev/versions/v58.0.0/, protected routes, URL parameters.
- UI-проверка: Expo web 390×844, уникальный телефон, OTP из `docker compose -p kvartirnik logs identity`. Xcode нет.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan этого пункта — проверка: файл на месте, шаги проверяемые.
- [x] 2. Экраны списка и паспорта-заглушки, роут `/apartments/[apartmentId]`, домашний экран показывает список и создание, сторис и выход остаются, защита `Stack.Protected`, строки в `ru.json`. Данные через `useQuery`/`useMutation` и сгенерированный клиент. Проверка: `pnpm -C mobile check`.
- [x] 3. Тесты RNTL: пустой список, создание трёх ролей, список показывает созданную квартиру, `apartment_limit`, без сессии редирект на вход. Обновить существующие тесты дома, входа, сторис и навигации. Проверка: `pnpm -C mobile check`.
- [x] 4. Документация: `architecture.md`, `notes.md` при необходимости. Roadmap M4 не отмечать.
- [ ] 5. Стек `make -C backend up migrate ping`, Expo web, скриншот сценария вход → пустой список → создание одной роли → паспорт. `pnpm -C mobile doctor:expo`, `export:web`. `make -C backend check`. После проверки `docker compose -p kvartirnik down`, остановить Expo.

## Приёмка

- После входа домашний экран показывает список квартир и пустое состояние, если квартир нет.
- Создание как наниматель, арендодатель или «живу сам» открывает паспорт с этой ролью и пустыми комнатами.
- Список после создания показывает квартиру.
- Вторая квартира на базе показывает русское сообщение про лимит, без экрана покупки.
- Без сессии `/` и `/apartments/...` ведут на вход.
- Сторис и выход с домашнего экрана доступны.
- Скриншот Expo web 390×844. Телефон и токен не логируются.

## Progress

- [x] 2026-12-25 16:39 — ресёрч: M3 home/stories, orval `listApartments`/`createApartment`/`getApartment`, роли и `apartment_limit`, Expo SDK 58 `Stack.Protected` и typed routes. Ветка `feat/mobile-apartments` от `feat/mobile-stories` @ 788a063.
- [x] 2026-12-25 16:45 — шаг 1, коммит `docs(plans): add m4 apartments execplan`.
- [x] 2026-12-25 16:55 — шаги 2–3, экраны и тесты: `pnpm -C mobile check` 39 тестов, коммит `feat(mobile): list and create apartments by role`.
- [x] 2026-12-25 16:58 — шаг 4, `architecture.md` и `notes.md`.

## Surprises & Discoveries

- Домашний экран после входа теперь грузит квартиры, поэтому старые тесты, которые мокали только сторис или сессию, нужно учить отвечать на `GET /v1/apartments`.

## Decision Log

- 2026-12-25 — домашний экран после входа становится списком квартир. Сторис и выход остаются на нём: отдельный таббар не нужен до следующих экранов.
- 2026-12-25 — роль выбирают три кнопки, без react-hook-form: в теле только enum `role`, полей ввода нет.
- 2026-12-25 — паспорт M4 — заглушка: роль, owner из `members`, пустые комнаты. Правка комнат — M5.
- 2026-12-25 — `apartment_limit` показывает русское сообщение. Paywall — M17.

## Outcomes & Retrospective

<После завершения: что сделано, что нет, что улучшить.>
