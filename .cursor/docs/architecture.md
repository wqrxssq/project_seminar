# Архитектура — как устроен код

Предметная архитектура (домены, события, синхронные вызовы) описана в `docs/c4.md`. Здесь — как это разложено в коде. Решения: ADR 0001, 0005, 0008, 0010, 0011, 0012, 0013, 0014 и 0015.

## Процессы

- 13 бинарников `cmd/<svc>`, один `Dockerfile` (`--build-arg SERVICE=<svc>`), один `go.mod`.
- `platform/process.Main` даёт JSON-логи с полем `service`, поднимает OpenTelemetry (`platform/telemetry`) и гасит его при выходе, завершение по SIGINT/SIGTERM и подкоманду `healthcheck`. Образы собраны `FROM scratch`, поэтому Docker HEALTHCHECK вызывает сам бинарник. Подкоманда `healthcheck` трассер не стартует.
- `platform/telemetry` ставит TracerProvider и W3C-пропагаторы. Спаны создаются всегда. Пока нет `OTEL_EXPORTER_OTLP_ENDPOINT` и не задан `OTEL_TRACES_EXPORTER=console|otlp`, экспорт — no-op: коллектора в compose нет, дефолтный OTLP иначе стучится в `localhost:4318`. JSON-логи получают `trace_id`, `span_id` и `request_id` из context.
- `platform/httpserver` даёт `GET /ping`, таймауты и graceful shutdown. Маршруты HTTP подключаются через `Config.Routes`. У домена HTTP снаружи нет: `/ping` нужен healthcheck. Каждый ответ несёт `X-Request-ID` (`platform/reqid`). `httpserver.Run` оборачивает handler в `otelhttp`; `GET`/`HEAD /ping` не трассируются.
- `platform/grpcx` поднимает gRPC, `grpc.health.v1`, recover и graceful stop, в том числе stream RPC (`DownloadObject`). Сервер и `grpcx.Dial` инструментированы `otelgrpc`. Health RPC не трассируются. Клиент прокидывает request id в metadata `x-request-id`, сервер кладёт его в context (`reqid.Choose`).
- Пока домен не реализован, сервис запускается как `process.PingOnly("<svc>")`. Сейчас все 13 процессов живые.
- `platform/accesstoken` выпускает и проверяет access JWT (`EdDSA`, TTL 15 минут, claims `iss`/`sub`/`iat`/`exp`). Продуктовый токен несёт ещё `sid` (id сессии). Identity подписывает private key, gateway проверяет public key и на запрос в identity не ходит. Stub `Issue` без `sid` остаётся для изолированных JWT-тестов.
- `platform/postgres.Connect` вешает `otelpgx` на пул. Параметры запроса в спан не попадают. `TxManager` открывает транзакцию и кладёт её в `context`. Вложенный вызов присоединяется к внешней транзакции. Адаптер берёт tx через `postgres.DB(ctx, pool)`.
- `platform/outbox` пишет событие в той же транзакции, что и факт, и ставит job River. Publisher после коммита шлёт envelope в JetStream (`Nats-Msg-Id` = id события) и помечает `published_at`. Периодический sweep досылает неопубликованные строки.
- `platform/inbox` вставляет `event_id`; повторная доставка — no-op.
- `platform/natsx` поднимает streams `EVENTS` (`events.>`) и `EVENTS_DLQ` (`dlq.>`), durable pull consumer, после `MaxDeliver` копирует сообщение в DLQ. `OpenKeyValue` открывает бакет JetStream KV.
- `platform/idempotency` хранит `Idempotency-Key`: отпечаток method/path/query/body и готовый HTTP-ответ. Бакет `IDEMPOTENCY`, TTL 24 часа (ADR 0010). Тот же ключ и то же тело отдают сохранённый ответ; другое тело — 422; повтор незавершённого запроса — 409.
- `platform/riverx` собирает River-клиент на том же pgx pool и ставит `otelriver` (insert/work спаны, пропагация trace в metadata job). Схема River лежит в миграциях сервиса (golang-migrate), без таблицы `river_migration`.
- `platform/testkit/natstest` поднимает `nats:2.15-alpine` с JetStream.
- `platform/testkit/s3test` поднимает `rustfs/rustfs:1.0.7` и ждёт `/health/ready`.
- `identity` обслуживает телефонный вход: HTTP `/ping` + gRPC `identity.v1` (запрос кода, сессия, refresh, logout, устройство, `ListUserDevices`, stub `IssueAccessToken`). Postgres хранит users, hashed OTP, sessions, devices. Устройство хранит необязательный IANA `timezone` (пустое поле → UTC). SMS — порт; без провайдера `SMS_ADAPTER=log`.
- `membership` обслуживает стороны и роли: gRPC `membership.v1` (`ClaimOwner`, `Authorize`, список квартир пользователя, список участников, `CreateInvite`, `PreviewInvite`, `AcceptInvite`, `TransferOwnership`, `RemoveMember`, `CloseTenantSide`). Postgres хранит `user_slots`, `sides` (включая `generation`), `memberships` и `invites`. Один owner на сторону; человек не стоит на обеих сторонах. `resident` занимает сторону `landlord`, пока принятие tenant-приглашения не сделает его `landlord`. `ClaimOwner` берёт слот лимита и пишет owner в одной транзакции (`user_slots` `FOR UPDATE`). Ссылка живёт 7×24 часа; просрочка проверяется на preview и на accept. `PreviewInvite` отдаёт apartment_id, приглашённую роль, kind и expires_at и membership не пишет. Premium до второго человека на стороне спрашивается у billing по gRPC: Premium пригласившего или Premium плательщика-арендодателя/жильца этой квартиры (FR-19). Premium на нанимателя не копируется. `Authorize` отдаёт роль, owner и `tenant_generation`. `CloseTenantSide` доступен только owner стороны арендодателя: в одной транзакции снимает участия нанимателей, увеличивает поколение tenant-стороны и удаляет ссылки на эту сторону. Пустая сторона — no-op без bump.
- `passport` выдаёт UUID квартиры и хранит статус `provisioning` → `active`, комнаты и технику. Техника привязана к комнате той же квартиры или лежит на квартире (`room_id` null). Owner в таблицах passport не хранится: список участников собирается из membership. Перед созданием passport спрашивает billing `ApartmentLimit` (1 на базе, 5 на Premium) и вызывает `membership.ClaimOwner`. Перед отдачей паспорта и перед записью комнат passport вызывает `membership.Authorize`; нет ответа — ошибка, данные не отдаются. `getApartment` и список возвращают сохранённые комнаты и технику. `POST .../appliances/{id}/replacement` оставляет тот же id, пишет новые имя и комнату и в той же транзакции кладёт outbox `appliance.replaced` (`apartment_id`, `appliance_id`, `name`). `PATCH` остаётся правкой и событие не пишет. Внутренний `ListActiveApartmentIDs` отдаёт каталог active-квартир для calendar sweep; gateway его не вызывает.
- `billing` хранит entitlement пользователя и уникальный чек магазина. Новый пользователь — `base`, лимит 1. Успешный чек включает `premium`, лимит 5. Цена месяца — 299 ₽. Проверка чека — порт: в compose `STORE_ADAPTER=fake` (чек `ok:…` принимается), боевые адаптеры App Store Server API и Google Play `subscriptionsv2` без секретов в сеть не ходят. Перед магазином billing спрашивает membership: наниматель при живом арендодателе получает отказ. Повтор того же чека — конфликт.
- `metering` хранит счётчики и показания месяца. Перед данными квартиры зовёт `membership.Authorize`; нет ответа — ошибка. Список участников решает, кто сдаёт: есть наниматель — только `tenant`; иначе есть `resident` — жилец. Квартира только с арендодателем показание не сдаёт — `403` `cannot_submit`. Без фото строка месяца и outbox `reading.committed` пишутся в одной транзакции. С фото metering резервирует объект в media, пишет незакоммиченную загрузку и отдаёт presigned PUT; текущей записью показание становится после inbox `object.committed`. `object.rejected` снимает загрузку и оставляет прежнюю строку месяца. Создание счётчика пишет `meter.registered`. Calendar потребляет `meter.registered` и `reading.committed`.
- `media` резервирует приватный объект по purpose `reading_photo` / `payment_receipt` / `document`, подписывает PUT на `S3_PUBLIC_ENDPOINT` (`aws-sdk-go-v2/service/s3` v1.119.3), после `POST .../completion` читает байты с внутреннего `S3_ENDPOINT`, проверяет размер, тип и SHA-256 и пишет `object.committed` или `object.rejected`. Фото показания — только JPEG/PNG; чек и документ ещё принимают PDF до 20 МБ. Скачивание снова зовёт `membership.Authorize`. Для purpose `document` media дополнительно спрашивает documents `AuthorizeDownload(user_id, object_id)`: чужой `own_side` не отдаётся даже по прямой ссылке (NFR-7). Таблицы documents media не читает. Долгоживущей публичной ссылки нет. При старте media создаёт бакет `media`.
- `calendar` хранит задачи месяца: показание на каждый счётчик, платёж месяца, обслуживание и напоминание документа. Перед данными квартиры зовёт `membership.Authorize`; неизвестный UUID после отказа — `404` через passport `GetApartment`. Inbox: `meter.registered` открывает задачу показания текущего месяца, `reading.committed` закрывает только этот счётчик, `payment.settled` закрывает платёж, `document.dated` ставит напоминание за 14 дней; повтор с другой датой двигает `due_on` той же задачи, пустая дата или `deleted` закрывает её, восстановленная дата открывает снова. `POST .../tasks/{taskId}/completion` закрывает открытую задачу `maintenance` и пишет outbox `maintenance.completed` (`task_id`, `apartment_id`, `title`). Другой kind — отказ; уже закрытая — `409`. Worker раз в минуту берёт active-квартиры у passport `ListActiveApartmentIDs`, открывает текущий месяц, спрашивает membership, кому слать пуш сейчас, и пишет outbox `task.due`. Так задача платежа появляется и без счётчика, и без предварительного `GET /tasks`. Месячные задачи показаний и платежа имеют `due_on` = последний день месяца (ADR 0012). Локальный compose включает `CALENDAR_STUB_DEBUG`: e2e по-прежнему может двигать «сегодня» и кормить inbox debug-ручками; живые payments и documents пишут те же события.
- `notification` хранит четыре выключателя типов (новый пользователь — все включены) и уникальную доставку `(user, task, local due day, type)`. Inbox `task.due` в момент отправки зовёт identity `ListUserDevices`, сверяет локальный день самого свежего устройства с `due_on` и шлёт через порт PushSender. Провайдеру уходит SHA-256 hex этого ключа: APNs принимает не больше 64 байт, FCM не получает `collapse_key` (ADR 0014). Compose: `PUSH_ADAPTER=fake` пишет `dev push dispatched` без токена. Боевые APNs (HTTP/2 + JWT) и FCM (`firebase.google.com/go/v4`) без секретов в сеть не ходят (ADR 0013). `NOTIFICATION_STUB_DEBUG` отдаёт `GET /debug/deliveries`.
- `payments` хранит отметку месяца, не перевод денег. Перед данными зовёт `membership.Authorize`. Нет строки месяца — синтетический `open`. Любой текущий участник прикрепляет чек JPEG/PNG/PDF: payments резервирует объект в media, пишет незакоммиченную загрузку; чек становится текущим после inbox `object.committed`. Две стороны: чек месяц не закрывает; `submitPayment` — `409`; закрывает только сторона арендодателя через `confirmPayment`, с чеком или без. Наниматель на confirm — `403` `cannot_confirm`. Одна сторона закрывает месяц через `submitPayment`. Закрытие пишет outbox `payment.settled` (`apartment_id`, `month`).
- `documents` хранит метаданные архива; байты живут в media. Create резервирует объект purpose `document` и прячет строку до inbox `object.committed`, затем пишет outbox `document.dated` с полями calendar: `document_id`, `apartment_id`, `expires_on`, `visibility`, `author_user_id`, `author_role`, `tenant_generation`, `deleted`. Список и скачивание считают `Visible`: `both_sides` арендодатель видит всегда; наниматель видит документ арендодателя или своё поколение; `own_side` — только своя сторона и, для нанимателя, то же поколение. После close старый `both_sides` нанимателя остаётся у арендодателя и скрыт от следующего нанимателя; старый `own_side` ушедшего поколения не виден никому. Удаляет автор или сторона арендодателя. `AuthorizeDownload` решает видимость для media.
- `history` пишет ленту всегда: inbox `appliance.replaced`, `maintenance.completed`, `payment.settled`. `source_key` — id события, повтор — no-op. Текст хранится на момент факта: «Замена техники: {name}», «Обслуживание: {title}», «Платёж {month} подтверждён». `GET` истории открывается, если Premium есть у вызывающего или у арендодателя/жильца этой квартиры; иначе `403` `premium_required`. Close tenant side строки не удаляет.
- `api-gateway` — единственный HTTP API для телефона. Корень кода: `internal/gateway` (`Name = "api-gateway"`). Он поднимает strict-server по всему `openapi.yaml`: теги `content` и `auth`, операции `createApartment` / `listApartments` / `getApartment` / `createRoom` / `updateRoom` / `createAppliance` / `updateAppliance` / `replaceAppliance` ходят в passport, `createInvite` / `getInvite` / `acceptInvite` / `transferOwnership` / `removeMember` / `closeTenantSide` — в membership, `getEntitlement` / `submitPurchase` — в billing, `listMeters` / `createMeter` / `listReadings` / `getReading` / `putReading` — в metering, `getObject` / `completeObject` — в media, `listTasks` / `createMaintenanceTask` / `completeMaintenanceTask` — в calendar, `getPayment` / `attachPaymentReceipt` / `submitPayment` / `confirmPayment` — в payments, `listDocuments` / `createDocument` / `deleteDocument` — в documents, `listHistory` — в history, `getNotificationPreferences` / `updateNotificationPreferences` — в notification. `listLandlordApartments` собирает экран месяца: membership `ListUserApartments`, затем по каждой квартире с ролью `landlord` или `resident` metering `ListMeters` + `GetReading` и payments `GetPayment`. Gateway для паспорта вызывает passport; для приглашений, owner и закрытия стороны — membership; для тарифа — billing; для счётчиков и показаний — metering; для completion и скачивания — media; для задач месяца — calendar; для платежей — payments; для документов — documents; для ленты — history; для выключателей пушей — notification; для списка квартир экрана арендодателя — membership. Защищённый маршрут без валидного bearer — `401` `unauthorized`, проверка до bind. После JWT middleware `idempotency` обрабатывает небезопасные методы с заголовком `Idempotency-Key`. Своей Postgres у gateway нет: ключи лежат в JetStream KV. Публичные: `GET /ping`, `POST /v1/auth/codes`, `POST /v1/auth/sessions`, `POST /v1/auth/sessions/refresh`. Ошибки — JSON схемы `Error`. Снаружи mux стоит `httpapi.Wrap`: CORS только для origin `http://localhost` и loopback (Expo web агента на `:8081`), затем JSON 404/405. Чужой browser origin заголовков CORS не получает.

