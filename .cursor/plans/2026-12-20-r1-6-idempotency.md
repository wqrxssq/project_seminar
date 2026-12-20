# ExecPlan: Idempotency-Key на gateway

- Ветка: `feat/gateway-idempotency-key`
- Шаг roadmap: R1.6
- Статус: done
- Требования: roadmap R1.6; `docs/c4.md` (повтор безопасен за счёт `Idempotency-Key`, у gateway своей Postgres нет, API ≥ 2); `backend/api/openapi.yaml` (тот же ключ и то же тело можно повторить)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Небезопасный HTTP-повтор на `api-gateway` больше не ограничивается проверкой наличия заголовка. Тот же `Idempotency-Key` и то же тело отдают сохранённый ответ, не вызывая обработчик второй раз. Тот же ключ с другим телом — конфликт. JWT, сторис, 401 без токена, outbox `content.deck.ready` и трейсы OTel остаются как были. Новых продуктовых write API нет: текущие записи по-прежнему `501`, но повтор уже настоящий.

## Контекст

База: `feat/platform-otel-traces` (`fe56cb4`), PR #13 открыт, не мержить. Стек GitHub: нижний PR #13. Gateway — strict-server по всему `openapi.yaml`. Bind oapi-codegen уже отвечает JSON 400, если нет `Idempotency-Key`. Описание параметра ещё говорит, что черновик заголовок не читает. Большинство write-операций после JWT отвечают `501`. `POST /v1/auth/codes` и refresh ключ не требуют; `POST /v1/auth/sessions` требует и остаётся публичным `501`.

`docs/c4.md`: у `api-gateway` своей базы нет; контейнер без Postgres; API ≥ 2. Значит in-memory store на одной реплике не закрывает повтор на другую реплику. Отдельный Postgres gateway запрещён. Доменное хранилище ключа понадобится, когда домены начнут писать факты в своей транзакции; сейчас до записи дело не доходит, а replay HTTP-ответа всё равно нужен на краю.

Решение (ADR 0010): край хранит отпечаток и ответ в бакете JetStream KV `IDEMPOTENCY`. Это не база домена и не Postgres gateway. NATS уже в стеке, `nats.go` уже в ADR 0005 (v1.56.0 — последняя на 2026-12-20). Если KV недоступен, небезопасная запись отвечает 503: принять команду без записи ключа нельзя. Строка c4 «JetStream молчит — команды доменов проходят» остаётся про outbox после принятой команды.

Семантика — `draft-ietf-httpapi-idempotency-key-header-09` (2026-11-21): нет ключа → 400; ключ с другим отпечатком → 422; повтор, пока первый запрос ещё идёт → 409; готовый повтор → тот же статус и тело. Ошибки проекта — схема `Error`, не problem+json. Отпечаток: метод, путь, query и сырое тело. Ключ скоупится субъектом JWT (для публичного auth — пустой субъект). Ключ в KV — SHA-256, потому что KV допускает только `[-/_=.a-zA-Z0-9]`. TTL бакета 24 часа. 5xx кроме 501 не сохраняем: повтор может пройти. 501 сохраняем, иначе на черновике нельзя доказать replay и конфликт.

Решения, которые уже нельзя пересматривать:

- ADR 0001: `platform` без доменного знания; сервисы не импортируют друг друга.
- ADR 0005: NATS — `nats.go` JetStream. Новую библиотеку не берём.
- Сгенерированный код руками не править. Путь репозитория с пробелом.
- Не делать R2 login, R3+, mobile. Roadmap не отмечать до merge.
- Compose project: `kvartirnik`. После e2e стек остановить.

Раскладка:

```
backend/internal/platform/idempotency/     Store, memory, fingerprint, HTTP middleware
backend/internal/platform/natsx/           OpenKeyValue
backend/internal/gateway/                  NATS_URL, бакет KV, middleware на handler
backend/api/openapi.yaml                   описание ключа, 409/422
backend/tests/e2e/test_gateway.py          повтор и конфликт
```

Порядок шагов держит `make check` зелёным после каждого коммита.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan (этот файл). Проверка: файл на месте, шаблон заполнен.
- [x] 2. ADR 0010: KV вместо Postgres gateway. Проверка: файл в `.cursor/docs/adr/`.
- [x] 3. `platform/idempotency`: Store, memory, fingerprint, unit. Проверка: `go test ./internal/platform/idempotency`, `make -C backend check`.
- [x] 4. NATS KV store + `natsx.OpenKeyValue`. Integration: create/get, повтор create. Проверка: `go test -tags=integration ./internal/platform/idempotency`, `make -C backend check`.
- [x] 5. HTTP middleware: replay, 422, 409, пропуск GET и запросов без ключа. Unit с memory store и счётчиком вызовов. Проверка: `go test ./internal/platform/idempotency ./internal/gateway/...`, `make -C backend check`.
- [x] 6. Gateway и compose: `NATS_URL`, бакет, middleware после JWT. Проверка: `make -C backend check`.
- [x] 7. OpenAPI: убрать «do not read the header yet», описать replay/TTL/422/409, `make generate`. Проверка: `make -C backend check`.
- [x] 8. E2e: тот же ключ и тело → тот же 501; тот же ключ и другое тело → 422. JWT/сторис/401 без регрессии. Проверка: `make -C backend up migrate ping e2e`, затем `make down`.
- [x] 9. Документация: `architecture.md`, `notes.md`, `backend/README.md`, правило platform. Roadmap не отмечать. Проверка: пути совпадают с репозиторием.
- [x] 10. `make -C backend check-all`. Стек остановить. verifier — у оркестратора.

