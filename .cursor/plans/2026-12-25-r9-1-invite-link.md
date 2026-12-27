# ExecPlan: ссылка приглашения и превью квартиры по коду

- Ветка: `feat/membership-invite-link`
- Шаг roadmap: R9.1
- Статус: done
- Требования: FR-4, US-4, NFR-10; TC-04, TC-05

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник стороны создаёт приглашение и получает не только сырой код, но и ссылку, которую телефон может отправить. Вошедший человек до accept открывает код и видит, в какую квартиру и в какую роль его зовут, срок и вид ссылки. Accept по-прежнему живёт 7×24 часа, повтор не плодит второе участие, чужая сторона даёт конфликт, просрочка — `410` `invite_expired`. Превью не выдаёт состав, документы и чужие квартиры.

## Контекст

База: `master` (`10b05ed`). Сейчас `POST /v1/apartments/{apartmentId}/invites` отдаёт `Invite { code, kind, expires_at }`, описание говорит, что код не называет квартиру. `POST /v1/invites/{code}/acceptance` уже есть. `GET` превью по коду нет.

Домен приглашения — `membership` (`docs/c4.md`). Gateway ходит в membership по gRPC, чужой код сервиса не импортирует. У квартиры в OpenAPI нет адреса: идентичность — UUID. Код — 32 байта `crypto/rand`, base64url; lookup только по непрозрачному значению.

Клиент — Expo, `mobile/app.json` задаёт `scheme: "kvartirnik"`. C4: единственные клиенты — iOS и Android, веб-клиента нет. Universal Links / App Links требуют домен, AASA и `assetlinks.json`; аккаунтов магазинов и домена в этом пункте нет (M19, P, H позже). Экраны M12 в этот пункт не входят: только контракт, generated client и бэкенд.

Правила: contract-first `24-api-contract.mdc`, слои `21-backend-architecture.mdc`, тесты `22-backend-testing.mdc`. Generated (`*.gen.go`, `*.pb.go`, `sqlcgen/`, `mobile/src/api/generated/`) руками не править.

Не входит: R9.2–R9.4, экраны M8–M13, R10, P, H, merge, отметка `roadmap.md`.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл на месте.
- [x] 2. Proto `PreviewInvite`, `make -C backend generate` — проверка: `buf lint`, membership по-прежнему собирается (RPC пока Unimplemented).
- [x] 3. Use case `PreviewInvite`: живой код отдаёт apartment_id, invited role, kind, expires_at; неизвестный — not found; просроченный — expired; состав не меняется. Unit. Проверка: `go test ./internal/membership/internal/app/...`.
- [x] 4. gRPC `PreviewInvite`, composition root, unit grpcserver. Проверка: `go test ./internal/membership/...`.
- [x] 5. OpenAPI: поле `url` у `Invite`, `GET /v1/invites/{code}` (`getInvite`), `x-implemented: true`. `make generate`, gateway собирает deep link из `INVITE_LINK_BASE`, клиент membership, unit. `pnpm -C mobile gen:api`. Проверка: `make -C backend check`, `pnpm -C mobile check`.
- [x] 6. Integration: превью читает ту же строку invites, что accept. Проверка: `make -C backend test-integration`.
- [x] 7. E2e: url в create, превью до accept без членства, 401/404/410, accept-семантика на месте. `IMPLEMENTED` + `getInvite`. Проверка: `make -C backend up migrate ping e2e`.
- [x] 8. Документация: `architecture.md`, `notes.md`, `24-api-contract.mdc`, `backend/README.md`. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 9. `make -C backend check-all`, `pnpm -C mobile check`, `pnpm -C mobile doctor:expo`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора. Push и PR после PASS.

## Приёмка