## Слои сервиса (эталон — `internal/content`)

```
internal/content/content.go                     Config (env), Run: HTTP ping + gRPC + event pipeline
internal/content/internal/domain/story.go       StoryID, Story, Deck (инвариант «ровно 4»), ErrXxx
internal/content/internal/app/ports.go          StoryRepository, TxManager, DeckAnnouncer
internal/content/internal/app/list_stories.go   use case: Handle(ctx)
internal/content/internal/app/get_story.go      use case: Handle(ctx, rawID), неизвестный id -> ErrStoryNotFound
internal/content/internal/app/announce_deck.go  пример события: колода FR-20 → outbox content.deck.ready
internal/content/internal/adapters/postgres/    queries/*.sql -> sqlcgen/ (sqlc), Repository, Announcer
internal/content/internal/adapters/grpcserver/  content.v1, перевод domain ↔ proto
internal/content/internal/adapters/natsx/       durable consumer, inbox на content.deck.ready
proto/content/v1/content.proto                  контракт gRPC
internal/gen/content/v1/                        buf generate, коммитится
migrations/content/000002_stories.up.sql        таблица + CHECK-и инварианта + сид
migrations/content/000003…000010                River 002–008 и таблицы outbox/inbox
```

Поток чтения сторис: телефон (Bearer JWT) → gateway `auth` → `httpapi` → `contentgrpc` → content `grpcserver` → `app.ListStories` → `StoryRepository` → `postgres.Repository` → `domain.NewDeck` → ответ.

