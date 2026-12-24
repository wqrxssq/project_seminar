# ExecPlan: Счётчики, показания месяца, presigned PUT, object.committed

- Ветка: `feat/metering-readings-media`
- Шаг roadmap: R5
- Статус: done
- Требования: FR-9, FR-10, NFR-3, NFR-5, NFR-6, NFR-13, NFR-14, NFR-15; US-9, US-10; TC-13, TC-14, TC-29, TC-30; `docs/c4.md` (metering, media, «Сдать показание»)

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Участник квартиры заводит счётчики электричества, холодной воды, горячей воды, газа и свой тип (пример SRS — «отопление»). Вторая сторона видит те же пять. Показание месяца — число, дата и необязательное фото JPEG/PNG до 20 МБ. На счётчик и календарный месяц одна актуальная запись; повторная сдача заменяет прежнюю. Пока есть наниматель, сдаёт сторона нанимателя; без нанимателя — сторона жильца. Квартира только с арендодателем показание не сдаёт. С фото телефон кладёт байты в S3 по presigned PUT; показание становится текущим только после `object.committed`. Обрыв загрузки не сохраняет показание. PDF, чужой тип и файл больше 20 МБ отвергаются с видимой причиной, прежняя запись месяца остаётся. Участник открывает то же фото через gateway; media на каждом скачивании снова спрашивает membership. После закрытия стороны нанимателя ушедший получает 403, счётчики и показания остаются.

## Контекст

База: `master` (`335cdd0`, R4 влит). `metering` и `media` пока `process.PingOnly`. Compose уже поднимает `metering`, `metering-db` (хост 18085), `media`, `media-db` (18090) и RustFS `s3` (`S3_ENDPOINT`, бакет `media`, path-style). Gateway на тег `metering` отвечает 501. ADR 0005 планирует `aws-sdk-go-v2/service/s3` (presign). ADR 0006: локальный S3 — RustFS.

Потоки (c4):

1. Gateway → metering gRPC: список/создание счётчиков, список/чтение/upsert показания.
2. Metering → membership: `Authorize` до любых данных квартиры; `ListMembers` решает, кто сдаёт.
3. С фото: metering → media `ReserveObject` → presigned PUT. Телефон кладёт байты в S3, затем `POST /v1/objects/{objectId}/completion`. Media проверяет размер, тип и SHA-256 и пишет outbox `object.committed` или `object.rejected`.
4. Metering inbox на `object.committed` делает текущую строку месяца и outbox `reading.committed`. `object.rejected` снимает незакоммиченную загрузку.
5. Без фото: одна транзакция metering — строка месяца + outbox `reading.committed`.
6. Скачивание: телефон → gateway `GET /v1/objects/{objectId}` → media стримит байты после `Authorize`. Долгоживущей публичной ссылки нет.
7. Calendar потребляет `meter.registered` и `reading.committed` в R6 — здесь только публикация.

Не входит: R6 календарь и пуши, R7 платежи/документы/история, R8 экран арендодателя, M1+ mobile, H, merge, отметка roadmap.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. ExecPlan. Проверка: файл на месте.
- [x] 2. Контракт: proto `metering.v1` и `media.v1`, OpenAPI media (`completeObject`, `getObject`), sqlc-блоки, миграции metering/media (домен + River 002–008 по файлу + outbox/inbox). `make generate`. Проверка: generate не ломает текущую сборку после появления компилируемого кода.
- [x] 3. Domain и use case metering: типы счётчиков, upsert месяца, кто сдаёт, фото pending. Unit. Проверка: `go test ./internal/metering/...`.
- [x] 4. Domain и use case media: резерв, проверка JPEG/PNG и 20 МБ, SHA-256, отказ PDF. Unit. Проверка: `go test ./internal/media/...`.
- [x] 5. Postgres, S3 (aws-sdk-go-v2), gRPC, composition root metering и media. Integration: UNIQUE месяца, CHECK типа, резерв/commit объекта. Проверка: `make -C backend check` и `test-integration`.
- [x] 6. Gateway: клиенты metering/media, HTTP операций metering и media, стрим скачивания, `x-implemented`. Unit. Проверка: `go test ./internal/gateway/...`.
- [x] 7. Compose: gRPC metering/media, membership/media у соседей, публичный S3 endpoint для телефона, бакет `media`. Проверка: стек healthy.
- [x] 8. E2e TC-13, TC-14, TC-29 (обрыв до completion), TC-30 (чужой и ушедший), 401, schemathesis. 501-пример идемпотентности переезжает на calendar/payments/documents. `IMPLEMENTED` дополняется. Проверка: `make -C backend up migrate ping e2e`.
- [x] 9. Документация: `architecture.md`, `notes.md`, `backend/README.md`, `24-api-contract.mdc`. Roadmap не отмечать.
- [x] 10. `make -C backend check-all`. Стек остановить: `docker compose -p kvartirnik down`. verifier — у оркестратора.
- [x] 11. Verifier FAIL: заморозить committed-байты, подписать Content-Length, сверять SHA-256 на скачивании и повторном completion; landlord-only не сдаёт показание. Проверка: unit overwrite, e2e overwrite, `check-all`.

