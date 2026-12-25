# ExecPlan: учёт квартир арендодателя

- Ветка: `feat/mobile-landlord-board`
- База: `feat/mobile-invites` @ `65229f1` (открытый PR #65, стек с #60, #61, #63 и #64). Не от `master`.
- Шаг roadmap: M13
- Статус: done (PR #66 открыт; roadmap не отмечать до merge)
- Требования: US-17, FR-17, WHAT-11, `30-mobile.mdc`, OpenAPI `listLandlordApartments`

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Вошедший пользователь с домашнего списка квартир открывает учёт и видит квартиры, где он арендодатель или жилец. По каждой арендной квартире за текущий месяц устройства видно, сданы ли показания по всем счётчикам и закрыт ли платёж. Квартира, где человек только наниматель, в учёте нет. Две квартиры арендодателя с разным итогом месяца стоят двумя строками со своими флагами. Жилец тоже в списке. Без сессии маршрут ведёт на вход.

## Контекст

- API уже в `master` и на этой ветке: `GET /v1/landlord/apartments?month=YYYY-MM`, операция `listLandlordApartments`. Ответ `apartments[]`: `apartment_id`, `role` `landlord|resident`, `month`, `readings_complete`, `payment_confirmed`. Tenant-only нет. Пустой список счётчиков даёт `readings_complete=true`. `payment_confirmed` только при `status=confirmed`. Сгенерированный клиент уже содержит `listLandlordApartments`. Руками generated не править. `pnpm gen:api` не запускать: OpenAPI не меняется.
- Без `month` сервер берёт текущий календарный месяц UTC с часов gateway. Клиент всегда передаёт месяц с локальной даты устройства (`localIsoDate` / `monthOf`), как календарь M9.
- У квартиры в схеме нет адреса. Строка учёта показывает роль, UUID квартиры, флаги месяца и ведёт на паспорт `/apartments/[apartmentId]`.
- Вход в учёт — ссылка «Учёт квартир» на домашнем списке для любого вошедшего. Наниматель без квартир арендодателя/жильца открывает пустой список: так проще, чем прятать вход по ролям `GET /v1/apartments`. Пустой учёт допустим по заданию M13.
- Правила: серверные данные через TanStack Query, ключ `queryKeys.landlordBoard(month)`; строки в `ru.json`; стили из токенов; зона касания ≥ 44pt; тесты по роли и подписи; тонкий роут в `src/app/`. После новых файлов в `src/app/` — `pnpm exec expo customize tsconfig.json`. `Stack.Protected` пускает `/landlord` только при `signedIn`, `redirectTo="sign-in"`.
- Expo SDK 58 (`expo ~58.1.5`): документация https://docs.expo.dev/versions/v58.0.0/, Router — файловый маршрут `src/app/landlord.tsx`.
- Живой сценарий совпадает с e2e `test_landlord_board_lists_two_managed_apartments_and_hides_tenant_only`: Premium, две квартиры арендодателя с разным итогом месяца, квартира где пользователь только наниматель, квартира «живу сам». Данные можно собрать через gateway API; экран учёта проверяется в Expo web. Уникальные телефоны, OTP из `docker compose -p kvartirnik logs identity`.
- После сдачи показания, добавления счётчика и закрытия платежа инвалидировать `queryKeys.landlordBoard`, чтобы возврат в учёт показал свежие флаги.
- UI: Expo web 390×844, скриншот обязателен, PNG читать самому. После проверки `docker compose -p kvartirnik down`, остановить Expo. Если leftover volumes ломают migrate — `docker compose -p kvartirnik down -v`.
- Вне скоупа: M14 история/`premium_required`, R10.1 N+1, roadmap `[x]`.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan этого пункта — проверка: файл на месте, шаги проверяемые.
- [x] 2. Обёртка `listLandlordApartments`, ключ Query, экран учёта, тонкий роут `/landlord`, защита сессии, ссылка с домашнего списка, строки `ru.json`, инвалидация доски после показания/счётчика/платежа. Проверка: `pnpm -C mobile check`.
- [x] 3. Тесты RNTL: две квартиры арендодателя с разными флагами; tenant-only нет; жилец есть; запрос с локальным `month`; строка открывает паспорт; пустой список; без сессии `/landlord` ведёт на вход. Проверка: `pnpm -C mobile check`.
- [x] 4. Документация: `architecture.md`, `notes.md`. Roadmap M13 не отмечать.
- [x] 5. Стек с этой ветки `make -C backend up migrate ping`, Expo web 390×844. Живой сценарий US-17: две квартиры арендодателя с разными флагами, tenant-only отсутствует, жилец есть, unsigned `/landlord` → вход. `pnpm -C mobile doctor:expo`, `export:web`, `make -C backend check`. После проверки стек и Expo остановить.

## Приёмка

- С домашнего списка ссылка «Учёт квартир» открывает `/landlord`.
- `GET /v1/landlord/apartments` всегда с `month=YYYY-MM` локального календаря устройства.
- Две квартиры арендодателя с разным итогом месяца: обе строки, у каждой «показания сданы/не сданы» и «платёж закрыт/открыт».
- Квартира, где пользователь только наниматель, на экране нет.
- Квартира «живу сам» есть.
- Строка открывает паспорт квартиры.
- Наниматель без квартир арендодателя/жильца видит пустой учёт.
- Без сессии `/landlord` ведёт на вход.
- Скриншот Expo web 390×844. Snapshot без PNG недостаточно.

## Progress

- [x] 2026-12-25 23:57 — ресёрч: checkout был `feat/mobile-invites` @ 65229f1, M13 работы не было. API и generated клиент уже на ветке. Ветка `feat/mobile-landlord-board`.
- [x] 2026-12-26 00:05 — шаг 1, коммит `docs(plans): add m13 landlord board execplan`.
- [x] 2026-12-26 00:10 — шаг 2, экран учёта. `pnpm -C mobile check` 130 тестов.
- [x] 2026-12-26 00:14 — шаг 3, тесты US-17. `pnpm -C mobile check` 136 тестов.
- [x] 2026-12-26 00:16 — шаг 4, `architecture.md` и `notes.md`. Roadmap M13 не отмечен.
- [x] 2026-12-26 00:10 — шаг 5, живой UI Expo web 390×844. Без сессии `/landlord` → `/sign-in`. Арендодатель `+79998974919`: две квартиры с разными флагами месяца, жилец, tenant-only `eeaf7fdb-4d87-4bda-a08d-5abea87bb622` отсутствует. Запрос `GET /v1/landlord/apartments?month=2026-12`. Строка открыла паспорт. PNG в `/tmp/m13-landlord/`. `pnpm -C mobile check` 136 тестов, `doctor:expo` 20/20, `export:web`, `make -C backend check`. Стек и Expo остановлены.

## Surprises & Discoveries

- После чужого `localStorage` `/landlord` открывается как вошедший. Перед проверкой unsigned очистить `kvartirnik.access_token` и `kvartirnik.refresh_token`.
- `browser_click` по «Учёт квартир» только фокусирует ссылку. Живой заход на доску шёл по URL `/landlord` уже с сессией.

## Decision Log

- 2026-12-25 — вход в учёт всегда виден вошедшему; tenant-only открывает пустой список. Задание M13 допускает пустой учёт, отдельный запрос ролей для скрытия ссылки не нужен.
- 2026-12-25 — `GET /v1/landlord/apartments` всегда с `month` даты устройства: иначе сервер подставит UTC-месяц.
- 2026-12-25 — строка показывает UUID: адреса в схеме нет, две квартиры арендодателя иначе неразличимы.

## Outcomes & Retrospective

Сделано: с домашнего списка ссылка «Учёт квартир» открывает `/landlord`. Клиент всегда передаёт локальный `month`. Две квартиры арендодателя показывают свои флаги показаний и платежа, жилец в списке, квартира только нанимателя нет. Строка открывает паспорт. Без сессии маршрут ведёт на вход. Тесты 136. Живой Expo web 390×844. Roadmap M13 не отмечен до merge. PR: https://github.com/wqrxssq/project_seminar/pull/66. Verifier PASS.

Не сделано: M14 история и `premium_required`. Клик по ссылке на Expo web по-прежнему часто только фокусирует элемент.