Поток примера события: старт content → `AnnounceDeck` проверяет колоду → транзакция `app_meta` + `outbox` + job River → publisher → JetStream `events.content.deck.ready` → consumer → `inbox`. Handler сторис в NATS не ходит. Compose поднимает процесс до `make migrate`, поэтому pipeline ретраится, пока не появятся таблицы; `/ping` при этом уже отвечает.

Поток входа: телефон → gateway `POST /v1/auth/codes` → identity пишет HMAC кода и log-адаптер печатает `dev sms dispatched` → `POST /v1/auth/sessions` создаёт User при первом успехе и выдаёт access JWT (`sid`) + refresh. Обмен кода идёт в транзакции: строка `sign_in_codes` берётся `FOR UPDATE`, повторный consume не создаёт вторую сессию. Refresh ротируется; проигранная гонка ротации — `401`, reuse по-прежнему отзывает сессию. Logout отзывает сессию из `sid`. E2e читает код из `docker compose -p kvartirnik logs identity`. Публичного HTTP, который отдаёт код, нет. Stub JWT тем же draft private key остаётся для изолированных проверок подписи.

Поток создания квартиры: телефон → gateway `POST /v1/apartments` → passport выдаёт UUID и пишет `provisioning` → billing отдаёт лимит 1 или 5 → membership `ClaimOwner` (слот + owner) → passport ставит `active`. Если `ClaimOwner` отказал и owner не появился, passport удаляет `provisioning` на неотменяемом контексте. Если owner уже есть, а `Activate` не успел, Get/List/повторный Create дожимают активацию и не плодят вторую квартиру. Вторая квартира на базе и шестая на Premium — `403` `apartment_limit`. Список и открытие: gateway → passport; passport спрашивает membership, какие квартиры принадлежат вызывающему, и `Authorize` перед отдачей паспорта. Нет роли при существующей квартире — `403` `not_a_member`; неизвестный UUID — `404`.

Поток приглашения: телефон → gateway `POST /v1/apartments/{id}/invites` → membership. Ответ несёт `url`: gateway собирает его из `INVITE_LINK_BASE` (по умолчанию `kvartirnik://invites`) и кода; membership схему приложения не знает. Counterparty на пустую сторону не требует Premium. `same_side` проходит, если Premium есть у пригласившего или у арендодателя/жильца этой квартиры; иначе `403` `premium_required`. Premium арендодателя не делает тариф нанимателя Premium. Превью: вошедший `GET /v1/invites/{code}` → membership `PreviewInvite`; тело — `apartment_id`, приглашённая `role`, `kind`, `expires_at`, без members, комнат и документов. Превью membership не пишет. Неизвестный код — `404`, старше 7×24 часов — `410` `invite_expired`. Accept: gateway → membership; неизвестный код — `404`, старше 7×24 часов — `410` `invite_expired`, повтор того же человека — то же участие. На accept второго человека Premium проверяется снова. Принятие tenant-ссылки в «живу сам» переводит пригласившего в `landlord`. Передача owner и закрытие соучастника — только текущий owner своей стороны. Закрытие стороны нанимателя: gateway `POST /v1/apartments/{id}/tenant-side/closure` → membership; только owner арендодателя; ушедшие на следующем `GET` получают `403`; паспорт квартиры остаётся. Повтор close пустой стороны — `204` без нового bump. Комнаты и техника: gateway `POST/PATCH .../rooms` и `.../appliances` → passport; участник любой стороны пишет; вторая сторона видит то же имя и ту же привязку. После close ушедший получает `403`, арендодатель видит прежние комнаты и технику. Счётчики и показания остаются у квартиры; ушедший на следующем запросе metering и фото получает `403`. Замена техники: gateway `POST .../appliances/{id}/replacement` → passport пишет тот же id и outbox `appliance.replaced`. PATCH имя не считает заменой. Локальный compose включает `MEMBERSHIP_STUB_DEBUG`: e2e состаривает ссылку и читает поколение через HTTP membership, не через gateway.

Поток тарифа: телефон → gateway `GET /v1/me/entitlement` → billing. Покупка: `POST /v1/billing/purchases` с `store` и непрозрачным чеком. Billing спрашивает membership, можно ли платить; наниматель при живом арендодателе — `403` `tenant_cannot_purchase` до проверки магазина. Fake-чек `ok:…` включает Premium; отказ магазина оставляет базу; повтор чека — `409`. После Premium арендодателя `same_side` проходит у обеих сторон этой квартиры, лимит квартир плательщика становится 5. Наниматель без арендодателя после своей покупки тоже приглашает второго нанимателя.

Поток счётчиков: телефон → gateway `GET/POST /v1/apartments/{id}/meters` → metering. Любой участник заводит электричество, холодную воду, горячую воду, газ и свой тип («отопление»). Вторая сторона видит те же пять. Чужак и неизвестный UUID квартиры — `403` `not_a_member`. Создание пишет outbox `meter.registered`.

