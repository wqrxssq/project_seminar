# 0003. Trunk-based, squash merge, Conventional Commits на английском

- Статус: superseded by 0009
- Дата: 2026-12-17

## Контекст и проблема

В команде 1–3 человека и агент, который коммитит часто. История должна оставаться читаемой и линейной, `master` — всегда рабочим, а push — под контролем пользователя.

## Рассмотренные варианты

1. Trunk-based: короткие ветки, PR, squash merge.
2. GitHub Flow + rebase merge: все коммиты ветки попадают в master.
3. Git Flow: develop и release-ветки.

## Решение

Выбран вариант 1 (решение пользователя). Trunk — `master` (решение пользователя; `main` на remote лишняя).

- Ветки называются `<type>/<scope>-<slug>`.
- Один PR превращается в один коммит в master. Заголовок PR = сообщение коммита: Conventional Commits на английском, его проверяет `pr-title.yml`.
- Внутри ветки коммиты делаются часто. Агенту не нужно их «вылизывать»: squash уберёт шум.
- Агент коммитит и создаёт ветки сам. Push, PR и merge — только с разрешения пользователя.
- Релизы — теги `vX.Y.Z` на master.

### Последствия

- Хорошо:
  - линейная история, `git log --oneline master` читается как changelog;
  - легко откатить целую фичу.
- Плохо:
  - детальная история ветки остаётся только в PR на GitHub.

### Как проверяется

- lefthook: `commit-msg` проверяет формат, `pre-push` запускает `make check`.
- CI: `pr-title.yml` и обязательные проверки в ruleset (настройки описаны в `.cursor/docs/workflow.md`).

## Источники

- https://trunkbaseddevelopment.com/
- https://www.conventionalcommits.org/en/v1.0.0/
- https://github.com/amannn/action-semantic-pull-request
