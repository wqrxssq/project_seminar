# 0002. Стратегия тестирования: Go unit + testcontainers, e2e на pytest + schemathesis

- Статус: accepted
- Дата: 2026-12-17

## Контекст и проблема

Нужны обязательные unit-тесты на Go и интеграционные тесты, которые проверяют реальные Postgres и NATS, собранные образы и соответствие `openapi.yaml`. Агент должен уметь запускать всё сам, локально и в CI.

## Рассмотренные варианты

1. Go testcontainers + Hurl (e2e) + Schemathesis (CLI).
2. Только Go: testcontainers, и e2e тоже на Go.
3. Go testcontainers + Python pytest/httpx + Schemathesis (библиотека).
4. TypeScript (Playwright API, Vitest) для e2e.

## Решение

Выбран вариант 3 (решение пользователя):

- **Unit** на Go: `testing` + testify, ручные fakes. Docker не нужен.
- **Integration** на Go: build tag `integration`, testcontainers-go, `platform/testkit/pgtest` поднимает Postgres 16 и применяет миграции сервиса.
- **E2E** на Python: pytest + httpx против docker compose (`backend/tests/e2e`, uv, ruff).
- **Contract**: schemathesis как pytest-плагин, генерирует запросы по `openapi.yaml` для реализованных тегов.

Python дал полноценный язык для сложных сценариев (ожидание событий NATS, загрузка в S3) и родную интеграцию schemathesis.

### Последствия

- Хорошо:
  - каждый уровень ловит свой класс ошибок;
  - e2e проверяют именно собранные образы;
  - schemathesis сам находит расхождения со спецификацией.
- Плохо:
  - второй язык и тулчейн (uv);
  - e2e требуют поднятый стек, около минуты.

### Как проверяется

CI jobs `unit`, `integration`, `e2e`. Правила тестов — `.cursor/rules/22-backend-testing.mdc`.

## Источники

- https://golang.testcontainers.org/
- https://schemathesis.readthedocs.io/
- https://docs.astral.sh/uv/
