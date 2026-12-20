# AGENTS.md — Квартирник

Цифровой паспорт квартиры. Бэкенд — Go-микросервисы в `backend/`, клиент — Expo (React Native) в `mobile/` (свой `mobile/AGENTS.md`).
Подробные правила — в `.cursor/rules/*.mdc`, знания и решения — в `.cursor/docs/`, планы — в `.cursor/plans/`.

## Источники правды

- Продукт: `docs/PRD.md`, `docs/SRS.md`, `docs/user-stories.md`.
- Архитектура: `docs/c4.md`, решения: `.cursor/docs/adr/`.
- Внешний API: `backend/api/openapi.yaml` (contract-first).
- Текущий план: `.cursor/plans/roadmap.md`.
- Несколько пунктов до названной точки: скилл `.cursor/skills/drive-plan/`, сабагент `plan-runner`.

## Как работать

1. Работай автономно. Пользователя спрашивай только о необратимом (merge, `--force`, удаление данных и remote-веток, теги, аккаунты и деньги) и о продуктовых решениях, которых нет в docs. Push своей ветки и открытие PR после зелёных проверок и `verifier` делай сам.
2. Большая задача: ресёрч (код + интернет, параллельные сабагенты) → ExecPlan в `.cursor/plans/` → шаги → проверка сабагентом `verifier` → исправления → снова проверка.
3. Выводы сабагентов проверяй сам: запускай, читай код, сверяй версии.
4. Бери зрелые библиотеки вместо велосипедов. Значимый выбор фиксируй в ADR.
5. Документацию для себя веди в `.cursor/docs/`. Найденные грабли записывай в `.cursor/docs/notes.md`.

## Языки

Документация и планы пишутся на русском. Код, комментарии в коде, коммиты и названия веток — на английском.

## Комментарии в коде

Мало, и только «почему»: ограничения, инварианты, неочевидные решения, ссылки на ADR. Не пересказывай код.

## Готово, когда

```bash
make -C backend check             # generate, fmt, lint, arch, unit (перед каждым коммитом)
make -C backend test-integration  # testcontainers: реальный Postgres
make -C backend up migrate ping e2e   # стек в Docker + pytest/schemathesis (перед PR)
make -C backend check-all         # всё вышеперечисленное
pnpm -C mobile check              # клиент: typecheck, lint, format, jest (перед каждым коммитом в mobile/)
pnpm -C mobile doctor:expo        # клиент: expo-doctor (перед PR)
```

Для UI: свой скриншот из браузера или симулятора (`.cursor/rules/40-ui-verification.mdc`).

## Git

- `master` — trunk. Работа идёт в коротких ветках `<type>/<scope>-<slug>`, в master попадает через PR со squash-merge.
- Коммиты: Conventional Commits на английском, например `feat(content): add stories endpoint`.
- Коммиты, ветки, push своей ветки и открытие PR делай сам, когда проверки и `verifier` зелёные. Независимый PR целится в `master`; зависимый от открытого PR — в его ветку и в стек GitHub (`10-git.mdc`).
- Merge, `--force`, удаление remote-веток, push тегов — только с явного разрешения. `--force-with-lease` в свою feature-ветку после rebase стека можно. `--force` в `master` и `--no-verify` нельзя.

## Нельзя

- Править сгенерированный код (`*.gen.go`, `*.pb.go`, `sqlcgen/`, `mobile/src/api/generated/`) руками.
- Импортировать код другого сервиса: только gRPC, HTTP или NATS.
- Пропускать или ослаблять тесты, чтобы стало зелёно.
- Коммитить секреты, `.env`, бинарники и мусор (проверяй `git status`, дополняй `.gitignore`).
