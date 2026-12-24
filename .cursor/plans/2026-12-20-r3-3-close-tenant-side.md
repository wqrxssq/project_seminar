# ExecPlan: закрытие стороны нанимателя и поколение

- Ветка: `feat/membership-close-tenant-side`
- Шаг roadmap: R3.3
- Статус: done
- Требования: FR-7, NFR-6, NFR-14; US-7; TC-11 (без документов, счётчиков и истории — они R5–R7)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Owner стороны арендодателя закрывает всю сторону нанимателя: в одной транзакции membership отзывает участия нанимателей и увеличивает поколение tenant-стороны. Ушедшие на следующем запросе квартиру не открывают (`Authorize` / `403`). Арендодатель паспорт открывает. Строка квартиры в passport не трогается. Арендодатель без owner закрыть сторону не может. После закрытия новый наниматель входит по новой counterparty-ссылке и становится owner пустой стороны; поколение отличает новую занятость от предыдущей. Документы, календарь, комнаты и billing в этом срезе не реализуются.

## Контекст

База: `feat/membership-invites-owner` (`59d2f6f`, PR #20 поверх #19). Membership уже хранит `sides.generation DEFAULT 1`, ClaimOwner, Authorize, приглашения, передачу owner и removeMember. HTTP `POST /v1/apartments/{apartmentId}/tenant-side/closure` (`closeTenantSide`) пока `501`.

c4 «Закрыть сторону нанимателя»: только owner арендодателя; одна транзакция membership; passport/metering/payments/history свои строки не удаляют; documents позже фильтруют чтение по поколению; calendar позже видит пустой список получателей. R3.3 обязана сохранить и увеличить поколение и отдать его через `Authorize`, чтобы R7 мог фильтровать. Новое поле proto обратно совместимо: passport и gateway читают `role`/`owner`.

Миграции `000001`–`000003` не трогаем. Колонка `generation` уже есть в `000002_sides`; новая миграция не нужна, пока схема не потребует иного.

Не входит: R3.4 комнаты, R4 billing, R5–R7, mobile, merge. Чекбокс roadmap не отмечать.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan. Проверка: файл на месте.
- [x] 2. Proto `CloseTenantSide` и `AuthorizeResponse.tenant_generation`; OpenAPI `x-implemented`, убрать «Not implemented», добавить `400`. `make generate`. Проверка: `make -C backend check` (RPC пока Unimplemented, HTTP ещё 501).
- [x] 3. Domain: право закрыть сторону (landlord-side owner). Unit. Проверка: `go test ./internal/membership/internal/domain/...`.
- [x] 4. Use case `CloseTenantSide`, порты Store (поколение, удаление стороны, отзыв tenant-ссылок), fake. Unit: owner закрывает, наниматели 403, landlord открывает, non-owner и tenant отказ, пустая сторона 204 без bump, повтор close не двигает поколение, новая ссылка после close, старая tenant-ссылка не принимается. Проверка: `go test ./internal/membership/...`.
- [x] 5. Postgres: SQL, репозиторий, integration (одна транзакция: memberships gone + generation bump). Проверка: `make -C backend test-integration`.
- [x] 6. gRPC membership, `Authorize` отдаёт `tenant_generation`, composition root, debug чтения поколения. Проверка: `make -C backend check`.
- [x] 7. Gateway: клиент membership, HTTP `closeTenantSide`, маппинг ошибок. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 8. E2e FR-7: owner закрывает → tenants 403, landlord 200; non-owner landlord 403; tenant не закрывает; новая ссылка после close; поколение выросло; комнаты остаются 501. `IMPLEMENTED` + `closeTenantSide`. Проверка: `make -C backend up migrate ping e2e`.
- [x] 9. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 10. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.

## Приёмка

- Owner арендодателя `POST /v1/apartments/{id}/tenant-side/closure` → `204`. Наниматели `GET` квартиры → `403` `not_a_member`. Арендодатель → `200`, members без нанимателей.
- Арендодатель без owner → `403`, состав прежний. Наниматель → `403`.
- Повтор close пустой стороны → `204`, поколение не растёт второй раз.
- После close новая `counterparty` ссылка принимается, новый наниматель owner пустой стороны, поколение больше предыдущего.
- `Authorize.tenant_generation` совпадает с `sides.generation` tenant-стороны (нет строки — `1`).
- Комнаты и billing HTTP по-прежнему `501`. Passport-строка квартиры на месте.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 18:21 — ресёрч: membership R3.2, OpenAPI closeTenantSide, c4 FR-7, `sides.generation` уже в схеме.
- [x] 2026-12-20 — шаг 2: proto CloseTenantSide, tenant_generation, OpenAPI x-implemented. `make check` зелёный. HTTP ещё 501.
- [x] 2026-12-20 — шаг 3: domain CloseTenantSideError, landlord-side owner.
- [x] 2026-12-20 — шаг 4: use case CloseTenantSide, Authorize отдаёт поколение, unit зелёные. SQL и репозиторий добавлены, чтобы Store компилировался.
- [x] 2026-12-20 — шаг 5: integration close — memberships gone, generation bump, повтор не двигает поколение.
- [x] 2026-12-20 — шаг 6: gRPC CloseTenantSide, Authorize.tenant_generation, debug generation.
- [x] 2026-12-20 — шаг 7: gateway HTTP closeTenantSide.
- [x] 2026-12-20 — шаг 8: e2e 77 passed, closeTenantSide в IMPLEMENTED.
- [x] 2026-12-20 — шаг 9: architecture, notes, README, правило контракта.
- [x] 2026-12-20 — шаг 10: `make -C backend check-all` зелёный, e2e 77 passed.
- [x] 2026-12-20 — verifier PASS. PR #22 открыт в стеке с #20: https://github.com/wqrxssq/project_seminar/pull/22. Merge нет, roadmap не отмечен.
- [x] 2026-12-23 — PR #22 влит в master.

## Surprises & Discoveries

- Колонка `sides.generation` уже была в `000002_sides`, новая миграция не понадобилась.
- Строка tenant-стороны после close остаётся: иначе поколение потерялось бы, а `InsertSide` на следующем accept создал бы generation 1.

## Decision Log

- 2026-12-20 — пустая tenant-сторона: close отвечает `204` no-op и не увеличивает поколение. Docs молчат; повтор close после успеха не должен сдвигать поколение, иначе R7 потеряет привязку документов. OpenAPI уже даёт `204`.
- 2026-12-20 — bump только когда на стороне был хотя бы один наниматель. Первая занятость после close пустой стороны остаётся поколением 1, если стороны ещё не было.
- 2026-12-20 — в той же транзакции удаляем ссылки с `invited_side = tenant`. Иначе ушедший принимает старую 7-дневную ссылку и снова открывает квартиру, что ломает FR-7. Landlord `same_side` ссылки остаются.
- 2026-12-20 — `Authorize` отдаёт `tenant_generation` новым полем proto. Отдельный RPC не нужен; текущие клиенты поле игнорируют.
- 2026-12-20 — неизвестная квартира для close — `403` `not_a_member`, как у transfer/remove: membership не ходит в passport. Битый UUID — `400`.
- 2026-12-20 — e2e читает поколение через `GET membership /debug/apartments/{id}/tenant-generation` при `MEMBERSHIP_STUB_DEBUG`, как Premium и expire в R3.2. В публичный OpenAPI поколение не выносим.

## Outcomes & Retrospective

Сделано: `closeTenantSide` (HTTP 204), только owner арендодателя; одна транзакция снимает tenant memberships, bump generation, удаляет tenant-ссылки; `Authorize.tenant_generation`; пустой close — 204 no-op; e2e FR-7. `check-all` зелёный.

Не сделано (вне среза): комнаты (R3.4), billing (R4), фильтр документов по поколению (R7), календарь (R6).

Улучшить позже: documents в R7 читает `Authorize.tenant_generation`; calendar в R6 видит пустой список нанимателей после close. PR #22 влит: https://github.com/wqrxssq/project_seminar/pull/22.
