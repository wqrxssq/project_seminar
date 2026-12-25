# ExecPlan: Платежи, документы, история Premium

- Ветка: `feat/payments-documents-history`
- Шаг roadmap: R7
- Статус: done (PR #38 открыт в стеке с #37, не влит)
- Требования: FR-12, FR-14, FR-16, FR-7 (видимость документов после close), NFR-4, NFR-7, NFR-14, NFR-15; US-12, US-14, US-16; TC-16, TC-18, TC-19 (живой путь), TC-20, TC-11; `docs/c4.md` (payments, documents, history, события, close tenant side шаги 2–3)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник квартиры отмечает месячный платёж: при двух сторонах наниматель может прикрепить чек JPEG/PNG/PDF, месяц закрывает только подтверждение арендодателя; при одной стороне взнос закрывает месяц. Документ до 20 МБ хранится с видимостью «обе стороны» или «только моя сторона»; чужой личный файл не скачивается даже по прямой ссылке. После закрытия стороны нанимателя общий документ ушедшего поколения видит арендодатель и не видит следующий наниматель, личный не видит никто. На Premium лента истории показывает замены техники, выполненное обслуживание и подтверждённые платежи; на базе — `premium_required`. Запись истории переживает уход нанимателя.

## Контекст

База: `feat/calendar-tasks-notifications` (`006a5e0`, PR #37). `payments`, `documents`, `history` пока `process.PingOnly`. Compose уже поднимает их и БД (хост 18086/18087/18089). Gateway на эти теги отвечает 501. Идемпотентность 501 сейчас проверяется на `POST .../payments/{month}/receipt`. Calendar уже потребляет inbox `payment.settled` (`apartment_id`, `month`) и `document.dated` (`document_id`, `apartment_id`, `expires_on` пустой снимает, `visibility`, `author_user_id`, `author_role`, `tenant_generation`, `deleted`). Повтор dated двигает `due_on` и открывает задачу снова. Контракт не ломать. R6 e2e ещё кормит debug `/debug/document-dated` и `/debug/payment-settled` — debug оставить.

Media сегодня принимает JPEG/PNG для фото показаний и отвергает PDF. Документы и чеки допускают PDF до 20 МБ. Скачивание media сейчас только `membership.Authorize`. NFR-7: own_side документ другой стороне не отдаётся. Media таблицы documents не читает: на скачивании документа media спрашивает documents `AuthorizeDownload`.

Passport `updateAppliance` — правка, не замена. OpenAPI `createAppliance` говорит, что поздняя замена — факт `appliance.replaced`. `createMaintenanceTask` говорит, что завершение — `maintenance.completed` и операции в черновике нет. FR-16 и TC-20 требуют ленту с заменами, обслуживанием и подтверждёнными платежами. Добавляются неломающие операции: `POST .../appliances/{applianceId}/replacement` и `POST .../tasks/{taskId}/completion`. Passport получает outbox/NATS.

Образцы: `internal/metering` + `internal/media` (R5), `internal/calendar` (R6), `internal/billing` (Premium). Гексагональная раскладка — `architecture.md`.

Не входит: R8, mobile, H, merge, отметка roadmap, повторная реализация R5/R6.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan — проверка: файл на месте.
- [x] 2. Контракт: proto payments/documents/history, passport `ReplaceAppliance`, calendar `CompleteMaintenanceTask`, documents `AuthorizeDownload`; OpenAPI живые операции + replacement/completion; sqlc; миграции. `make generate`. Проверка: generate проходит.
- [x] 3. Media: purpose `payment_receipt`/`document`, PDF только для них, скачивание документа спрашивает documents. Unit. Проверка: `go test ./internal/media/...`.
- [x] 4. Passport: outbox `appliance.replaced` на replacement, PATCH не публикует. Unit. Проверка: `go test ./internal/passport/...`.
- [x] 5. Calendar: complete maintenance закрывает задачу и пишет `maintenance.completed`. Unit. Проверка: `go test ./internal/calendar/...`.
- [x] 6. Payments, documents, history: domain/app/adapters, composition root. Unit + integration. Проверка: `make -C backend check` и `test-integration`.
- [x] 7. Gateway: клиенты, HTTP, `x-implemented`, PDF в `getObject`. 501-идемпотентность переезжает на landlord apartments. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 8. Compose: gRPC, membership/media/billing/nats у соседей. Проверка: стек healthy.
- [x] 9. E2e TC-16, TC-18, TC-19 живой путь, TC-20, TC-11 документы/история, 401/403. `IMPLEMENTED` дополняется. Проверка: `make -C backend up migrate ping e2e` на чистых томах.
- [x] 10. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать.
- [x] 11. `make -C backend check-all`. Стек остановить. verifier — у оркестратора.

## Приёмка

- Две стороны: чек PDF виден арендодателю, задача платежа открыта. Подтверждение без чека закрывает месяц. Наниматель при живом арендодателе месяц сам не закрывает. Одна сторона: взнос без чека закрывает месяц.
- PDF гарантии до 20 МБ «обе стороны» открывается у второй стороны. «Только моя сторона» нет в списке другой стороны и не скачивается. Арендодатель удаляет файл нанимателя. Файл больше 20 МБ не сохраняется.
- Документ с окончанием 30 ноября: после живого `document.dated` напоминание 16 ноября. Debug R6 не ломается.
- База: история `premium_required`. Premium: замена техники, close tenant side, арендодатель видит тот же текст. Общий документ ушедшего поколения виден арендодателю и скрыт от следующего нанимателя; личный не виден никому.
- `make -C backend check-all` зелёный.

## Progress

- [x] 2026-12-25 01:19 — ресёрч: stubs, OpenAPI, c4, R5/R6 образцы, inbox calendar, media download.
- [x] 2026-12-25 — шаги 1–3: план, контракт, media PDF и AuthorizeDownload.
- [x] 2026-12-25 — шаг 4: passport replacement пишет `appliance.replaced`; PATCH нет.
- [x] 2026-12-25 — шаг 5: complete maintenance закрывает задачу и пишет `maintenance.completed`.
- [x] 2026-12-25 — шаг 6: payments/documents/history живые composition roots; unit и integration зелёные.
- [x] 2026-12-25 — шаг 7: gateway ходит в payments/documents/history, replacement и completion. Landlord остаётся 501.
- [x] 2026-12-25 — шаг 8: compose поднимает живые payments/documents/history; media знает documents; passport знает NATS. Ping всех сервисов зелёный.
- [x] 2026-12-25 — шаг 9: e2e TC-16/18/19/20/11 на чистых томах; 149 passed. Идемпотентность replay/reuse на живом receipt POST.
- [x] 2026-12-25 — шаг 10: architecture, notes, README, 24-api-contract. Roadmap не отмечен.
- [x] 2026-12-25 — шаг 11: `check-all` зелёный на чистых томах; 149 e2e passed. Стек остановлен.
- [x] 2026-12-25 — verifier PASS. PR #38 открыт в стеке с #37: https://github.com/wqrxssq/project_seminar/pull/38. Merge нет.

## Surprises & Discoveries

- 2026-12-25 — `make test-integration` один раз упал на `TestNATSCreateRejectsDuplicate`: Docker не отдал mapped port 4222/tcp. Повтор того же пакета и полный прогон прошли. Это флак testcontainers, не схема R7.
- 2026-12-25 — после R7 единственная 501-операция — `GET /v1/landlord/apartments`. Идемпотентность на GET не действует, поэтому replay/reuse проверяются на живом `POST .../payments/{month}/receipt`. 501 остаётся на landlord GET.
- 2026-12-25 — media и documents зависят друг от друга по gRPC. Compose: documents ждёт media, media documents не ждёт. Иначе `up --wait` встаёт в цикл, как billing ↔ membership.

## Decision Log

- 2026-12-25 — замена техники: `POST /v1/apartments/{apartmentId}/appliances/{applianceId}/replacement` с тем же `ApplianceWrite`, что PATCH. Тот же id, новое имя/комната, outbox `appliance.replaced`. PATCH остаётся правкой и событие не пишет. Create тоже не замена. Причина: OpenAPI отделяет правку от факта `appliance.replaced`; FR-16/TC-20 требуют запись замены; текущий черновик факт не испускает.
- 2026-12-25 — завершение обслуживания: `POST /v1/apartments/{apartmentId}/tasks/{taskId}/completion`. Любой текущий участник закрывает открытую задачу `maintenance` и пишет `maintenance.completed`. Причина: FR-16 и `HistoryEntry.kind=maintenance_completed`; OpenAPI прямо говорит, что завершение — этот факт и операции в черновике нет.
- 2026-12-25 — чек может прикрепить любой текущий участник. FR-12 называет нанимателя, запрета для арендодателя нет. Двусторонний месяц чек не закрывает.
- 2026-12-25 — `payment.settled` пишут и `confirmPayment`, и односторонний `submitPayment`: иначе calendar не закроет задачу единственной стороны (FR-11).
- 2026-12-25 — история открывается, если Premium есть у вызывающего или у арендодателя/жильца этой квартиры. Источник: OpenAPI billing («Premium арендодателя открывает … history»). Как `same_side` в membership.
- 2026-12-25 — скачивание документа: media после membership зовёт documents `AuthorizeDownload(user_id, object_id)`. Чек и фото показания остаются на membership: чек виден обеим сторонам (FR-12). Media чужие таблицы не читает.
- 2026-12-25 — текст ленты хранится в history на момент факта: «Замена техники: {name}», «Обслуживание: {title}», «Платёж {month} подтверждён». TC-20 требует тот же текст после close.

## Outcomes & Retrospective

R7 закрыт в ветке `feat/payments-documents-history`. Живые payments, documents и history; замена техники и завершение обслуживания пишут факты для ленты. `make -C backend check-all` зелёный, e2e 149 passed. verifier PASS. PR: https://github.com/wqrxssq/project_seminar/pull/38 в стеке с #37. Срез конца R8 пункт заново не делал: #38 открыт, CI зелёный. Roadmap не отмечен до merge.
