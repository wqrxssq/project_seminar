# Roadmap — Квартирник

Общий план по этапам. Каждый шаг перед началом превращается в ExecPlan (`TEMPLATE.md`) и закрывается PR. Отметка ставится после merge.
Требования: `docs/SRS.md` (FR и NFR), архитектура: `docs/c4.md`.

## R0. Фундамент — `chore/dev-rules`

- [x] Правила агента, ADR, документация в `.cursor/`, `AGENTS.md`
- [x] Линт (golangci-lint v2, go-arch-lint), Makefile `check`/`check-all`, lefthook
- [x] CI: lint, unit, integration, vuln, openapi, workflows, e2e, pr-title. Dependabot
- [x] Эталонный срез `content`: domain → app → postgres (sqlc) → httpapi (oapi-codegen), unit, integration и e2e тесты (FR-20)
- [x] Один Dockerfile, healthcheck, RustFS вместо MinIO
- [x] Push ветки, PR (#1), удалить `main` на remote
- [ ] Владелец: настройки GitHub из `.cursor/docs/workflow.md`

## R1. Платформа

- [x] R1.1 `platform/grpcx` + `buf`: proto `content.v1`; gateway ходит в content по gRPC; HTTP домена скрыт за gateway (#6)
- [x] R1.2 api-gateway: strict server по всему `openapi.yaml`, маршрутизация по тегам, единая ошибка, request id (#7)
- [x] R1.3 JWT: выпуск в identity (заглушка ключей), проверка на gateway, e2e без токена → 401 (снять обход security в `test_contract.py` для gateway) (#10)
- [x] R1.4 `platform/pgx` TxManager, `platform/outbox`/`inbox`, River, `platform/natsx`, testkit NATS. Пример события на content или passport (#11)
- [x] R1.5 Наблюдаемость: OpenTelemetry (трейсы HTTP, gRPC, pgx), `slog` с trace id (#13)
- [x] R1.6 Idempotency-Key на gateway (NFR и c4: безопасные повторы) (#14)

## R2. Вход — identity (FR-13, частично NFR)

- [x] Одноразовый код по телефону (SMS-адаптер за портом, в dev — лог), сессии, refresh, устройства (#16)

## R3. Квартира и доступ — membership + passport (FR-1…FR-8)

- [x] Создание квартиры (`ClaimOwner`), `Authorize`, стороны, owner (#19)
- [x] Приглашения на 7 дней (FR-4), совместный доступ при Premium (FR-5), передача owner (FR-6) (#20)
- [x] Закрытие стороны нанимателя и поколение (FR-7) (#22)
- [x] Комнаты и техника (FR-8) (#23)

## R4. Тариф — billing (FR-18, FR-19)

- [x] Entitlement, лимиты 1 и 5 квартир, проверка чека (адаптеры App Store и Google Play за портом, в dev — fake) (#25)

## R5. Учёт и файлы — metering + media (FR-9, FR-10)

- [x] Счётчики, показания месяца (upsert), presigned PUT в S3, `object.committed` (#28)

## R6. Календарь и пуши — calendar + notification (FR-11, FR-13, FR-15)

- [x] Задачи месяца из событий, день срока, `task.due`, доставка (APNs и FCM за портом) (#37)

## R7. Платежи, документы, история (FR-12, FR-14, FR-16)

- [x] payments, documents (видимость и поколение), history (лента Premium) (#38)

## R8. Режим арендодателя — gateway (FR-17)

- [x] Склейка экрана из membership, metering и payments (#41)

В `openapi.yaml` все 44 операции помечены `x-implemented: true`. Дальше — пробелы контракта, клиент, прод-адаптеры и надёжность. Один пункт — один агент и один PR, как в R1.

## R9. Контракт для телефона и жизни Premium

- [ ] R9.1 Ссылка приглашения: URL или deep link в ответе create invite и превью квартиры по коду до accept (FR-4; сейчас схема `Invite` — только `code`, `kind`, `expires_at`)
- [ ] R9.2 Жизнь Premium: срок entitlement, продление, отзыв, уведомления App Store Server Notifications и Google Play RTDN (FR-19; сейчас `entitlements` без срока)
- [ ] R9.3 Боевой SMS-адаптер за портом identity; в compose остаётся `SMS_ADAPTER=log`
- [ ] R9.4 Профиль не-dev: выключить `*_STUB_DEBUG`, не использовать draft JWT, пароли Postgres, OTP pepper и ключи S3

## R10. Нагрузка края

- [ ] R10.1 Убрать N+1 у `GET /v1/landlord/apartments` (сейчас на квартиру: meters + reading на каждый счётчик + payment)
- [ ] R10.2 Ограничить calendar sweep: не сканировать весь каталог active-квартир каждую минуту
- [ ] R10.3 Лимит частоты на gateway (c4: полоса края)
- [ ] R10.4 Изолировать данные e2e: тома compose не копят тысячи квартир, `check-all` обходится без ручного `down -v`

## M. Мобильный клиент

Порядок: M1 → M2 → M3, дальше экраны по готовности API (он уже в `master`). Проверка UI — Expo web и скриншот, пока нет симулятора. Пуши и покупки — только development build, не Expo Go.

- [x] M0 Каркас Expo: pnpm, TS strict, ESLint и Prettier, Expo Router, i18n ru, theme tokens, CI для `mobile/` (#3)
- [ ] M1 Каркас данных: ADR генератора клиента из `openapi.yaml` (ADR 0004 называет `openapi-typescript`; с 2026-09-19 пакет в maintenance, peer TypeScript `^5.x`, в приложении `~6.0.3`), `pnpm gen:api`, CI на drift, TanStack Query, `expo-secure-store`, refresh сессии (открыт #44)
- [ ] M2 Вход по коду, сессия, выход, `PUT /v1/me/devices` с timezone (после M1; открыт #45)
- [ ] M3 Сторис: список и карточка, US-19 / FR-20 (после M2: `GET /v1/stories` требует bearer; открыт #47)
- [ ] M4 Список квартир и создание: наниматель, арендодатель, «живу сам» (US-1…US-3; открыт #48)
- [ ] M5 Паспорт: комнаты, техника, замена (US-8; открыт #49)
- [ ] M6 Счётчики и показания без фото (US-9, US-10; открыт #50)
- [ ] M7 Общий поток файла: picker, presigned PUT, completion, скачивание (показания, чек, документ; открыт #51)
- [ ] M8 Показание с фото и отказ PDF (US-10, NFR-15; после M7)
- [ ] M9 Календарь и обслуживание (US-11)
- [ ] M10 Платёж и чек (US-12; после M7)
- [ ] M11 Документы, видимость, удаление (US-14; после M7)
- [ ] M12 Приглашения, участники, owner, закрытие стороны нанимателя (US-4…US-7; после R9.1)
- [ ] M13 Учёт квартир арендодателя (US-17)
- [ ] M14 История и лимиты с экраном `premium_required` (US-16, US-20)
- [ ] M15 Настройки типов пушей (US-13)
- [ ] M16 Development build: `expo-notifications`, регистрация токена устройства
- [ ] M17 Paywall RevenueCat и запрет покупки нанимателю при живом арендодателе (US-18, NFR-8)
- [ ] M18 Maestro: вход, показание с фото, paywall
- [ ] M19 EAS, bundle id, иконки — после аккаунтов магазинов

## P. Боевые адаптеры (нужны секреты владельца)

Локальный стек остаётся на fake/log. Эти пункты не закрывать без учёток Apple, Google и SMS.

- [ ] P1 `STORE_ADAPTER=live` на стенде: App Store и Google Play
- [ ] P2 `PUSH_ADAPTER=live` на стенде: APNs и FCM
- [ ] P3 Боевой SMS на стенде (после R9.3)

## H. Надёжность (перед релизом)

- [ ] H1 k6: паспорт уже открытой квартиры ≤ 2 с (NFR-1), файл 20 МБ ≤ 30 с (NFR-2)
- [ ] H2 Security review (сабагент)
- [ ] H3 Бэкапы Postgres и проверка восстановления
- [ ] H4 NATS auth/TLS
- [ ] H5 Манифесты Kubernetes: снаружи только gateway
- [ ] H6 Коллектор OpenTelemetry в compose или на стенде
- [ ] H7 Трейсы NATS JetStream на publish и consume
