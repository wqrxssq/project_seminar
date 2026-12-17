# Тестирование

ADR 0002. Правила для кода тестов — `.cursor/rules/22-backend-testing.mdc`.

## Пирамида

| Уровень | Что ловит | Скорость | Docker |
|---|---|---|---|
| Unit (Go) | Инварианты домена, логика use case, маппинг HTTP | секунды | нет |
| Integration (Go, `-tags=integration`) | SQL, миграции, CHECK-и, драйвер | несколько секунд на пакет | testcontainers |
| E2E (pytest) | Собранные образы, compose-сеть, healthcheck, реальные ответы | ~1 мин со сборкой | compose |
| Contract (schemathesis) | Соответствие ответов `openapi.yaml`, 5xx на странных входах | секунды | compose |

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

## Негативная проверка тестов

Тест, который никогда не падает, бесполезен. Для нового уровня проверки один раз сломай поведение руками и убедись, что тест покраснел. Например, `DELETE FROM stories WHERE id='insurance'` роняет контрактный и сценарные e2e-тесты.

## CI (`.github/workflows/ci.yml`)

| Job | Что делает |
|---|---|
| lint | golangci-lint, проверка формата, go-arch-lint, проверка, что сгенерированный код свежий |
| unit | `-race -shuffle`, coverage в summary |
| integration | testcontainers |
| vuln | govulncheck |
| openapi | redocly lint |
| workflows | actionlint |
| e2e | compose up `--wait`, migrate, ping, pytest, логи при падении |
