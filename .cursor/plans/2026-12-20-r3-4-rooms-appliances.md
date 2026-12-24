# ExecPlan: комнаты и техника

- Ветка: `feat/passport-rooms-appliances`
- Шаг roadmap: R3.4
- Статус: done
- Требования: FR-8, NFR-6, NFR-14; US-8; TC-12

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник любой стороны добавляет и правит комнаты и технику квартиры. Техника привязана к комнате той же квартиры или лежит на квартире без комнаты (`room_id` null). После сохранения вторая сторона видит то же название комнаты и ту же привязку. `getApartment` и список отдают сохранённые комнаты и технику, а не пустые заглушки. Без роли и без токена данные не читаются и не пишутся. После закрытия стороны нанимателя ушедший получает `403`, арендодатель по-прежнему видит комнаты и технику. Счётчики, billing и история остаются `501`.

## Контекст

База: `feat/membership-close-tenant-side` (`5a43d2f`, PR #22 поверх #20/#19). Passport уже создаёт, списывает и открывает квартиру; `getApartment` отдаёт пустые `rooms`/`appliances`. HTTP комнат и техники пока `501`. Membership `Authorize` обязателен до данных паспорта. Миграцию `000002_apartments` не трогаем: комнаты и техника — `000003_rooms_appliances`.

c4: passport владеет квартирой, комнатами и техникой; owner не хранится, доступ спрашивается у membership. `appliance.replaced` потребляет history в R7. OpenAPI `updateAppliance` — правка (`Edit an appliance`) телом `ApplianceWrite`, не отдельная операция замены. FR-8 принимает хранение и показ, не ленту Premium. Событие и River/outbox в passport не поднимаем: у сервиса нет NATS, история ещё `501`.

Не входит: R4 billing, R5 счётчики, документы, календарь, платежи, history, media, notification, mobile, merge. Чекбокс roadmap не отмечать.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan. Проверка: файл на месте.
- [x] 2. Proto `CreateRoom` / `UpdateRoom` / `CreateAppliance` / `UpdateAppliance`; OpenAPI `x-implemented`, убрать «Not implemented», добавить `400`/`404` и `minLength` имени. `make generate`. Проверка: `make -C backend check` (RPC пока Unimplemented, HTTP ещё 501).
- [x] 3. Domain: `Room`, `Appliance`, непустое имя, привязка к комнате той же квартиры. Unit. Проверка: `go test ./internal/passport/internal/domain/...`.
- [x] 4. Use case create/update room и appliance; Get/List подгружают состав. Fake store. Unit: обе стороны пишут, чужой 403, неизвестная квартира/комната/техника 404, пустое имя, техника без комнаты, get отдаёт сохранённое. Проверка: `go test ./internal/passport/...`.
- [x] 5. Postgres: SQL, репозиторий, integration (FK комнаты той же квартиры, `room_id` null, CHECK имени). Проверка: `make -C backend test-integration`.
- [x] 6. gRPC passport, composition root. Проверка: `make -C backend check`.
- [x] 7. Gateway: клиент passport, HTTP create/update room/appliance, маппинг ошибок, `getApartment` отдаёт состав. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 8. E2e TC-12: арендодатель добавляет «Кухня» и технику, наниматель видит то же; stranger 403; нет токена 401; неизвестная квартира 404; close tenant side — арендодатель видит комнаты, ушедший 403; meters остаются 501. `IMPLEMENTED` + четыре `operationId`. Идемпотентность 501 переезжает на meters. Проверка: `make -C backend up migrate ping e2e`.
- [x] 9. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 10. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.

## Приёмка

- `POST /v1/apartments/{id}/rooms` `{"name":"Кухня"}` → `201`. `POST .../appliances` с `room_id` этой комнаты → `201`. Вторая сторона `GET` квартиры видит «Кухня» и ту же привязку.
- Техника с `room_id: null` лежит на квартире. `PATCH` комнаты и техники меняет имя и привязку; вторая сторона видит новое.
- Без токена → `401`. Без роли → `403` `not_a_member`. Неизвестный UUID квартиры → `404`. Битый UUID и пустое имя → `400`.
- После `closeTenantSide` ушедший наниматель не читает и не пишет комнаты (`403`); арендодатель видит прежние комнаты и технику.
- `GET/POST .../meters` по-прежнему `501`. Billing HTTP `501`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 18:37 — ресёрч: passport R3.1–R3.3, OpenAPI rooms/appliances, c4 FR-8, `appliance.replaced` отложен до R7.
- [x] 2026-12-20 — шаги 2–7: контракт, domain, use case, postgres, gRPC, gateway.
- [x] 2026-12-20 — шаг 8: e2e 85 passed, четыре `operationId` в IMPLEMENTED.
- [x] 2026-12-20 — шаг 9: architecture, notes, README, правило контракта.
- [x] 2026-12-20 — шаг 10: `make -C backend check-all` зелёный, e2e 85 passed.
- [x] 2026-12-20 — verifier PASS. PR #23 открыт в стеке с #22: https://github.com/wqrxssq/project_seminar/pull/23. Merge нет, roadmap не отмечен.
- [x] 2026-12-23 — PR #23 влит в master.

## Surprises & Discoveries

- В proto `Appliance.room_id` уже объявлен как `string`. Менять на `optional` нельзя без смены cardinality (`buf breaking` FILE). Пустая строка на проводе = JSON `null`.

## Decision Log

- 2026-12-20 — `appliance.replaced` не публикуем: FR-8 про хранение и показ; history и outbox passport — R7. `updateAppliance` остаётся правкой по OpenAPI.
- 2026-12-20 — имя комнаты и техники: после trim непустое, не длиннее 200. OpenAPI `minLength: 1`, иначе schemathesis сочтёт `""` валидным, а сервер ответит недокументированным 400.
- 2026-12-20 — неизвестная комната или техника этой квартиры — `404`. Комната чужой квартиры для привязки тоже `404`.
- 2026-12-20 — порядок доступа как у `getApartment`: сначала строка квартиры (`404`), затем `Authorize` (`403`).
- 2026-12-20 — `PATCH` техники телом `ApplianceWrite`: пропущенный или `null` `room_id` кладёт технику на квартиру, как при создании.

## Outcomes & Retrospective

Сделано: комнаты и техника в passport (`000003_rooms_appliances`); create/update HTTP через gateway; get/list отдают сохранённый состав; Authorize; TC-12; после close арендодатель видит прежние комнаты и технику. `check-all` зелёный, e2e 85 passed.

Не сделано (вне среза): `appliance.replaced` и history (R7), счётчики (R5), billing (R4).

Улучшить позже: history в R7 слушает замену техники; passport тогда получит outbox/River. PR #23 влит: https://github.com/wqrxssq/project_seminar/pull/23.
