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

- [ ] Задачи месяца из событий, день срока, `task.due`, доставка (APNs и FCM за портом) — открыт #37

## R7. Платежи, документы, история (FR-12, FR-14, FR-16)

- [ ] payments, documents (видимость и поколение), history (лента Premium) — открыт #38

## R8. Режим арендодателя — gateway (FR-17)

- [ ] Склейка экрана из membership, metering и payments — открыт #41

## M. Мобильный клиент (параллельно с R1+)

- [x] M0 Каркас Expo: pnpm, TS strict, ESLint и Prettier, Expo Router, i18n ru, theme tokens, CI для `mobile/` (#3)
- [ ] M1 Генерация клиента из `openapi.yaml`, TanStack Query, первый экран «Сторис» поверх content (проверка через Expo web и скриншот)
- [ ] M2 Вход по коду (после R2)
- [ ] M3 Паспорт, техника, документы, показания с фото, календарь, платежи — по мере R3–R7
- [ ] M4 Пуши, Premium (RevenueCat), Maestro e2e

## H. Надёжность (перед релизом)

- [ ] Нагрузочный тест k6, security review (сабагент), бэкапы Postgres, NATS auth/TLS, Kubernetes-манифесты