Поток показания: телефон → gateway `PUT .../readings/{month}` → metering. Пока есть наниматель, сдаёт сторона нанимателя; иначе жилец. Квартира только с арендодателем показание не сдаёт — `403` `cannot_submit`. Другая роль тоже `403` `cannot_submit`. Без фото ответ сразу `committed`. С фото ответ `awaiting_upload` и presigned PUT на `http://127.0.0.1:9000` с подписанными `Content-Type` и `Content-Length`. Телефон кладёт байты в RustFS и зовёт `POST /v1/objects/{objectId}/completion`. Media проверяет файл: PDF, не JPEG/PNG и размер не из резерва — `rejected` с причиной, прежняя строка месяца на месте. Успех копирует проверенные байты на ключ `objects/{id}/committed`, пишет SHA-256 и outbox `object.committed`; metering inbox делает строку текущей и пишет `reading.committed`. Повторный PUT по старому presigned URL меняет только черновик `objects/{id}`. Повторный completion и `GET /v1/objects/{objectId}` читают замороженный ключ и сверяют SHA-256; расхождение — `404`. Обрыв до completion не сохраняет показание. Вторая сторона читает то же число, дату и фото: gateway → media, media снова спрашивает membership.

Поток задач месяца: телефон → gateway `GET/POST /v1/apartments/{id}/tasks` → calendar. Перед данными calendar зовёт `membership.Authorize`; нет роли на существующей квартире — `403` `not_a_member`; неизвестный UUID — `404`. Inbox `meter.registered` открывает задачу показания текущего месяца; `reading.committed` закрывает только этот счётчик. Задача платежа открывается из проекции месяца и закрывается inbox `payment.settled` после confirm или одностороннего submit. Участник добавляет обслуживание с названием и `due_on`; вторая сторона видит ту же задачу. `POST .../tasks/{id}/completion` закрывает открытое обслуживание и пишет `maintenance.completed`. После close tenant side ушедший на следующем запросе получает `403`, landlord видит задачи. Документные напоминания в публичный список не входят: OpenAPI `Task.kind` — `reading` / `payment` / `maintenance`.

Поток дня срока: worker calendar раз в минуту спрашивает passport `ListActiveApartmentIDs`, открывает текущий месяц и выбирает открытые задачи, чей `due_on` попал в окно `[utc_today-1, utc_today+1]`. Для каждой спрашивает membership `ListMembers` сейчас и пишет outbox `task.due` с уже известными получателями. Показания — сторона, которая сдаёт; платежи — стороны, которые ещё должны закрыть месяц; обслуживание — все участники; документ — видимость и поколение tenant-стороны. Notification inbox читает предпочтения, в момент отправки зовёт identity `ListUserDevices`, сверяет локальный день самого свежего устройства с `due_on` и шлёт через порт. Ключ доставки в Postgres: пользователь, задача, локальный день, тип. Провайдеру уходит SHA-256 hex этого ключа. Выключенный тип не доставляется; задача в календаре остаётся. Следующий день нового пуша не создаёт. `document.dated` ставит напоминание за 14 дней; без даты напоминания нет. Повтор с другой датой окончания двигает `due_on` той же задачи; снятая дата закрывает напоминание; восстановленная дата открывает его снова. Локальный compose: `CALENDAR_STUB_DEBUG` / `NOTIFICATION_STUB_DEBUG`, `POST /debug/today`, `POST /debug/due`, `GET /debug/deliveries`, fake-лог `dev push dispatched` без токена.

Поток предпочтений: телефон → gateway `GET/PATCH /v1/me/notification-preferences` → notification. Новый пользователь — все четыре типа включены. PATCH без поля или с `null` оставляет поле как было. Тело `null` — `400`.

Поток платежа: телефон → gateway `GET/POST .../payments/{month}` → payments. Нет строки — `open`. Чек: presigned PUT, completion, inbox `object.committed` делает чек видимым обеим сторонам; двусторонний месяц остаётся открытым. Две стороны закрывает арендодатель `POST .../confirmation`. Одна сторона закрывает `POST .../submission`. Оба пути пишут `payment.settled`; calendar закрывает задачу, history дописывает «Платёж {month} подтверждён».

Поток документа: телефон → gateway `POST .../documents` → documents резервирует media и прячет строку до `object.committed`, затем `document.dated`. Список отдаёт только `Visible`. Скачивание: gateway → media, media после membership зовёт documents `AuthorizeDownload`. Удаление пишет `document.dated` с `deleted`.

Поток истории: факты приходят inbox. `GET .../history` → history зовёт membership и billing. База без Premium квартиры — `premium_required`. Close tenant side ленту не чистит.

Поток экрана арендодателя: телефон → gateway `GET /v1/landlord/apartments`. Месяц — query `YYYY-MM` или текущий календарный месяц UTC с часов gateway. Список квартир — membership `ListUserApartments`; строки с ролью `tenant` отбрасываются. По оставшейся квартире gateway зовёт metering `ListMeters` и `GetReading` на каждый счётчик: `readings_complete` истинно, только если у каждого есть committed-показание этого месяца; пустой список счётчиков даёт `true`; нет записи или фото ещё `awaiting_upload` — `false`. `payment_confirmed` истинно только при `GetPayment.status=confirmed`. Битый или пустой `month` и неизвестный query — `400`. Без токена — `401`. Своей БД у склейки нет.

Gateway:

```
internal/gateway/gateway.go
internal/gateway/internal/adapters/httpapi/       oapi-codegen, exclude-tags: [operational]
  handler.go / content.go / auth_ops.go / passport.go / membership.go / billing.go / metering.go / media.go / calendar.go / payments.go / documents.go / history.go / notification.go / landlord.go / unimplemented.go  живые операции, включая экран арендодателя
  auth.go                                         bearer JWT; публичные auth POST без токена
  cors.go                                         CORS для localhost / loopback (Expo web)
  errors.go                                       JSON 404/405 вместо text/plain ServeMux
platform/idempotency                              replay Idempotency-Key после JWT
internal/gateway/internal/adapters/contentgrpc/   клиент ContentService, deadline 2s
internal/gateway/internal/adapters/identitygrpc/  клиент IdentityService, deadline 2s
internal/gateway/internal/adapters/passportgrpc/  клиент PassportService, deadline 2s
internal/gateway/internal/adapters/membershipgrpc/ клиент MembershipService, deadline 2s
internal/gateway/internal/adapters/billinggrpc/   клиент BillingService, deadline 2s
internal/gateway/internal/adapters/meteringgrpc/  клиент MeteringService, deadline 2s
internal/gateway/internal/adapters/mediagrpc/     клиент MediaService; download deadline 15s
internal/gateway/internal/adapters/calendargrpc/  клиент CalendarService, deadline 2s
internal/gateway/internal/adapters/paymentsgrpc/  клиент PaymentsService, deadline 2s
internal/gateway/internal/adapters/documentsgrpc/ клиент DocumentsService, deadline 2s
internal/gateway/internal/adapters/historygrpc/   клиент HistoryService, deadline 2s
internal/gateway/internal/adapters/notificationgrpc/ клиент NotificationService, deadline 2s
```

Identity:

```
internal/identity/identity.go                   Config: DATABASE_URL, OTP_PEPPER, SMS_ADAPTER, JWT_PRIVATE_KEY
internal/identity/internal/domain/              Phone, OTP, Session, Device, ErrXxx
internal/identity/internal/app/                 RequestSignInCode, CreateSession, RefreshSession, RevokeSession, PutDevice, ListUserDevices
internal/identity/internal/adapters/sms/        log-адаптер (единственное место, где код пишется в лог)
internal/identity/internal/adapters/postgres/   queries/*.sql -> sqlcgen/
internal/identity/internal/adapters/grpcserver/
proto/identity/v1/identity.proto                login RPC, ListUserDevices, stub IssueAccessToken
migrations/identity/000002_login.up.sql         users, sign_in_codes, sessions, devices
migrations/identity/000003_device_timezone.up.sql  необязательный IANA timezone
```

