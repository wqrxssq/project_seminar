# Квартирник

Цифровой паспорт квартиры: документы, техника, гарантии, платежи и показания у арендодателя и арендатора в одном сервисе.

Архитектурный лист к сдаче 19.12.2026: [`architecture/README.md`](architecture/README.md), PDF [`ARD_notice.pdf`](ARD_notice.pdf).

## One-pager

Презентационный лист лежит в [`one_pager/`](one_pager/):

- [`one-pager.html`](one_pager/one-pager.html) — исходная вёрстка, один вертикальный лист 210×478 мм
- [`one-pager.pdf`](one_pager/one-pager.pdf) — готовый PDF
- [`one-pager.png`](one_pager/one-pager.png) — превью

Открыть вёрстку в браузере:

```bash
open one_pager/one-pager.html
```

## Презентация

Статус сделанного — в [`docs/kt1.pptx`](docs/kt1.pptx): C4, роли микросервисов, выбор River и план работ.

## Backend

Go-бэкенд — в [`backend/`](backend/README.md). Домены и границы описаны в [`docs/c4.md`](docs/c4.md). Все сервисы отвечают на `GET /ping`. Сторис читаются через `api-gateway` (`GET /v1/stories`); `content` отдаёт их gateway по gRPC.

## Mobile

Клиент на Expo (React Native) лежит в [`mobile/`](mobile/). Нужны Node 26 и pnpm 12 (`brew install node pnpm`).

```bash
cd mobile
pnpm install
pnpm web     # http://localhost:8081
pnpm check   # typecheck, lint, format, тесты
```

## Разработка

- Правила для людей и агентов — в [`AGENTS.md`](AGENTS.md). Подробные правила Cursor — в [`.cursor/rules/`](.cursor/rules/).
- Архитектурные решения — в [`.cursor/docs/adr/`](.cursor/docs/adr/), план работ — в [`.cursor/plans/roadmap.md`](.cursor/plans/roadmap.md).
- Git: trunk-based разработка, короткие ветки от `master`, squash merge, Conventional Commits.
- Проверка перед коммитом: `make -C backend check` и `pnpm -C mobile check`, перед PR: `make -C backend check-all`.
