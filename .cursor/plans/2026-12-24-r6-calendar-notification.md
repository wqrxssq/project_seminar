# ExecPlan: Задачи месяца, день срока, `task.due`, доставка пушей

- Ветка: `feat/calendar-tasks-notifications`
- Шаг roadmap: R6
- Статус: done (PR #37 открыт, не влит)
- Требования: FR-11, FR-13, FR-15, NFR-9; US-11, US-13, US-15; TC-15, TC-17, TC-19; `docs/c4.md` (calendar, notification, «День срока», close tenant side шаг 4)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник квартиры видит задачи показаний по каждому счётчику, задачу платежа месяца и задачи обслуживания. Сдача показания снимает задачу только этого счётчика. В день срока calendar спрашивает membership, кому слать пуш сейчас, и пишет `task.due`. Notification читает токены устройств в момент отправки, не шлёт выключенный тип и не повторяет пуш на следующий день. Напоминание о сроке документа ставится за 14 дней по событию `document.dated`. APNs и FCM стоят за портом; в compose работает fake-адаптер без платных аккаунтов.

## Контекст

База: `master` (`501d583`, R5 влит). `calendar` и `notification` пока `process.PingOnly`. Compose уже поднимает `calendar`, `calendar-db` (хост 18088), `notification`, `notification-db` (18091). Миграции — только черновик `app_meta`. Gateway на теги `calendar` и `notification` отвечает 501. Идемпотентность 501 сейчас проверяется на `POST /v1/apartments/{id}/tasks`.

Потоки (c4):

1. Metering уже публикует `meter.registered` и `reading.committed`. Calendar открывает задачу показания текущего месяца и закрывает задачу этого счётчика.
2. Задача платежа открывается из проекции месяца calendar. Закрытие — inbox `payment.settled`. HTTP payments не реализуется (R7).
3. Участник добавляет обслуживание с названием и `due_on`. Завершение (`maintenance.completed`) в OpenAPI нет — не добавляем.
4. Worker calendar раз в минуту выбирает открытые задачи, у которых `due_on` попал в окно часовых поясов, спрашивает membership `ListMembers` сейчас, пишет outbox `task.due` с уже известными получателями.
5. Notification inbox на `task.due` читает предпочтения, в момент отправки зовёт identity `ListUserDevices`, шлёт через порт PushSender. Ключ доставки: пользователь, задача, локальный день срока, тип.
6. `document.dated` потребляет calendar. Documents HTTP нет (R7). Контракт inbox фиксируется здесь.
7. После close tenant side ушедший на следующем запросе calendar получает 403; landlord видит задачи. В день срока список получателей закрытой стороны пуст.

Не входит: R5, R7 payments/documents/history HTTP, R8, mobile, H, merge, отметка roadmap.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan и ADR дня срока / пуш-адаптеров — проверка: файлы на месте.
- [x] 2. Контракт: proto `calendar.v1`, `notification.v1`, identity `ListUserDevices` и timezone; OpenAPI calendar/notification/`putDevice.timezone`; sqlc; миграции calendar/notification (домен + River 002–008 по файлу + outbox/inbox) и identity timezone. `make generate`. Проверка: generate проходит.
- [x] 3. Identity: timezone на устройстве, `ListUserDevices`. Unit. Проверка: `go test ./internal/identity/...`.
- [x] 4. Domain и use case calendar: задачи, получатели, `document.dated`, день срока. Unit. Проверка: `go test ./internal/calendar/...`.
- [x] 5. Domain и use case notification: предпочтения, уникальная доставка, выключенный тип. Unit. Проверка: `go test ./internal/notification/...`.
- [x] 6. Postgres, gRPC, NATS, fake/live push-адаптеры, composition root calendar и notification. Integration. Проверка: `make -C backend check` и `test-integration`.
- [x] 7. Gateway: клиенты calendar/notification, HTTP, `x-implemented`, timezone на `putDevice`. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 8. Compose: gRPC, membership/passport/identity у соседей, `PUSH_ADAPTER=fake`, debug clock. Проверка: стек healthy.
- [x] 9. E2e TC-15, TC-17 (fake), TC-19 (inbox/debug), 401/403/404, schemathesis. 501-пример идемпотентности переезжает на payments. `IMPLEMENTED` дополняется. Проверка: `make -C backend up migrate ping e2e`.
- [x] 10. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать.
- [x] 11. `make -C backend check-all`. Стек остановить. verifier — у оркестратора.
- [x] 12. Collapse id: SHA-256 hex ≤ 64 байт, FCM без `collapse_key`. Проверка: unit `TestCollapseIDFitsAPNsAndStaysStable`.
- [x] 13. Sweep берёт active-квартиры у passport, платёж открывается без listTasks и без счётчика. Проверка: unit + e2e `test_payment_due_without_listing_tasks_or_meters`.
- [x] 14. Повторный `make -C backend check-all`. Стек остановить. verifier — у оркестратора.
- [x] 15. Повторный `document.dated` двигает `due_on` и месяц напоминания; после снятия даты следующее событие с окончанием открывает ту же задачу. Unit, integration, e2e. Проверка: `go test ./internal/calendar/...` и `make -C backend test-integration`.
- [x] 16. Документация: `architecture.md`, `notes.md`. Roadmap не отмечать.
- [x] 17. `make -C backend check-all`. Стек остановить. verifier — у оркестратора.

## Приёмка

- Два счётчика без показаний → две открытые задачи чтения. Сдача по одному снимает только его задачу.
- Задача платежа открыта при одной стороне и при двух. Inbox `payment.settled` закрывает месяц.
- Задача обслуживания видна второй стороне на `due_on`.
- Чужак — 403 `not_a_member`; неизвестный UUID квартиры — 404; битый UUID — 400; без bearer — 401.
- После close tenant side ушедший получает 403 на calendar; landlord видит задачи.
- В день срока fake-адаптер пишет `dev push dispatched` без сырого токена. На следующий день нового пуша нет. Выключенный тип не доставляется, задача в календаре остаётся.
- `document.dated` с окончанием 30 ноября ставит напоминание на 16 ноября; без даты напоминания нет; пользователь без видимости не в получателях.
- Повторный `document.dated` с другой датой окончания двигает `due_on` той же задачи. Пустая дата или `deleted` закрывает напоминание. Восстановленная дата открывает ту же задачу на новый день напоминания.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-24 23:27 — ресёрч: stubs calendar/notification, OpenAPI, c4, metering events, identity devices, R5 как образец. FCM: `firebase.google.com/go/v4` v4.23.0 (2026-11-11). APNs: `sideshow/apns2` v0.25.0 (2024-10-25) без коммитов 12 месяцев; боевой адаптер — HTTP/2 + JWT из ADR 0005.
- [x] 2026-12-24 — шаг 1: ExecPlan и ADR.
- [x] 2026-12-24 — шаги 2–3: контракт, generate, identity timezone и ListUserDevices. HTTP calendar/notification ещё 501.
- [x] 2026-12-24 — шаг 4: domain/app calendar, unit зелёный.
- [x] 2026-12-24 — шаг 5: domain/app notification, unit зелёный.
- [x] 2026-12-24 — шаг 6: адаптеры, composition root, ListMembers.tenant_generation, integration зелёный.
- [x] 2026-12-24 — шаг 7: gateway HTTP calendar/notification, timezone на putDevice, 501-идемпотентность на payments receipt.
- [x] 2026-12-24 — шаг 8: compose gRPC calendar/notification, PUSH_ADAPTER=fake, debug clock; стек healthy.
- [x] 2026-12-24 — шаг 9: e2e 127 passed, включая TC-15/17/19 и schemathesis.
- [x] 2026-12-24 — шаг 10: architecture, notes, README, 24-api-contract.
- [x] 2026-12-24 — шаг 11: `make -C backend check-all` зелёный, e2e 127 passed.
- [x] 2026-12-25 — шаг 12: collapse id = SHA-256 hex, FCM без collapse_key, ADR 0014.
- [x] 2026-12-25 — шаг 13: passport `ListActiveApartmentIDs`, sweep открывает платёж без listTasks.
- [x] 2026-12-25 — шаг 14: due-day e2e ждёт доставку до 60 с; `make -C backend check-all` зелёный, e2e 128 passed.
- [x] 2026-12-25 — шаг 15: `TestDocumentDatedMovesDueAndReopensReminder` падал до правки (`due_on` оставался 2026-11-16, закрытая задача не открывалась). `syncDocumentTask` обновляет ту же строку.
- [x] 2026-12-25 — шаг 16: architecture и notes описывают follow/reopen напоминания.
- [x] 2026-12-25 — шаг 17: `make -C backend check-all` зелёный на чистых томах, e2e 129 passed. Стек остановлен.
- [x] 2026-12-25 — verifier PASS. PR #37 открыт в master: https://github.com/wqrxssq/project_seminar/pull/37. Merge нет.

## Surprises & Discoveries

- 2026-12-24 — scratch без zoneinfo: identity и notification импортируют `_ "time/tzdata"`.
- 2026-12-24 — encoding/json принимает тело `null` в struct; gateway отвергает его до bind.
- 2026-12-24 — debug `/debug/document-dated` принимает тот же snake_case, что inbox `document.dated`.
- 2026-12-25 — verifier: сырой collapse id 93–103 байта, APNs лимит 64; sweep не видел квартиру без счётчика и без GET /tasks.
- 2026-12-25 — после каталога passport due-day e2e не успевал за 20 с: inbox обрабатывает `task.due` всех квартир стека. Ожидание доставки поднято до 60 с.
- 2026-12-25 — второй verifier: повторный `document.dated` не двигал `due_on` и не открывал закрытое напоминание. `syncDocumentTask` только вставлял или закрывал.
- 2026-12-25 — первый `check-all` после правки напоминания упал на старом e2e пуша документа: тома compose хранили 2170 квартир, outbox `task.due` не успел опубликоваться за 60 с. Повтор на `down -v`.

## Decision Log

- 2026-12-24 — день срока месячных задач показаний и платежа — последний календарный день этого месяца. SRS/PRD день не называют; обслуживание берёт `due_on`; документ — окончание минус 14 дней (ADR 0012).
- 2026-12-24 — локальный день: необязательное IANA `timezone` на `PUT /v1/me/devices`. Пустое поле не ломает старых клиентов и даёт `UTC` (ADR 0012).
- 2026-12-24 — неизвестная квартира на calendar — 404: после отказа `membership.Authorize` calendar спрашивает passport `GetApartment`. Metering по-прежнему отвечает 403 на неизвестный UUID.
- 2026-12-24 — FCM: официальный `firebase.google.com/go/v4` v4.23.0. APNs: свой HTTP/2-клиент на stdlib и `golang-jwt/jwt/v5`, потому что `sideshow/apns2` не поддерживается, а свежие форки незрелые (ADR 0013). Compose: `PUSH_ADAPTER=fake`.
- 2026-12-24 — inbox `document.dated`: `document_id`, `apartment_id`, `expires_on` (пусто — снять), `visibility` `both_sides`|`own_side`, `author_user_id`, `author_role`, `tenant_generation`, `deleted`. Inbox `payment.settled`: `apartment_id`, `month`.
- 2026-12-24 — e2e не ждёт конец месяца: `CALENDAR_STUB_DEBUG` / `NOTIFICATION_STUB_DEBUG` и `POST /debug/today`. Fake push пишет лог `dev push dispatched` и `GET /debug/deliveries` без токена.
- 2026-12-24 — complete maintenance не добавляем: операции нет в OpenAPI, R6 этого не требует.
- 2026-12-24 — calendar не ставит `due_requested` на задаче: окно поясов `[utc_today-1, utc_today+1]` требует повторного `task.due`, пока локальный день пользователя ещё не совпал с `due_on`. Один пуш держит уникальный ключ notification (ADR 0012).
- 2026-12-25 — провайдеру уходит SHA-256 hex ключа доставки (64 байта). FCM `collapse_key` не ставим: notification-сообщения его игнорируют, лимит четыре ключа. Повтор держит UNIQUE Postgres и Android `tag` (ADR 0014).
- 2026-12-25 — calendar узнаёт квартиры через passport `ListActiveApartmentIDs` на каждом sweep. События `apartment.created` нет, passport без NATS; чужую БД calendar не читает.
- 2026-12-25 — у документа одна задача (`tasks_document_uidx`). Повторный `document.dated` обновляет `due_on`/`month` и при необходимости ставит `status=open` на той же строке. Схему не меняем.

## Outcomes & Retrospective

Calendar и notification живые. Месячные задачи показаний и платежа имеют `due_on` в последний день месяца. Fake-адаптер пишет `dev push dispatched` без токена. FR-15 закрыт inbox `document.dated`: повтор события двигает `due_on` той же задачи, снятая дата закрывает напоминание, восстановленная дата открывает его снова. Identity отдаёт `ListUserDevices`. Collapse id провайдера — SHA-256 hex. Sweep открывает платёж по каталогу passport. `check-all` после правки напоминания зелёный, e2e 129 passed. verifier PASS. PR: https://github.com/wqrxssq/project_seminar/pull/37. Срез конца R8 пункт заново не делал: #37 открыт, CI зелёный. Roadmap не отмечен до merge.
