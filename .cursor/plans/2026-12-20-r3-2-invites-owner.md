# ExecPlan: приглашения, Premium-доступ, передача owner

- Ветка: `feat/membership-invites-owner`
- Шаг roadmap: R3.2
- Статус: done
- Требования: FR-3, FR-4, FR-5, FR-6, NFR-6, NFR-10, NFR-11 (второй человек стороны); US-3, US-4, US-5, US-6; TC-03…TC-05, TC-07…TC-10, TC-22 (приглашение другой роли на базе)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник стороны создаёт ссылку на 7×24 часа. Вошедший человек принимает её и получает приглашённую роль; на пустой стороне он становится owner. Просроченная ссылка даёт `410` и состав не меняет. Повтор того же человека не плодит второе участие. Человек с одной стороны не принимается на другую. Приглашение нанимателя в «живу сам» делает пригласившего арендодателем. На базе приглашение той же роли отвечает `403` `premium_required`; на Premium второй человек входит без статуса owner. Owner передаёт статус другому участнику своей стороны и закрывает соучастника: закрытый на следующем запросе квартиру не открывает.

## Контекст

База: `feat/membership-create-apartment` (`37bb3f5`, PR #19). R3.1 уже даёт ClaimOwner, Authorize, стороны и одного owner. Gateway для create/list/get ходит в passport. Приглашения, owner и состав — домен membership (`docs/c4.md`): gateway вызывает membership по gRPC, без бизнес-правил на краю. Passport owner не хранит; после принятия ссылки get/list уже видят новый состав через ListMembers/Authorize.

`billing` остаётся PingOnly. Настоящий entitlement — R4. Membership спрашивает порт Premium до второго человека на стороне. Заглушка не притворяется магазином: `MEMBERSHIP_PREMIUM_STUB=deny|allow|users`. Режим `users` плюс `MEMBERSHIP_STUB_DEBUG=true` включает локальные HTTP membership (`POST /debug/premium`, `POST /debug/invites/expire`) — тот же класс тестового шва, что SMS в логе identity. Покупку и GetEntitlement не делаем. Чей Premium (FR-19) в этом срезе — Premium пригласившего; плательщик-арендодатель появится вместе с настоящим billing.

Срок ссылки: 7×24 часа с `created_at` (c4). Истечение ленивое на accept. River для уборки не поднимаем. Код ссылки — 32 байта `crypto/rand`, base64url; в ответе create нет `apartment_id`. Миграции R3.1 (`000001`, `000002`) не трогаем: новая `000003_invites`.

Не входит: R3.3 закрытие стороны нанимателя, R3.4 комнаты, R4 billing HTTP, лимит числа квартир при accept, платежи R7, мобильный клиент.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan. Проверка: файл на месте.
- [x] 2. Миграция `000003_invites`, proto membership (CreateInvite, AcceptInvite, TransferOwnership, RemoveMember), OpenAPI `x-implemented` и недостающие `400`/`404`. `make generate`. Проверка: `make -C backend check` (новые RPC пока Unimplemented на gRPC, HTTP ещё 501).
- [x] 3. Domain: Invite, TTL, роли counterparty/same_side, переход resident→landlord, ошибки. Unit. Проверка: `go test ./internal/membership/internal/domain/...`.
- [x] 4. Use case create/accept/transfer/remove, порты Store/Premium/Clock/Codes, fake. Unit: истечение, повтор, чужая сторона, база `premium_required`, Premium, FR-3, передача, удаление. Проверка: `go test ./internal/membership/...`.
- [x] 5. Postgres membership и integration (уникальный owner при передаче, код приглашения, схема). Проверка: `make -C backend test-integration`.
- [x] 6. gRPC membership, stub Premium, debug HTTP, composition root. Проверка: `make -C backend check`.
- [x] 7. Gateway: клиент membership, четыре HTTP-операции, маппинг ошибок. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 8. Compose: `MEMBERSHIP_GRPC_ADDR` у gateway, stub env, зависимость gateway → membership. Проверка: стек healthy.
- [x] 9. E2e FR-4/5/6: принятие, 410, повтор, чужая сторона, база и Premium, передача owner, удаление, FR-3. `IMPLEMENTED` и фильтр operationId. Комнаты и billing HTTP остаются 501. Проверка: `make -C backend up migrate ping e2e`.
- [x] 10. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 11. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.

## Приёмка

- `POST /v1/apartments/{id}/invites` `{"kind":"counterparty"}` → `201`, `expires_at` ≈ now+7×24h, без `apartment_id`.
- Вошедший чужой `POST /v1/invites/{code}/acceptance` → `200`, квартира открывается в приглашённой роли; на пустой стороне `owner=true`.
- Та же ссылка тем же человеком ещё раз → `200`, одно участие.
- Наниматель по ссылке арендодателя остаётся нанимателем (`409`).
- Ссылка старше 7 суток → `410` `invite_expired`, состав прежний.
- «Живу сам» + принятие tenant → пригласивший `landlord`, приглашённый owner стороны tenant.
- `same_side` на базе → `403` `premium_required`, нового участника нет.
- `same_side` при Premium stub → второй человек открывает квартиру, `owner=false`, чужую квартиру пригласившего не видит, transfer/remove → `403`.
- Owner передаёт статус: в `members` owner сменился; прежний не делает transfer/remove.
- Owner удаляет соучастника: следующий `GET` закрытого → `403` `not_a_member`.
- `POST .../tenant-side/closure`, комнаты, `GET /v1/billing/entitlement` по-прежнему `501`.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-20 18:00 — ресёрч: R3.1 membership/passport/gateway, OpenAPI invite/owner, c4 Premium-порт, FR-3…FR-6. Коды — `crypto/rand`, без новой библиотеки.
- [x] 2026-12-20 — шаги 2–7: контракт, domain, use case, postgres, gRPC, gateway.
- [x] 2026-12-20 — шаги 8–9: compose stub debug, e2e 72 passed.
- [x] 2026-12-20 — шаг 10: architecture, notes, README, правило контракта.
- [x] 2026-12-20 — шаг 11: `make -C backend check-all` зелёный, e2e 72 passed.
- [x] 2026-12-20 — verifier PASS. PR #20 открыт в стеке с #19: https://github.com/wqrxssq/project_seminar/pull/20. Merge нет, roadmap не отмечен.

## Surprises & Discoveries

- CHECK `invites_ttl` (`expires_at > created_at`) не даёт e2e состарить ссылку одним `expires_at`. Debug expire сдвигает `created_at` на 8 суток назад.
- Повторный accept уже состоящего на приглашённой стороне — 200, не 409. 409 только если человек уже на другой стороне.

## Decision Log

- 2026-12-20 — gateway для invite/accept/transfer/remove вызывает membership напрямую: c4, у края нет бизнес-правил; create/list/get остаются через passport.
- 2026-12-20 — Premium — порт membership и stub `MEMBERSHIP_PREMIUM_STUB`. `deny` (база, default), `allow` (все Premium), `users` (никого, пока debug не выдаст). Настоящий billing не поднимаем.
- 2026-12-20 — Premium спрашиваем у пригласившего. FR-19 (платит арендодатель) уточнит R4 вместе с entitlement.
- 2026-12-20 — `same_side` на базе отвергается уже на create (`premium_required`). На accept второго человека на сторону Premium проверяется снова (c4). Counterparty на пустую сторону Premium не требует (TC-22).
- 2026-12-20 — повторный accept того же человека — 200 и то же участие. Ссылка до истечения многоразовая: docs требуют лишь, чтобы повтор не создавал второе членство.
- 2026-12-20 — неизвестный код — 404, без apartment_id. Просрочка — 410 `invite_expired`. В OpenAPI добавляем 400 (bind) и 404, иначе schemathesis сочтёт ответы недокументированными.
- 2026-12-20 — лимит числа квартир на accept не проверяем: FR-18 остаётся R4.
- 2026-12-20 — FR-3 меняет роль только пригласившего resident→landlord. Платежи не трогаем.
- 2026-12-20 — debug HTTP membership только при `MEMBERSHIP_STUB_DEBUG=true` в локальном compose: e2e не ждёт 7 суток и выдаёт Premium без магазина.

## Outcomes & Retrospective

Сделано: createInvite, acceptInvite, transferOwnership, removeMember; TTL 7×24h; FR-3 resident→landlord; Premium stub deny/allow/users; e2e FR-4/5/6. `check-all` зелёный.

Не сделано (вне среза): закрытие стороны нанимателя (R3.3), комнаты (R3.4), настоящий billing (R4), River-уборка просроченных ссылок, FR-19 плательщик-арендодатель.

Улучшить позже: заменить stub на gRPC billing, когда появится entitlement; уборка истекших приглашений воркером. Roadmap R3.2 отмечается после merge. PR: https://github.com/wqrxssq/project_seminar/pull/20.
