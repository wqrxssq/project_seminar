# .cursor — память и правила агента

| Путь | Что там |
|---|---|
| `rules/*.mdc` | Правила Cursor. `00-core` и `10-git` применяются всегда, остальные — по маске файлов или по описанию |
| `agents/` | Сабагенты: `verifier` (проверка), `researcher` (ресёрч), `plan-runner` (срез roadmap до точки), `plan-worker` (один пункт) |
| `skills/drive-plan/` | Прогнать roadmap до названного пункта: волны сабагентов, PR, заключительный PR |
| `docs/architecture.md` | Как устроены бэкенд и клиент, как добавить сервис, use case или экран |
| `docs/testing.md` | Пирамида тестов и команды |
| `docs/workflow.md` | Git, CI, настройки GitHub |
| `docs/notes.md` | Грабли и неочевидные факты |
| `docs/adr/` | Архитектурные решения (MADR) |
| `plans/roadmap.md` | Общий план проекта по шагам |
| `plans/TEMPLATE.md` | Шаблон ExecPlan |
| `plans/YYYY-MM-DD-*.md` | Планы конкретных задач |

Краткая версия правил для любых агентов — в корневом `AGENTS.md`.