Membership:

```
internal/membership/membership.go               Config: DATABASE_URL, GRPC_LISTEN_ADDR, BILLING_GRPC_ADDR
internal/membership/internal/domain/            Role, Side, Membership, ErrXxx
internal/membership/internal/app/               ClaimOwner, Authorize, invites, TransferOwnership, RemoveMember, CloseTenantSide
internal/membership/internal/adapters/postgres/ queries/*.sql -> sqlcgen/
internal/membership/internal/adapters/grpcserver/
internal/membership/internal/adapters/billinggrpc/  HasPremium
internal/membership/internal/adapters/stubdebug/    локальные /debug/* при MEMBERSHIP_STUB_DEBUG
proto/membership/v1/membership.proto
migrations/membership/000002_sides.up.sql       user_slots, sides, memberships
migrations/membership/000003_invites.up.sql     invites, TTL 7×24h
```

Passport:

```
internal/passport/passport.go                   Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, BILLING_GRPC_ADDR, NATS_URL
internal/passport/internal/domain/              Apartment, Room, Appliance, Role, View, ErrXxx
internal/passport/internal/app/                 CreateApartment, ListApartments, GetApartment, ListActiveApartmentIDs, rooms, appliances, ReplaceAppliance
internal/passport/internal/adapters/postgres/   queries/*.sql -> sqlcgen/
internal/passport/internal/adapters/membershipgrpc/
internal/passport/internal/adapters/billinggrpc/  ApartmentLimit
internal/passport/internal/adapters/ids/        UUID квартиры, комнаты и техники (app не импортирует google/uuid)
internal/passport/internal/adapters/grpcserver/
proto/passport/v1/passport.proto
migrations/passport/000002_apartments.up.sql    apartments (id, status)
migrations/passport/000003_rooms_appliances.up.sql  rooms, appliances (room_id nullable, FK на комнату той же квартиры)
migrations/passport/000004…000011               River 002–008 и таблицы outbox/inbox
```

Billing:

```
internal/billing/billing.go                     Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, STORE_ADAPTER
internal/billing/internal/domain/               Plan, Store, Entitlement, NFR-8
internal/billing/internal/app/                  GetEntitlement, SubmitPurchase, ApartmentLimit, HasPremium
internal/billing/internal/adapters/postgres/    entitlements, store_receipts
internal/billing/internal/adapters/storefake/   чек ok:… в compose
internal/billing/internal/adapters/appstore/    Get Transaction Info, без секретов не ходит в сеть
internal/billing/internal/adapters/googleplay/  subscriptionsv2.get, без секретов не ходит в сеть
internal/billing/internal/adapters/membershipgrpc/
internal/billing/internal/adapters/grpcserver/
proto/billing/v1/billing.proto
migrations/billing/000002_entitlement.up.sql    entitlements, store_receipts UNIQUE(store, receipt)
```

Metering:

```
internal/metering/metering.go                   Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, MEDIA_GRPC_ADDR, NATS_URL
internal/metering/internal/domain/              Kind, Meter, Reading, CanSubmit, ErrXxx
internal/metering/internal/app/                 List/Create meters, List/Get/Put readings, CommitPhoto
internal/metering/internal/adapters/postgres/   meters, readings, reading_uploads; UNIQUE(meter_id, month)
internal/metering/internal/adapters/membershipgrpc/
internal/metering/internal/adapters/mediagrpc/  ReservePhoto
internal/metering/internal/adapters/natsx/      inbox object.committed / object.rejected
internal/metering/internal/adapters/grpcserver/
proto/metering/v1/metering.proto
migrations/metering/000002_meters_readings.up.sql
migrations/metering/000003…000010               River 002–008 и таблицы outbox/inbox
```

Media:

```
internal/media/media.go                         Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, DOCUMENTS_GRPC_ADDR, S3_*, NATS_URL
internal/media/internal/domain/                 Object, purpose, sniff JPEG/PNG/PDF, 20 MB, SHA-256
internal/media/internal/app/                    ReserveObject, CompleteObject, DownloadObject
internal/media/internal/adapters/postgres/      objects
internal/media/internal/adapters/s3/            presign PUT (Content-Length), Put/Get/Open, EnsureBucket
internal/media/internal/adapters/membershipgrpc/
internal/media/internal/adapters/documentsgrpc/ AuthorizeDownload на скачивании документа
internal/media/internal/adapters/grpcserver/    unary + stream DownloadObject
proto/media/v1/media.proto
migrations/media/000002_objects.up.sql
migrations/media/000003…000010                  River 002–008 и таблицы outbox/inbox
migrations/media/000011_receipt_document.up.sql purpose payment_receipt/document, PDF не для reading_photo
```

Calendar:

```
internal/calendar/calendar.go                   Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, PASSPORT_GRPC_ADDR, NATS_URL, CALENDAR_STUB_DEBUG
internal/calendar/internal/domain/              Task, recipients, last day of month, reminder = expiry−14
internal/calendar/internal/app/                 ListTasks, CreateMaintenanceTask, CompleteMaintenanceTask, Inbox, Sweep, RequestDue
internal/calendar/internal/adapters/postgres/   apartments, meters, tasks, document_facts
internal/calendar/internal/adapters/membershipgrpc/
internal/calendar/internal/adapters/passportgrpc/  Lookup after Authorize deny; ListActive for sweep
internal/calendar/internal/adapters/natsx/      meter.registered, reading.committed, payment.settled, document.dated
internal/calendar/internal/adapters/stubdebug/  POST /debug/today, /debug/due, /debug/document-dated, /debug/payment-settled
internal/calendar/internal/adapters/grpcserver/
proto/calendar/v1/calendar.proto
migrations/calendar/000002_tasks.up.sql
migrations/calendar/000003…000010               River 002–008 и таблицы outbox/inbox
```

Payments:

```
internal/payments/payments.go                   Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, MEDIA_GRPC_ADDR, NATS_URL
internal/payments/internal/domain/              Month, Payment, TwoSides, ErrXxx
internal/payments/internal/app/                 GetPayment, AttachReceipt, SubmitPayment, ConfirmPayment, CommitReceipt
internal/payments/internal/adapters/postgres/   payments, payment_uploads
internal/payments/internal/adapters/membershipgrpc/
internal/payments/internal/adapters/mediagrpc/  Reserve receipt
internal/payments/internal/adapters/natsx/      inbox object.committed / object.rejected
internal/payments/internal/adapters/grpcserver/
proto/payments/v1/payments.proto
migrations/payments/000002_month_payments.up.sql
migrations/payments/000003…000010               River 002–008 и таблицы outbox/inbox
```

Documents:

```
internal/documents/documents.go                 Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, MEDIA_GRPC_ADDR, NATS_URL
internal/documents/internal/domain/             Document, Visible, CanDelete, ErrXxx
internal/documents/internal/app/                ListDocuments, CreateDocument, DeleteDocument, AuthorizeDownload, CommitFile
internal/documents/internal/adapters/postgres/  documents
internal/documents/internal/adapters/membershipgrpc/
internal/documents/internal/adapters/mediagrpc/ Reserve document
internal/documents/internal/adapters/natsx/     inbox object.committed / object.rejected
internal/documents/internal/adapters/grpcserver/
proto/documents/v1/documents.proto
migrations/documents/000002_documents.up.sql
migrations/documents/000003…000010              River 002–008 и таблицы outbox/inbox
```

