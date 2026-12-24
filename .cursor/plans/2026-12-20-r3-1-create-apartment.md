# ExecPlan: создание квартиры, ClaimOwner, Authorize

- Ветка: `feat/membership-create-apartment`
- Шаг roadmap: R3.1
- Статус: done
- Требования: FR-1, FR-3, частично FR-2 (квартира только с нанимателем создаётся и открывается), NFR-6; US-1, US-3; `docs/c4.md` (passport выдаёт UUID, provisioning → active, ClaimOwner, Authorize)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Вошедший пользователь создаёт квартиру ролью `landlord`, `tenant` или `resident` и становится единственным owner своей стороны. Список и паспорт отдают пустую квартиру без второй стороны; у `resident` стороны нанимателя нет. Пользователь без роли квартиру не открывает. Комнаты, приглашения, лимиты Premium и billing HTTP остаются `501`.

## Контекст

R1 и R2 в `master` (`4d97dcc`). `membership`, `passport` и `billing` — `process.PingOnly`. Gateway на тегах passport/membership отвечает `501`. Эталон слоёв: `internal/content` и `internal/identity`. Gateway не содержит бизнес-правил: HTTP → gRPC.

Поток создания (c4):

1. `passport` выдаёт UUID квартиры и пишет её в статусе `provisioning`.
2. `passport` спрашивает у billing лимит квартир (в этом срезе — заглушка).
3. `passport` вызывает `membership.ClaimOwner`: слот лимита и owner в одной транзакции.
4. Квартира становится `active`. Owner в таблицах passport не хранится.

Чтение: любой домен квартиры вызывает `membership.Authorize`. Нет ответа membership — ошибка, данные не отдаются. `GET /v1/apartments` на gateway идёт в passport; passport сам спрашивает membership, какие квартиры принадлежат вызывающему.

Не входит: R3.2 приглашения и передача owner, R3.3 закрытие стороны, R3.4 комнаты и техника, R4 billing, FR-5, мобильный клиент.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan. Проверка: файл на месте.
- [x] 2. Миграции membership/passport, sqlc, proto, `make generate`. Проверка: `make -C backend check` после появления компилируемого кода; на этом шаге generate не ломает текущие тесты.
- [x] 3. Domain и use case membership: роли, стороны, ClaimOwner, Authorize. Unit. Проверка: `go test ./internal/membership/...`.
- [x] 4. Postgres membership и integration (UNIQUE owner, человек не на двух сторонах, слот лимита). Проверка: `make -C backend test-integration`.
- [x] 5. gRPC membership и composition root. Проверка: `make -C backend check`.
- [x] 6. Domain и use case passport: provisioning → ClaimOwner → active; get/list через Authorize. Unit. Проверка: `go test ./internal/passport/...`.
- [x] 7. Postgres passport, клиент membership, stub billing, gRPC, composition root. Integration репозитория. Проверка: `make -C backend check` и `test-integration`.
- [x] 8. Gateway: клиент passport, три HTTP-операции, `x-implemented`. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 9. Compose: gRPC membership/passport, зависимость passport → membership, gateway → passport. Проверка: стек healthy.
- [x] 10. E2e create/list/get, 401 без токена, 403 без роли; schemathesis по `operationId`; 501-тесты переезжают на комнаты. Проверка: `make -C backend up migrate ping e2e`.
- [x] 11. Документация: `architecture.md`, `notes.md`, `backend/README.md`, при необходимости `24-api-contract.mdc`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 12. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.

## Приёмка