- `POST /v1/apartments/{id}/invites` `{"kind":"counterparty"}` → `201`, есть `code`, `kind`, `expires_at` и `url` вида `kvartirnik://invites/{code}` (или база из `INVITE_LINK_BASE`). В create по-прежнему нет `apartment_id`.
- Вошедший чужой `GET /v1/invites/{code}` → `200` `{ apartment_id, role, kind, expires_at }`. Нет `members`, документов, комнат. `GET` квартиры до accept по-прежнему `403`.
- Без bearer превью → `401`. Неизвестный код → `404`. Ссылка старше 7 суток → `410` `invite_expired`, состав прежний.
- Accept, повтор, чужая сторона, live-in → landlord — как в текущих e2e.
- `make -C backend check-all` зелёный. Generated mobile совпадает с OpenAPI.

## Progress

- [x] 2026-12-25 19:33 — ресёрч: OpenAPI Invite, membership Create/Accept, c4 phone-only, Expo scheme `kvartirnik`, docs Expo linking 2026. Universal Links отложены: нет домена.
- [x] 2026-12-25 — шаг 1: ExecPlan, коммит `docs(plans): add r9.1 invite link execplan`.
- [x] 2026-12-25 — шаг 2: proto `PreviewInvite`, generate.
- [x] 2026-12-25 — шаг 3: use case и unit.
- [x] 2026-12-25 — шаг 4: gRPC membership.
- [x] 2026-12-25 — шаг 5: OpenAPI, gateway, generated mobile.
- [x] 2026-12-25 — шаг 6: integration preview против Postgres.
- [x] 2026-12-25 — шаг 7: e2e 153 passed.
- [x] 2026-12-25 — шаг 8: architecture, notes, правило контракта, README.
- [x] 2026-12-25 — шаг 9: `check-all` зелёный (e2e 153), `pnpm -C mobile check` и `doctor:expo` 20/20. Первый `doctor:expo` упал на React Native Directory («unexpected server response»); повтор прошёл. Стек остановлен. verifier и PR — у оркестратора.

## Surprises & Discoveries

- У `Apartment` нет адреса: превью называет квартиру UUID, роль, kind и срок.
- Create invite сейчас проверяет `"apartment_id" not in body`: это остаётся, квартиру открывает только превью после входа.
- grpcserver `memStore` раньше не хранил invites: preview в unit gRPC потребовал карту кодов.
- `pnpm -C mobile doctor:expo` один раз упал на проверке React Native Directory с «unexpected server response»; повтор сразу дал 20/20. Это внешний API, не пакеты проекта.

## Decision Log

- 2026-12-25 — в ответе create поле `url`: deep link `kvartirnik://invites/{code}`. Причина: `scheme` уже `kvartirnik`, c4 не обещает веб, Universal Links требуют домен и associated domains, которых нет до M19/P. HTTPS-ссылку позже можно включить через `INVITE_LINK_BASE` без смены контракта. ADR не нужен: граница сервисов и протокол те же.
- 2026-12-25 — URL собирает gateway, не membership: схема приложения — представление края, membership хранит код и факты приглашения.
- 2026-12-25 — превью `GET /v1/invites/{code}`, operationId `getInvite`, bearer обязателен (US-4: сначала вход). Тело: `apartment_id`, `role` (приглашённая), `kind`, `expires_at`. Комнаты, members и документы не отдаём.
- 2026-12-25 — просроченное превью — `410` `invite_expired` без apartment_id. Неизвестный код — `404`. Превью не пишет membership.
- 2026-12-25 — `url` обязателен в `Invite`: новое поле, старые `code`/`kind`/`expires_at` на месте.

## Outcomes & Retrospective

Сделано: create invite отдаёт обязательный `url` (`kvartirnik://invites/{code}` или `INVITE_LINK_BASE`); вошедший `GET /v1/invites/{code}` показывает `apartment_id`, приглашённую роль, kind и срок без состава и документов. Accept, 7 суток, повтор и чужая сторона не менялись. Контракт аддитивный, generated mobile пересобран. `roadmap.md` не отмечен до merge. PR: https://github.com/wqrxssq/project_seminar/pull/55. M12 позже влил эту ветку в мобильный стек.

Не сделано в этом пункте: Universal Links (нужен домен M19/P), UI шаринга и превью (M12). HTTPS-базу можно включить через `INVITE_LINK_BASE` без смены схемы.