## Приёмка

- Пять счётчиков (четыре готовых типа и «отопление») видны второй стороне.
- Наниматель сдаёт число, дату и JPEG; арендодатель видит те же число, дату и открывает то же фото. Повтор за месяц оставляет одну запись с новым числом.
- PDF / не JPEG/PNG / больше 20 МБ — отказ с причиной, прежняя запись месяца на месте.
- PUT показания с фото без completion не делает запись текущей.
- Без фото показание сохраняется сразу.
- Чужак и ушедший после close tenant side — 403 на metering и на фото. Счётчики и показания у арендодателя на месте.
- `meter.registered` и `reading.committed` уходят из outbox metering. Calendar не реализуется.
- `make -C backend check-all` зелёный.
- После commit JPEG повторный PUT по тому же presigned URL не меняет скачанные байты; SHA-256 скачанного файла совпадает с сохранённым.

## Progress

- [x] 2026-12-24 21:34 — ресёрч: stubs metering/media, OpenAPI, c4 «Сдать показание», ADR 0005/0006, aws-sdk-go-v2/service/s3 v1.119.3 (2026-12-22), RustFS presign/path-style.
- [x] 2026-12-24 — шаг 1: ExecPlan.
- [x] 2026-12-24 — шаг 2: proto, OpenAPI media, миграции, sqlc, generate. HTTP metering/media ещё 501.
- [x] 2026-12-24 — шаг 3: domain и use case metering, unit.
- [x] 2026-12-24 — шаг 4: domain и use case media, unit.
- [x] 2026-12-24 — шаг 5: postgres, S3, gRPC, composition root. Integration зелёный. HTTP metering/media ещё 501.
- [x] 2026-12-24 — шаг 6: gateway клиенты metering/media, HTTP, `x-implemented`. Unit зелёный. Compose ещё PingOnly.
- [x] 2026-12-24 — шаг 7: compose gRPC metering/media, `S3_PUBLIC_ENDPOINT`, healthcheck `/health/ready`. Стек healthy.
- [x] 2026-12-24 — шаг 8: e2e TC-13/14/29/30, 401, schemathesis. OpenAPI GET metering/media документирует 400 на битый UUID; `value` — `format: double`.
- [x] 2026-12-24 — шаг 9: architecture, notes, README, правило контракта. Roadmap не отмечен.
- [x] 2026-12-24 — шаг 10: `check-all` зелёный, e2e 111 passed. Стек остановлен.
- [x] 2026-12-24 — verifier FAIL: overwrite committed JPEG через тот же presigned PUT. Unit `TestCommittedPhotoSurvivesOverwriteOfThePresignedKey` падал до фикса (скачанный PDF, hash `5fbedb97…` ≠ `2501302c…`).
- [x] 2026-12-24 — шаг 11: freeze на `objects/{id}/committed`, Content-Length, hash на download/complete, landlord-only `cannot_submit`. Повторный `check-all` зелёный, e2e 113 passed.
- [x] 2026-12-24 — повторный verifier PASS, в том числе live overwrite probe. PR #28 открыт в master: https://github.com/wqrxssq/project_seminar/pull/28. Merge нет, roadmap не отмечен.
- [x] 2026-12-24 — PR #28 и wrap-up #29 влиты в master. Roadmap R5 отмечает wrap-up среза R6.

## Surprises & Discoveries