History:

```
internal/history/history.go                     Config: DATABASE_URL, MEMBERSHIP_GRPC_ADDR, BILLING_GRPC_ADDR, NATS_URL
internal/history/internal/domain/               Entry, kind, stored text
internal/history/internal/app/                  ListHistory, Inbox
internal/history/internal/adapters/postgres/    history_entries UNIQUE(apartment_id, source_key)
internal/history/internal/adapters/membershipgrpc/
internal/history/internal/adapters/billinggrpc/ HasPremium
internal/history/internal/adapters/natsx/       appliance.replaced, maintenance.completed, payment.settled
internal/history/internal/adapters/grpcserver/
proto/history/v1/history.proto
migrations/history/000002_entries.up.sql
migrations/history/000003…000010                River 002–008 и таблицы outbox/inbox
```

Notification:

```
internal/notification/notification.go           Config: DATABASE_URL, IDENTITY_GRPC_ADDR, NATS_URL, PUSH_ADAPTER, NOTIFICATION_STUB_DEBUG
internal/notification/internal/domain/          Preferences, Delivery, LocalDay
internal/notification/internal/app/             Get/Update preferences, DeliverTaskDue
internal/notification/internal/adapters/postgres/ preferences, deliveries UNIQUE(user, task, day, type)
internal/notification/internal/adapters/identitygrpc/ ListUserDevices at send time
internal/notification/internal/adapters/pushfake/ fake; лог без токена
internal/notification/internal/adapters/apns/    HTTP/2, без секретов не ходит в сеть
internal/notification/internal/adapters/fcm/     firebase.google.com/go/v4
internal/notification/internal/adapters/natsx/  inbox task.due
internal/notification/internal/adapters/stubdebug/ POST /debug/today, GET /debug/deliveries
internal/notification/internal/adapters/grpcserver/
proto/notification/v1/notification.proto
migrations/notification/000002_preferences.up.sql
migrations/notification/000003…000010           River 002–008 и таблицы outbox/inbox
```

Когда домен оживает: в `unimplemented.go` метод переезжает в свой файл и вызывает `<domain>grpc`. В e2e `IMPLEMENTED` в `test_contract.py` добавляется `operationId`: тег может быть жив только частично. `GET /ping` по-прежнему не генерируется.

## Рецепт: новый use case

1. Если нужно новое правило, добавь тест в `domain/*_test.go`, затем само правило.
2. Создай `app/<verb>_<noun>.go` со структурой, `New...` и `Handle`. Если нужен новый метод порта, добавь его в `ports.go`. Тест с fake-портом — в `app/*_test.go`.
3. Адаптеры:
   - SQL: допиши `queries/*.sql`, запусти `make generate`, реализуй метод в `Repository`, напиши интеграционный тест;
   - запись с событием: `TxManager.WithinTx`, внутри тот же ctx для репозитория и `outbox.Append`; handler в брокер не публикует;
   - gRPC домена: правь `proto/<svc>/v1/`, `make generate`, реализуй RPC в `grpcserver`;
   - HTTP gateway: правь `api/openapi.yaml`, запусти `make generate`, реализуй метод `StrictServerInterface` и тест через `httptest`. После смены контракта ещё `pnpm -C mobile gen:api` и коммит `mobile/src/api/generated/`.
4. Подключи use case в корне сервиса (`<svc>.go`) и маршрут на gateway.
5. Допиши e2e: `backend/tests/e2e/test_<tag>.py`, а в `IMPLEMENTED` в `test_contract.py` добавь новый `operationId` (цель — `api-gateway`). Защищённые вызовы идут с фикстурой `authed`.
6. Прогони `make check`, `make test-integration`, `make up migrate e2e`.

## Рецепт: оживить сервис-заглушку

1. `internal/<svc>/<svc>.go` — `const Name`, `Config`, `Run` (скопируй структуру из `content`: HTTP ping + gRPC).
2. `internal/<svc>/internal/{domain,app,adapters}`.
3. В `cmd/<svc>/main.go` замени `process.PingOnly(...)` на `process.Main(<svc>.Name, <svc>.Run)`.
4. Новая миграция в `migrations/<svc>/` и новый блок в `sqlc.yaml`. Если сервису нужны события — скопируй River 002–008 и `outbox`/`inbox` из `migrations/content/` (каждая версия River — отдельный файл: 004 и 006 нельзя в одной транзакции).
5. Proto в `proto/<svc>/v1/`, клиент на gateway.
6. Внешней библиотеке нужен свой vendor в `.go-arch-lint.yml`, иначе `make arch` упадёт.
7. `NATS_URL` и при кластере `NATS_STREAM_REPLICAS=3`.

## Мобильный клиент (`mobile/`)

ADR 0004, 0007 и 0015, правила `30-mobile.mdc`. Отдельный pnpm-проект, с бэкендом связан только через `openapi.yaml`.

```
src/app/_layout.tsx                        QueryClientProvider, hydrateSession, Stack.Protected
src/app/index.tsx, sign-in.tsx, verify.tsx, apartments/[apartmentId].tsx, apartments/[apartmentId]/calendar.tsx, apartments/[apartmentId]/payments.tsx, apartments/[apartmentId]/documents.tsx, apartments/[apartmentId]/members.tsx, apartments/[apartmentId]/meters/[meterId].tsx, landlord.tsx, invites/[code].tsx, stories/index.tsx, stories/[storyId].tsx, +not-found.tsx  тонкие роуты: export default экрана из features
src/api/generated/                         orval 8.55.0, client fetch; руками не править
src/api/mutator.ts                         apiFetch: bearer, Idempotency-Key, один refresh после 401
src/api/token-storage.ts                   SecureStore на iOS/Android; web — localStorage
src/api/session.ts                         persist/clear/hydrate; zustand хранит только status
src/api/query-client.ts, client.ts         QueryClient и queryKeys
src/stores/session-store.ts                unknown | signedOut | signedIn
src/features/auth/                         вход: schemas, api, device, pending-phone, экраны
src/features/apartments/                   список, создание по роли, паспорт: комнаты и техника; api.ts бросает при статусе не 200/201
src/features/meters/                       счётчики на паспорте и показание месяца; фото идёт общим потоком файла; api.ts бросает при статусе не 200/201
src/features/calendar/                     календарь квартиры: задачи показаний, платежа и обслуживания; api.ts бросает при статусе не 200/201
src/features/payments/                     платёж текущего месяца: статус, чек JPG/PNG/PDF, submit и confirm; api.ts бросает при статусе не 200
src/features/documents/                    архив документов: список, загрузка JPG/PNG/PDF, видимость, открытие и удаление; api.ts бросает при статусе не 200/201/204
src/features/invites/                      участники, ссылки counterparty/same_side, превью и accept, owner transfer/remove/close; api.ts бросает при статусе не 200/201/204
src/features/landlord/                     учёт квартир арендодателя и жильца за месяц устройства; api.ts бросает при статусе не 200
src/services/                              picker за интерфейсом (`expo-image-picker`, `expo-document-picker`), stub в jest; presigned PUT, completion, скачивание Blob
src/features/stories/                      список и карточка: api.ts бросает при статусе не 200, экраны читают Query
src/features/<f>/screens/*-screen.tsx      экраны фичи
src/features/<f>/__tests__/                RNTL: ищем по роли и подписи
src/shared/theme/tokens.ts                 цвета, отступы, типографика, minTouchTarget
src/shared/i18n/{index.ts,ru.json}         i18next-инстанс, ключи типизированы через i18next.d.ts
src/shared/ui/{screen,text,card,button,text-field}.tsx  примитивы поверх токенов
src/__tests__/navigation.test.tsx          renderRouter с настоящим _layout
```

