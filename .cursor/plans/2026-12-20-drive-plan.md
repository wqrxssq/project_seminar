# ExecPlan: скилл drive-plan и оркестратор roadmap

- Ветка: `docs/rules-drive-plan`
- Шаг roadmap: нет (процесс агента)
- Статус: done
- Требования: пользователь 2026-12-20 — назвать точку плана, дальше сабагенты до этой точки, в конце заключительный PR

План живой: обновляй его после каждого шага. Новый агент без истории чата должен продолжить работу только по этому файлу.

## Цель

Пользователь называет пункт roadmap (`R1.4`, `M1`, «до конца R1»). Агент доводит срез до этой точки: один PR на пункт, пересекающиеся пункты последовательно, независимые — параллельно в worktree. После PR среза открывается заключительный PR с саммери, планами и документацией. Merge по-прежнему делает пользователь.

## Контекст

Правила: `AGENTS.md`, `00-core.mdc`, `10-git.mdc`, `50-docs-plans.mdc`. Источник среза: `.cursor/plans/roadmap.md`. Существующие сабагенты: `verifier`, `researcher`. `.gitignore` раньше не пускал `.cursor/skills/` в репозиторий.

Ограничение Cursor: основной агент и его прямой сабагент могут запускать сабагентов; внук — нет. Поэтому `plan-worker` не вызывает `verifier`: это делает `plan-runner`, и только после PASS воркер пушит и открывает PR (`10-git.mdc`).

Параллельные писатели в одном checkout затирают друг друга. Task tool даёт `environment: local|cloud`, без флага локального worktree, поэтому оркестратор сам делает `git worktree add` в `.tmp/`. Cloud — только по явной просьбе пользователя.

## Шаги

Каждый шаг — один коммит, у каждого есть проверка.

- [x] 1. Скилл `drive-plan`, сабагенты `plan-runner` и `plan-worker`, ссылки в правилах и `AGENTS.md`, `.cursor/skills/` в `.gitignore`. Проверка: файлы на месте, `git check-ignore .cursor/skills/` не срабатывает, `make -C backend check`.
- [x] 2. Замечания verifier: PR только после PASS, kebab-case slug ветки wrap-up, worktree командой с кавычками, `roadmap.md` в `00-core` после merge. Проверка: повторный `verifier`.
- [x] 3. PR в `master`. Проверка: URL PR, заголовок Conventional Commits.

## Приёмка

- «прогони план до R1.4» поднимает скилл `drive-plan` / `plan-runner`.
- Один пункт — один PR; wrap-up — отдельный PR.
- Воркер не открывает PR до `verifier` PASS.
- Имя ветки wrap-up — латиница kebab-case.

## Progress

- [x] 2026-12-20 13:47 — скилл и агенты добавлены, `make -C backend check` зелёный.
- [x] 2026-12-20 13:50 — коммит `docs(rules): add drive-plan skill and plan-runner`.
- [x] 2026-12-20 13:52 — первый verifier FAIL: порядок PR/verifier, slug ветки, worktree, roadmap в 00-core.
- [x] 2026-12-20 13:55 — повторный verifier PASS.

## Surprises & Discoveries

- Вложенный `plan-worker` не может запустить `verifier`: лимит Cursor — два уровня сабагентов.
- `.cursor/*` в `.gitignore` скрывал бы скилл, если не добавить `!.cursor/skills/`.

## Decision Log

- 2026-12-20 — оркестратор `plan-runner` и исполнитель `plan-worker` разделены — внук не запускает `verifier`.
- 2026-12-20 — параллель только после `git worktree add` в `.tmp/` — иначе общий checkout и порты compose.
- 2026-12-20 — чекбокс roadmap после merge — как уже написано в `roadmap.md`.

## Outcomes & Retrospective

Скилл `drive-plan` и сабагенты `plan-runner` / `plan-worker` ведут roadmap до названной точки. Воркер открывает PR только после `verifier` PASS. Заключительный PR сводит саммери, планы и документацию. Живой прогон «до R1.4» в этом PR не запускался.