## Приёмка

- `make -C backend check-all` зелёный.
- `GET /ping` 200; `GET /v1/stories` с stub JWT — 200 и четыре карточки; без токена — 401.
- `POST /v1/apartments` без ключа — 400; с ключом — 501; повтор с тем же ключом и телом — тот же 501; тот же ключ и другое тело — 422 `idempotency_key_reused`.
- Outbox `content.deck.ready` опубликован.
- Unit: обработчик на повторе не вызывается второй раз.
- Gateway по-прежнему без Postgres. Compose не поднимает Redis.

## Progress

- [x] 2026-12-20 14:50 — ресёрч: c4 запрещает Postgres у gateway; API ≥ 2; nats.go v1.56.0 последняя; IETF draft-09 даёт 422/409; запись доменов ещё 501.
- [x] 2026-12-20 14:55 — шаг 1: план записан, ветка `feat/gateway-idempotency-key`.
- [x] 2026-12-20 15:00 — шаг 2: ADR 0010.
- [x] 2026-12-20 15:05 — шаг 3: memory store и fingerprint, `make check` зелёный.
- [x] 2026-12-20 15:10 — шаг 4: JetStream KV, integration зелёный.
- [x] 2026-12-20 15:20 — шаг 5: middleware, повтор не вызывает handler второй раз.
- [x] 2026-12-20 15:25 — шаг 6: gateway и compose, unit replay/conflict.
- [x] 2026-12-20 15:30 — шаг 7: openapi и generate, redocly без ошибок.
- [x] 2026-12-20 15:35 — шаг 8: e2e 37 passed, стек остановлен.
- [x] 2026-12-20 15:40 — шаг 9: architecture, notes, README, правила.
- [x] 2026-12-20 15:50 — `make -C backend check-all` зелёный, e2e 37 passed, стек остановлен. verifier — у оркестратора.
- [x] 2026-12-20 16:20 — verifier PASS, PR #14 открыт в стеке с #13: https://github.com/wqrxssq/project_seminar/pull/14. Merge нет, roadmap не отмечен.
- [x] 2026-12-20 16:15 — PR #14 влит в master (`b9e55b2`). Roadmap R1.6 отмечен в wrap-up R2.

## Surprises & Discoveries

- `POST /v1/auth/codes` не требует `Idempotency-Key`; middleware не должен требовать ключ там, где его нет в контракте.
- JetStream KV — не отдельная СУБД, а stream `KV_<bucket>`. Для c4 это по-прежнему NATS, не база gateway.
- Ключ KV не принимает произвольную строку OpenAPI, поэтому storage key — SHA-256.

## Decision Log

- 2026-12-20 — хранилище: JetStream KV, не Postgres gateway и не in-memory — c4: своей базы нет, API ≥ 2; доменный store нечем проверить, пока write = 501 (ADR 0010).
- 2026-12-20 — 422 на другой отпечаток и 409 на незавершённый повтор — draft-ietf-httpapi-idempotency-key-header-09.
- 2026-12-20 — при недоступном KV небезопасная запись отвечает 503 — иначе повтор перестаёт быть безопасным.
- 2026-12-20 — новую библиотеку не берём: `nats.go` уже в ADR 0005.

## Outcomes & Retrospective

Сделано: gateway после JWT сохраняет отпечаток и ответ небезопасного запроса в JetStream KV `IDEMPOTENCY`. Повтор с тем же ключом и телом отдаёт сохранённый ответ; другое тело — 422; незавершённый повтор — 409. Postgres у gateway нет. Unit ловит, что handler на повторе не вызывается. E2e: `POST /v1/apartments` с тем же ключом снова 501, с другим телом — 422. JWT, сторис, 401 и outbox без регрессии.

Не входит: R2 login, доменная идемпотентность записи факта, mobile. PR #14 влит: https://github.com/wqrxssq/project_seminar/pull/14.

Когда домен начнёт писать, ему всё равно нужна своя идемпотентность в транзакции факта: TTL края 24 часа, кэш может истечь.