Клиент API: `pnpm gen:api` читает `backend/api/openapi.yaml` и пишет tags-split в `src/api/generated/`. Сгенерированные функции зовут mutator `apiFetch`. Base URL — `EXPO_PUBLIC_API_URL`, иначе `http://localhost:8080`. Экраны берут серверные данные через TanStack Query. Zustand хранит только клиентский status сессии. CI job `mobile` снова генерирует клиент и падает при diff.

Сессия: access и refresh лежат в `expo-secure-store` (`SecureStore.isAvailableAsync()` истинно только на Android и iOS). На Expo web токены пишутся в `localStorage`; если его нет (jest), остаётся память процесса. Токены не логируются. `_layout` при старте вызывает `hydrateSession`. Пока status `unknown`, стек не рисуется. `Stack.Protected`: `/`, `/apartments/[apartmentId]`, `/apartments/[apartmentId]/calendar`, `/apartments/[apartmentId]/payments`, `/apartments/[apartmentId]/documents`, `/apartments/[apartmentId]/members`, `/apartments/[apartmentId]/meters/[meterId]`, `/landlord`, `/stories` и `/stories/[storyId]` только для `signedIn`, `/sign-in` и `/verify` только для `signedOut`; у защиты есть `redirectTo`. `/invites/[code]` вне защиты: без сессии экран запоминает код и ведёт на вход, после OTP `verify` возвращает на приглашение. Защищённый вызов с 401 один раз бьёт `POST /v1/auth/sessions/refresh` (параллельные 401 ждут тот же promise), пишет новую пару и повторяет исходный запрос с новым bearer. Повтор небезопасного метода несёт тот же `Idempotency-Key`. Refresh идёт сырым `fetch`, чтобы не зациклить mutator: у `/v1/auth/sessions/refresh` в OpenAPI нет обязательного `Idempotency-Key`. Неудачный refresh чистит хранилище. Публичные `POST /v1/auth/codes`, `/v1/auth/sessions` и `/v1/auth/sessions/refresh` при 401 refresh не запускают: неверный OTP иначе стёр бы чужую сессию.

Вход: телефон E.164 → `POST /v1/auth/codes` → код из 6 цифр → `POST /v1/auth/sessions` → `persistSession` → `PUT /v1/me/devices` с IANA timezone из `Intl`. Телефон между экранами живёт в памяти фичи, не в URL. Выход: `DELETE /v1/auth/sessions/current`, затем `clearSession`. OpenAPI `platform` только `ios|android`. На web UI-проверка шлёт `ios` и stub `web-ui-stub`; на native до M16 — настоящая платформа и stub `m2-native-stub`. `expo-notifications` в M2 нет. Код локально читается из лога identity `dev sms dispatched`.

Квартиры: после входа домашний экран — список. `useQuery` с `queryKeys.apartments` зовёт `listApartments`. Пустой список показывает подсказку и три кнопки роли: наниматель, арендодатель, «живу сам». `useMutation` зовёт `createApartment`; mutator ставит `Idempotency-Key`. Успех кладёт ответ в `queryKeys.apartment`, инвалидирует список и открывает `/apartments/[apartmentId]`. Паспорт читает `GET /v1/apartments/{id}`: роль, owner — текущий `user_id` из `sub` access JWT совпадает с `members[].owner`, `rooms[]` и `appliances[]`. Участник добавляет и переименовывает комнату, добавляет технику с `room_id` или без комнаты, правит технику через `PATCH` и заменяет через `POST .../appliances/{id}/replacement` (тот же id). Формы — react-hook-form и zod в `features/apartments/schemas.ts`. После мутации инвалидируется `queryKeys.apartment`. Поля адреса в схеме нет. Вторая квартира на базе — `403` `apartment_limit`, экран показывает русское сообщение без paywall. Сторис и выход остаются на домашнем экране. `Stack.Protected` пускает `apartments/[apartmentId]` только при `signedIn`. Сгенерированный fetch не бросает на 401/403/404, поэтому `features/apartments/api.ts` бросает `ApartmentsRequestError`. После принятия приглашения вторая сторона видит ту же квартиру: клиент рисует состав, который вернул `GET`.

Счётчики: паспорт дополнительно читает `GET /v1/apartments/{id}/meters` (`queryKeys.meters`). Участник добавляет электричество, холодную воду, горячую воду, газ и свой тип с именем (`POST`, `Idempotency-Key`). Сдача показания — вложенный экран `/apartments/[apartmentId]/meters/[meterId]`: `GET` списка показаний и `GET` текущего месяца (`404` — записи ещё нет). `PUT .../readings/{month}` без `photo` коммитит число и `read_on`; месяц берётся из даты. С JPEG/PNG PUT возвращает `awaiting_upload` и `PresignedUpload`; клиент сырым `fetch` кладёт байты на URL хранилища (без Bearer), зовёт `POST /v1/objects/{objectId}/completion` и ждёт `GET` месяца, у которого `status=committed`, `photo_object_id` и число совпадают с ответом PUT. Пока inbox не записал `object.committed`, `GET` отдаёт прежнюю committed-строку того же месяца, не 404. Файл показания выбирается через `pickDocument` (JPEG/PNG/PDF): иначе PDF нельзя приложить. PDF, файл больше 20 МБ и тип вне JPG/PNG/PDF на подтверждении сдачи не вызывают PUT; экран показывает, какой запрет сработал, текущая запись месяца остаётся. Обрыв PUT или rejected completion не рисует успех. Скачивание — `GET /v1/objects/{objectId}` через gateway, mutator отдаёт Blob, экран показывает data URI. Повтор того же месяца оставляет одну текущую строку. Кто сдаёт, UI считает по `role` и `members` как metering `CanSubmit`: есть наниматель — только `tenant`, иначе `resident`. Арендодатель при живом нанимателе форму не видит и показывает committed из `GET`, включая фото. `403` `cannot_submit` не рисуется как успех. После мутации инвалидируются `queryKeys.meters` / `readings` / `reading` / `tasks`. Вторая сторона читает committed-показание и фото после приглашения. `features/meters/api.ts` бросает `MetersRequestError`.

Календарь: с паспорта ссылка `/apartments/[apartmentId]/calendar`. `useQuery` с `queryKeys.tasks(apartmentId, month)` зовёт `GET /v1/apartments/{id}/tasks?month=` месяца с календарной даты устройства. Экран рисует задачи показаний, платежа и обслуживания, включая закрытые. Задача показания ведёт на экран счётчика. Задача платежа ведёт на `/apartments/[apartmentId]/payments`. Участник добавляет обслуживание `{ title, due_on }` и закрывает открытую задачу через `POST .../completion`. После создания счётчика, сдачи показания, создания и закрытия обслуживания, взноса и подтверждения платежа инвалидируется `queryKeys.tasks`. `GET /tasks` сам догоняет месяц (`ensureMonth`): платёж есть и без счётчика, задача показания закрывается, если committed-показание уже есть. Inbox `meter.registered` / `reading.committed` / `payment.settled` может отставать на доли секунды. Вторая сторона видит те же задачи после приглашения. `features/calendar/api.ts` бросает `CalendarRequestError`.

