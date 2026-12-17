# 0001. Гексагональная архитектура (DDD-lite) внутри сервиса

- Статус: accepted
- Дата: 2026-12-17

## Контекст и проблема

13 Go-сервисов, у каждого свои агрегаты и инварианты (`docs/c4.md`), своя Postgres, позже gRPC, NATS, River и S3. Нужна одна строгая раскладка, которую понимает агент, которую проверяет машина и которая не превращается в набор DTO-слоёв.

## Рассмотренные варианты

1. Гексагональная (ports & adapters) + DDD-lite: `domain` / `app` / `adapters`.
2. Clean Architecture по шаблону evrone/go-clean-template: entity / usecase / repo / controller.
3. Трёхслойная: handler / service / repository.
4. Vertical slices без общего домена.

## Решение

Выбран вариант 1:

- инварианты из c4 получают единственный дом — `domain`;
- инфраструктура подменяется через порты в `app`, поэтому unit-тесты не требуют Docker;
- слоёв меньше, чем в Clean Architecture;
- раскладка повторяет эталонные Go-примеры (ThreeDotsLabs wild-workouts).

Раскладка: `internal/<svc>/internal/{domain,app,adapters}`. Корень `internal/<svc>/<svc>.go` — composition root, единственный экспорт — `Run`. Общая инфраструктура лежит в `internal/platform`, без доменного знания.

### Последствия

- Хорошо:
  - компилятор запрещает импорт между сервисами (вложенный `internal/`);
  - каждый слой тестируется отдельно;
  - новый сервис собирается по рецепту из `architecture.md`.
- Плохо:
  - длинные пути импорта;
  - маппинг DTO ↔ domain пишется руками в адаптерах.

### Как проверяется

- `make arch` (go-arch-lint, `backend/.go-arch-lint.yml`): направление зависимостей и разрешённые библиотеки по слоям. Работает в CI в job `lint`.
- Компилятор не даёт импортировать `internal/` чужого сервиса.

## Источники

- https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example
- https://go.dev/doc/modules/layout
- https://github.com/fe3dback/go-arch-lint
