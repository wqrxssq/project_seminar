# ExecPlan: Склейка экрана арендодателя на gateway

- Ветка: `feat/gateway-landlord-month`
- Шаг roadmap: R8
- Статус: done (PR #41 открыт в стеке с #40, не влит)
- Требования: FR-17, US-17, TC-21; `docs/c4.md` (экран арендодателя собирает gateway)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Вошедший арендодатель или жилец-владелец открывает `GET /v1/landlord/apartments` и видит свои квартиры с ролью `landlord` или `resident`. По каждой строке за выбранный или текущий месяц видно, сданы ли показания по всем счётчикам и закрыт ли платёж. Квартира, где человек только наниматель, в список не входит. Без токена — `401`. После R8 в продуктовом контракте не остаётся операции `501`.

## Контекст

База: `docs/plans-wrap-up-r7` (`62c2e6e`, PR #40 поверх стека #37 → #38). `origin/master` ещё `501d583`: payments, calendar, documents, history и wrap-up R7 в trunk нет. Ветка от головы wrap-up, PR в `docs/plans-wrap-up-r7`, стек GitHub с #40.

Контракт уже в `backend/api/openapi.yaml`: `listLandlordApartments`, схема `LandlordApartment` (`apartment_id`, `role` `landlord|resident`, `month`, `readings_complete`, `payment_confirmed`). Ломать схему нельзя. Сейчас операция без `x-implemented`, gateway отвечает `501`. Это последняя продуктовая `501` после R7.

c4: gateway без своей БД собирает экран из membership, metering и payments. Чужие пакеты сервисов не импортировать, только gRPC.

Уже есть RPC:

- `membership.v1.ListUserApartments` — `apartment_id`, `role`, `owner`. Gateway-клиент этот метод ещё не вызывает.
- `metering.v1.ListMeters`, `GetReading`. `GetReading` отдаёт только committed-строку месяца; нет записи или фото ещё `awaiting_upload` — `NotFound`.
- `payments.v1.GetPayment`. Статусы: `open`, `receipt_attached` (двусторонний месяц ещё открыт), `confirmed` (месяц закрыт). Две стороны закрывает `confirmPayment`, одна сторона — `submitPayment`; оба пути ставят `confirmed`.

`GetReading` / `GetPayment` / `ListMeters` сами зовут `membership.Authorize`. Новые batch RPC не нужны.

Часы: calendar берёт текущий месяц из UTC. Gateway для месяца по умолчанию делает то же, с подменяемыми часами в тестах. Не хардкодить `2026-10`.

Тесты `TestUnimplementedOperationIs501` и `test_unimplemented_operation_is_501` сейчас ждут `501` на этом GET. После оживления пути их заменить живым покрытием FR-17. Идемпотентность GET не касается: replay остаётся на `POST .../payments/{month}/receipt`.

Не входит: mobile, H, merge, отметка roadmap, новые RPC, чтение чужих таблиц.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл `.cursor/plans/2026-12-25-r8-landlord-month.md` на месте.
- [x] 2. OpenAPI: `x-implemented: true`, убрать «Not implemented», `400` на битый `month`. `make -C backend generate`. Проверка: generate проходит, схема `LandlordApartment` та же.
- [x] 3. Gateway `membershipgrpc.ListUserApartments`. Unit клиента. Проверка: `go test ./internal/gateway/internal/adapters/membershipgrpc/`.
- [x] 4. HTTP-склейка, часы, unit FR-17, заменить тест `501`. Проверка: `go test ./internal/gateway/...`.
- [x] 5. E2e TC-21 / FR-17, `IMPLEMENTED` + `listLandlordApartments`, 401, resident, битый month. Проверка: `make -C backend up migrate ping e2e` на чистых томах.
- [x] 6. Документация: `architecture.md`, `notes.md`, `24-api-contract.mdc`, `backend/README.md`, OpenAPI info. Roadmap не отмечать.
- [x] 7. `make -C backend check-all`. Стек остановить. verifier — у оркестратора.

## Приёмка

- У человека две квартиры арендодателя с разным статусом месяца и одна, где он только наниматель: в `GET /v1/landlord/apartments` две строки, по каждой видны `readings_complete` и `payment_confirmed` текущего месяца, третьей квартиры нет (TC-21).
- Квартира `resident` есть в списке с `role=resident`.
- Без bearer — `401` `unauthorized`. Битый `month` — `400`.
- `readings_complete=true` только когда у каждого счётчика есть committed-показание месяца. Пустой список счётчиков — `true`. Фото `awaiting_upload` текущей записью не считается.
- `payment_confirmed=true` только при статусе `confirmed`, не при `receipt_attached`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-25 02:10 — ресёрч: контракт, proto, payments/metering статусы, gateway 501, e2e 501, c4 склейка на gateway.
- [x] 2026-12-25 — шаг 1: ExecPlan.
- [x] 2026-12-25 — шаг 2: OpenAPI x-implemented, 400 на битый month, generate. HTTP ещё 501 до шага 4.
- [x] 2026-12-25 — шаг 3: gateway membershipgrpc.ListUserApartments.
- [x] 2026-12-25 — шаг 4: HTTP склейка FR-17, unit, тест 501 снят.
- [x] 2026-12-25 — шаг 5: e2e TC-21, 152 passed. Пустой `month=` и лишний query — 400.
- [x] 2026-12-25 — шаг 6: architecture, notes, 24-api-contract, backend README. Roadmap не отмечен.
- [x] 2026-12-25 — шаг 7: `make -C backend check-all` зелёный, 152 e2e. Первый прогон integration упал на testcontainers NATS (`mapped port: invalid port`); повтор прошёл. Стек остановить после коммита плана.
- [x] 2026-12-25 — verifier PASS. PR #41 открыт в стеке #39: https://github.com/wqrxssq/project_seminar/pull/41. Merge нет.

## Surprises & Discoveries

- 2026-12-25 — oapi-codegen binder не проверяет pattern `Month` и не отвергает лишние query. Schemathesis сначала поймал `month=` как 200, затем `?=false` как 200. Handler валидирует месяц; неизвестный ключ режется после JWT.

## Decision Log

- 2026-12-25 — склейка на существующих RPC, без batch. `ListUserApartments` уже отдаёт роль; `ListMeters` + `GetReading` и `GetPayment` уже авторизуют и отдают статус текущего месяца. Причина: c4 уже кладёт склейку на gateway; новые RPC не меняют подход и ADR не требуют.
- 2026-12-25 — пустой список счётчиков даёт `readings_complete=true`. Формулировка контракта: «True when every meter has a current reading for the month» — утверждение о каждом элементе пустого множества истинно. Отдельного «есть хотя бы один счётчик» контракт не требует.
- 2026-12-25 — текущая запись месяца — только committed. `GetReading` не возвращает `awaiting_upload`; отсутствие чтения — `readings_complete=false`.
- 2026-12-25 — `payment_confirmed` истинно только при `status=confirmed`. `receipt_attached` двусторонний месяц не закрывает.
- 2026-12-25 — месяц по умолчанию — календарный месяц UTC с часов gateway, как у calendar. Query `month` перекрывает часы.
- 2026-12-25 — битый `month` — `400`. Binder oapi-codegen pattern не проверяет; без `400` в схеме schemathesis сочтёт ответ недокументированным. Добавление `400` схему `LandlordApartment` не ломает.
- 2026-12-25 — пустой query `month=` — тоже `400`. Schemathesis шлёт pattern-invalid пустую строку; считать её «месяц не передан» нельзя.
- 2026-12-25 — неизвестный query на landlord GET — `400`. У операции есть query `month`, schemathesis считает остальные ключи нарушением additionalProperties. Binder лишние ключи молча отбрасывает.

## Outcomes & Retrospective

Сделано: `GET /v1/landlord/apartments` собирает экран из membership, metering и payments. В списке роли `landlord` и `resident`, tenant-only квартиры нет. `readings_complete` смотрит committed-показания; пустой список счётчиков — `true`. `payment_confirmed` только при `confirmed`. Месяц по умолчанию — UTC с часов. Без токена `401`. Продуктовых `501` не осталось. TC-21 закрыт unit `TestLandlordBoardListsManagedApartmentsWithMonthFlags` и e2e `test_landlord_board_lists_two_managed_apartments_and_hides_tenant_only`. Новых RPC и ADR нет. verifier PASS. PR: https://github.com/wqrxssq/project_seminar/pull/41 в стеке #39. Roadmap не отмечен: отметка после merge. Mobile не входил.