- 2026-12-24 — buf STANDARD требует имя stream-ответа `DownloadObjectResponse`, не `DownloadObjectChunk`.
- 2026-12-24 — RustFS `/health` отвечает раньше S3 API: `CreateBucket` ловит 503. Ждать `/health/ready` и ретраить.
- 2026-12-24 — AWS SDK Go v2 по умолчанию считает CRC32 на PUT; для RustFS нужны checksums `WhenRequired`.
- 2026-12-24 — schemathesis шлёт битый UUID в path (`null,null`) и ждёт документированный 400. `type: number` без `format: double` даёт `float32`, и schema-valid `3.4e38` не декодируется.
- 2026-12-24 — presigned PUT остаётся действительным 15 минут после commit. Если committed-байты лежат на том же ключе, повторный PUT подменяет фото, а `sha256` в Postgres не меняется. AWS SDK Go v2 подписывает `Content-Type` только вместе с `ContentLength`.

## Decision Log

- 2026-12-24 — библиотека S3: `aws-sdk-go-v2/service/s3` v1.119.3 + `config` (последние на дату ресёрча). Свой клиент не пишем (ADR 0005).
- 2026-12-24 — после PUT в S3 телефон зовёт `POST /v1/objects/{objectId}/completion`: без этого media не узнаёт, что байты на месте. Новая операция не ломает контракт.
- 2026-12-24 — скачивание: `GET /v1/objects/{objectId}` стримит байты через gateway. Presigned GET не выдаём: media на каждом скачивании зовёт `membership.Authorize`.
- 2026-12-24 — presigned PUT подписывается на `S3_PUBLIC_ENDPOINT` (`http://127.0.0.1:9000` в compose), внутренние Head/Get/Put бакета идут на `S3_ENDPOINT` (`http://s3:9000`). Иначе телефон с хоста не резолвит имя `s3`.
- 2026-12-24 — кто сдаёт: есть наниматель → только роль `tenant`; иначе есть `resident` → только жилец; иначе сторона арендодателя (квартира landlord без нанимателя). Список участников — `ListMembers` после `Authorize`.
- 2026-12-24 — verifier: FR-10, c4 и OpenAPI `putReading` называют только сторону нанимателя и, без нанимателя, сторону жильца. Landlord-only (`POST /v1/apartments {role:landlord}`) и квартира после close tenant side показание не сдают: `403` `cannot_submit`. Прежнее решение про fallback арендодателя снято.
- 2026-12-24 — committed-байты копируются на `objects/{id}/committed`. Presigned PUT остаётся на черновике `objects/{id}` и больше не меняет сохранённое фото. Повторный completion и download читают committed-ключ и сверяют SHA-256; расхождение — not found.
- 2026-12-24 — presigned PUT подписывает `Content-Type` и `Content-Length` заявленного размера.
- 2026-12-24 — `read_on` вне месяца пути: FR-10 требует дату и одну запись на календарный месяц, но не требует, чтобы дата лежала внутри этого месяца. Оставляем любую календарную дату.
- 2026-12-24 — completion другим участником квартиры допустим: резерв привязан к pending-показанию, completion только подтверждает байты и не подменяет число. Сдавать по-прежнему может только submitter.
- 2026-12-24 — gateway по-прежнему буферизует скачивание до 20 МБ. Стрим через oapi-codegen не маленький патч; не причина FAIL.
- 2026-12-24 — текущая строка месяца и незакоммиченная загрузка хранятся раздельно. Отказ файла или обрыв не трогает прежнюю текущую запись. `getReading`/`listReadings` отдают только committed.
- 2026-12-24 — счётчик заводит любой участник квартиры, как комнаты FR-8. Повтор готового типа не запрещаем: SRS требует возможность пяти счётчиков, не уникальность типа.
- 2026-12-24 — calendar, payments, documents, history, mobile не входят в срез.

## Outcomes & Retrospective

Сделано: hexagonal metering и media; счётчики FR-9 и показания месяца FR-10; presigned PUT через `aws-sdk-go-v2/service/s3` v1.119.3; completion и `object.committed` / `object.rejected`; скачивание через gateway после повторного `Authorize`; `meter.registered` и `reading.committed` из outbox metering. TC-13, TC-14, TC-29, TC-30. После verifier FAIL committed-байты копируются на `objects/{id}/committed`, presign подписывает Content-Length, download и повторный completion сверяют SHA-256. Landlord-only не сдаёт показание. Повторный `check-all` зелёный, e2e 113 passed.

Не сделано (вне среза): calendar и пуши R6, платежи/документы/история R7, экран арендодателя R8, mobile. Roadmap R5 отмечен после merge #28.

Улучшить позже: gateway сейчас буферизует скачивание до 20 МБ вместо проксирования stream; calendar потребит события в R6. PR: https://github.com/wqrxssq/project_seminar/pull/28.