- `POST /v1/apartments` без токена → `401`.
- С bearer и `Idempotency-Key`, тело `{"role":"landlord"|"tenant"|"resident"}` → `201`, `status=active`, вызывающий — owner своей роли, `rooms`/`appliances` пустые; у resident нет участника `tenant`.
- `GET /v1/apartments` показывает созданную квартиру; `GET /v1/apartments/{id}` открывает её owner.
- Другой вошедший пользователь на тот же id → `403` `not_a_member`. Неизвестный UUID → `404`.
- `POST /v1/apartments/{id}/rooms` по-прежнему `501`. `GET /v1/billing/entitlement` по-прежнему `501`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 17:25 — ресёрч: stubs PingOnly, контракт create/list/get, c4 ClaimOwner/Authorize, billing 501 до R4.
- [x] 2026-12-20 — шаги 1–9: membership и passport живые, gateway отдаёт create/list/get.
- [x] 2026-12-20 — шаг 10: e2e 59 passed; контракт фильтрует `operationId`; неверная роль и bind — 400.
- [x] 2026-12-20 — шаг 11: architecture, notes, README, правило контракта.
- [x] 2026-12-20 — шаг 12: `make -C backend check-all` зелёный.
- [x] 2026-12-20 — verifier FAIL закрыт: компенсация на WithoutCancel, recovery provisioning, маппинг membership, e2e 401/400. `check-all` снова зелёный.
- [x] 2026-12-20 — verifier PASS. PR #19 открыт: https://github.com/wqrxssq/project_seminar/pull/19. Merge нет, roadmap не отмечен.
- [x] 2026-12-23 — PR #19 влит в master.

## Surprises & Discoveries

- Schemathesis `include(tag=...)` нельзя расширить на весь тег `passport`: комнаты остаются 501. `include(func=x-implemented)` после тега не отсёк 501. Контрактный тест фильтрует `operationId`. У `listApartments` два тега, распаковка `(tag,) = case.operation.tags` сломается.
- `app` не может импортировать `google/uuid` (`.go-arch-lint.yml`): UUID выдаёт порт генератора в адаптере.
- oapi-codegen не отвергает неизвестный enum `role` в теле createApartment: без маппинга `InvalidArgument` gateway отвечал 500.
- После отказа ClaimOwner компенсация шла на том же ctx и глотала ошибку: при остановленном membership оставалась строка `provisioning`. Таймаут ClaimOwner и сбой Activate оставляли owner без active-паспорта.

## Decision Log

- 2026-12-20 — gateway для create/list/get вызывает только passport; passport вызывает membership — у края нет бизнес-правил, список квартир собирает домен паспорта.
- 2026-12-20 — billing остаётся PingOnly; passport ходит в порт `ApartmentLimit`, адаптер `billingstub` всегда возвращает заведомо большой лимит (always-allow). Настоящие 1/5 и Premium — R4. ClaimOwner принимает лимит и считает слот в той же транзакции, что и owner, чтобы R4 подменил только stub.
- 2026-12-20 — лимит OpenAPI `403` `apartment_limit` мапится, даже если stub его не достигает. Продуктовые правила FR-18 не включаем.
- 2026-12-20 — `resident` занимает сторону `landlord` с ролью `resident`; стороны `tenant` нет. Переход resident → landlord будет в R3.2.
- 2026-12-20 — нет членства при существующей квартире → `403` `not_a_member`; нет квартиры → `404`. Отказ Authorize не маскируется под пустой паспорт.
- 2026-12-20 — события `apartment.created` в c4 нет; River/outbox для R3.1 не поднимаем.
- 2026-12-20 — proto billing не нужен: stub внутри passport, без gRPC.
- 2026-12-20 — в OpenAPI у createApartment и getApartment добавлен `400`: bind и неизвестная роль иначе undocumented для schemathesis.
- 2026-12-20 — компенсация `DeleteProvisioning` идёт на `context.WithoutCancel` с timeout 2s; ошибку не глотаем. Если ClaimOwner вернул timeout/cancel и Authorize ещё недоступен, строку не удаляем: claim мог пройти. Get/List/повторный Create с той же ролью дожимают Activate и не создают дубль.
- 2026-12-20 — membership `InvalidArgument` → 400, `AlreadyExists` → 409.

## Outcomes & Retrospective

Сделано: вошедший пользователь создаёт квартиру ролью landlord/tenant/resident, становится единственным owner стороны, видит пустой паспорт в списке и get. Чужой пользователь получает 403, неизвестный id — 404. Комнаты, приглашения и billing HTTP остаются 501. Лимит квартир — always-allow stub до R4.

Не входит в этот срез: R3.2–R3.4, настоящий billing, события apartment.created. PR #19 влит: https://github.com/wqrxssq/project_seminar/pull/19.
