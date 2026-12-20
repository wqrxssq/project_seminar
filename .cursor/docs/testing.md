# Тестирование

ADR 0002. Правила для кода тестов — `.cursor/rules/22-backend-testing.mdc`.

## Пирамида

| Уровень | Что ловит | Скорость | Docker |
|---|---|---|---|
| Unit (Go) | Инварианты домена, логика use case, маппинг HTTP | секунды | нет |
| Integration (Go, `-tags=integration`) | SQL, миграции, CHECK-и, драйвер, outbox/inbox, JetStream | несколько секунд на пакет | testcontainers |
| E2E (pytest) | Собранные образы, compose-сеть, healthcheck, реальные ответы. Защищённые маршруты — с stub bearer | ~1 мин со сборкой | compose |
| Contract (schemathesis) | Соответствие ответов `openapi.yaml`, 5xx на странных входах, `401` без токена | секунды | compose |
| Mobile (jest-expo, RNTL) | Экраны по роли и подписи, навигация (`renderRouter`), i18n | секунды | нет |

## Команды (`cd backend`)

```bash
make check             # generate + fmt-check + lint + arch + unit
make test-integration  # unit + integration
make cover             # coverage по всем тестам
make up migrate ping   # стек
make e2e               # pytest против стека (E2E_HOST, по умолчанию 127.0.0.1)
make vuln              # govulncheck
make check-all         # всё подряд, перед PR
make down              # остановить; данные: docker compose -p kvartirnik down -v
```

Клиент (`cd mobile`): `pnpm check` (typecheck, lint, format, jest), `pnpm test -- --watch`, `pnpm doctor:expo`, `pnpm export:web`.

## Негативная проверка тестов

Тест, который никогда не падает, бесполезен. Для нового уровня проверки один раз сломай поведение руками и убедись, что тест покраснел. Например, `DELETE FROM stories WHERE id='insurance'` роняет контрактный и сценарные e2e-тесты.

## CI (`.github/workflows/ci.yml`)

| Job | Что делает |
|---|---|
| lint | golangci-lint, проверка формата, go-arch-lint, buf lint/format, проверка, что сгенерированный код свежий |
| unit | `-race -shuffle`, coverage в summary |
| integration | testcontainers |
| vuln | govulncheck |
| openapi | redocly lint |
| workflows | actionlint |
| e2e | compose up `--wait`, migrate, ping, pytest, логи при падении |
| mobile | `pnpm install --frozen-lockfile`, `pnpm check`, expo-doctor, `expo export --platform web` |