Платёж: с календаря ссылка на текущий месяц. `useQuery` с `queryKeys.payment` зовёт `GET .../payments/{month}`: нет строки — `open`. Это отметка, не перевод денег. Роли с `GET` квартиры: две стороны (`tenant` и `landlord`/`resident`) — наниматель крепит чек и может вызвать submit (сервер 409, месяц открыт), арендодатель подтверждает `POST .../confirmation` с чеком или без; одна сторона закрывает `POST .../submission`. Чек выбирается через `pickDocument` (JPEG/PNG/PDF). PDF для чека разрешён. Файл больше 20 МБ и тип вне JPG/PNG/PDF не вызывают POST; экран показывает, какой запрет сработал. Сохранение идёт существующим `attachReceiptAndUpload`: presigned PUT, completion, затем ожидание `GET` с тем же `receipt_object_id`. Обрыв PUT или rejected completion не рисует сохранённый чек. JPEG/PNG показываются картинкой, PDF — текстом «Чек PDF приложен». После мутации инвалидируются `queryKeys.payment` и `queryKeys.tasks`. Двухсторонний confirm доступен, когда в квартире есть обе роли. `features/payments/api.ts` бросает `PaymentsRequestError`.

Документы: с паспорта ссылка `/apartments/[apartmentId]/documents`. `useQuery` с `queryKeys.documents` зовёт `GET .../documents`: список только `Visible`. Форма: название, тип `contract`/`receipt`/`warranty`/`manual` (в UI «инструкция»), видимость `both_sides` по умолчанию или `own_side`, необязательный `expires_on`. Файл выбирается через `pickDocument` (JPEG/PNG/PDF). Файл больше 20 МБ и тип вне JPG/PNG/PDF не вызывают POST; экран показывает, какой запрет сработал. Сохранение идёт существующим `createDocumentAndUpload`: presigned PUT, completion, затем ожидание `GET` списка с тем же id и `status=available`. Обрыв PUT или rejected completion не рисует сохранённый документ. Открытие скачивает `GET /v1/objects/{object_id}` из списка. JPEG/PNG показываются картинкой, PDF — текстом «Документ PDF открыт». Удаление — `DELETE .../documents/{id}`: автор или сторона арендодателя; наниматель на чужой файл получает `403` `cannot_delete`, документ остаётся. После мутации инвалидируется `queryKeys.documents`. Двухсторонняя видимость и удаление чужого файла проверяются на двух живых сессиях. `features/documents/api.ts` бросает `DocumentsRequestError`.

Файлы: `src/services/file-picker.ts` выбирает фото (`expo-image-picker`) или JPEG/PNG/PDF (`expo-document-picker`). Экран показания зовёт `pickDocument`, чтобы PDF можно было приложить и отказать на сдаче (US-10, NFR-15). Jest берёт stub. Общий `uploadAndComplete` и `downloadObject` обслуживают показание, чек (`attachReceiptAndUpload`) и документ (`createDocumentAndUpload`). Object id чека клиент читает из пути presigned URL `/objects/{uuid}` и из `receipt_object_id` платежа. Список документов отдаёт `object_id`: без него другая сторона не скачает файл из архива. Presigned PUT не идёт через `apiFetch`.

Приглашения: с паспорта ссылка `/apartments/[apartmentId]/members`. Экран читает `GET` квартиры и `GET /v1/me/entitlement`. Участник создаёт `counterparty` или `same_side`; ответ показывает `url` (`kvartirnik://invites/{code}`). На базе `same_side` — `403` `premium_required`, русский текст без paywall M17. Превью: вошедший `GET /v1/invites/{code}` рисует `apartment_id`, роль, kind и срок; accept — `POST .../acceptance`. 410 — роль не выдана. 409 — человек уже на другой стороне. Повтор accept открывает ту же квартиру. Owner сверяется по `sub` JWT: transfer, remove co-member и close tenant side только у owner, с подтверждением. Landlord owner закрывает сторону нанимателя. `queryKeys.invite` / `entitlement` / `sessionUser`. `features/invites/api.ts` бросает `InvitesRequestError`.

Учёт квартир: с домашнего списка ссылка `/landlord` видна любому вошедшему. `useQuery` с `queryKeys.landlordBoard(month)` зовёт `GET /v1/landlord/apartments?month=` месяца с календарной даты устройства. Без `month` сервер берёт UTC. Список — квартиры с ролью `landlord` или `resident`; tenant-only нет. Строка показывает роль, UUID (адреса в схеме нет), «Показания сданы/не сданы» и «Платёж закрыт/открыт» и открывает паспорт. Пустой список — «В учёте пока нет квартир.», в том числе у нанимателя. После сдачи показания, добавления счётчика и закрытия платежа инвалидируется `queryKeys.landlordBoard`. `features/landlord/api.ts` бросает `LandlordRequestError`.

Сторис: после входа домашний экран открывает `/stories`. `useQuery` с `queryKeys.stories` зовёт `listStories`; карточка `/stories/[storyId]` зовёт `getStory`. Названия и тела приходят с API, клиент их не хранит. Текст карточки — `Text`, без поля ввода. `Stack.Protected` пускает `stories/index` и `stories/[storyId]` только при `signedIn`. Сгенерированный fetch не бросает на 401/404, поэтому `features/stories/api.ts` бросает `StoriesRequestError`.

Рецепт нового экрана:

1. Строки добавь в `ru.json`; plural-формы — `_one`, `_few`, `_many`, `_other`.
2. Экран положи в `features/<f>/screens/`, собирай его из `shared/ui` и токенов.
3. Роут в `src/app/` — одна строка `export default`.
4. Серверный запрос — сгенерированная функция внутри `useQuery` / `useMutation`, ключ из `queryKeys`.
5. Тест: render, затем `getByRole` и `getByText`. Для переходов — `renderRouter` в `src/__tests__/`.
6. Прогони `pnpm check`, сними скриншот Expo web 390×844 (`40-ui-verification.mdc`).

Порты: Metro и Expo web слушают 8081, gateway — 8080, доменные HTTP `/ping` — 18081–18092. gRPC домена слушает `:9090` только внутри compose-сети.

## Что ещё не построено

Порядок постройки — в `.cursor/plans/roadmap.md`:

- R9: жизнь Premium, SMS-адаптер, профиль не-dev (ссылка приглашения и превью по коду уже в контракте);
- R10: N+1 landlord board, sweep календаря, лимит частоты, накопление e2e;
- M8: показание с фото JPG/PNG и отказ PDF на клиенте — ещё не влит;
- M9: календарь и обслуживание на клиенте — ещё не влит;
- M10: платёж и чек на клиенте — ещё не влит;
- M11: документы, видимость и удаление на клиенте — ещё не влит;
- M12: приглашения, участники, owner и закрытие стороны нанимателя — ещё не влит;
- M13: учёт квартир арендодателя — этот пункт, ещё не влит;
- M14–M19: история, пуши, paywall, Maestro и EAS;
- P: боевые store, push и SMS после секретов владельца;
- H: k6, security review, бэкапы, NATS auth/TLS, Kubernetes, коллектор OTEL, трейсы NATS JetStream.

Каждый пункт сначала появляется в `platform/`, потом в сервисе.
