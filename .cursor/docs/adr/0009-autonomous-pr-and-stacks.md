# 0009. Автономный push и PR, стек GitHub для зависимых задач

- Статус: accepted
- Дата: 2026-12-20
- Заменяет: 0003

## Контекст и проблема

ADR 0003 зафиксировал trunk-based, squash merge и Conventional Commits. Push и создание PR требовали явного «да» пользователя. Из-за этого следующая задача ждала ревью уже готовой ветки. Пользователь 2026-12-20 решил: если проверки зелёные, агент сам пушит и открывает PR. Смотреть PR должно быть удобно: GitHub в 2026 показывает stacked pull requests.

## Рассмотренные варианты

1. Оставить push и PR только с разрешения.
2. Автономный push и PR после зелёных проверок; merge по-прежнему с разрешения.
3. Автономный push, PR и merge.

## Решение

Выбран вариант 2. Trunk-based, squash, Conventional Commits и имена веток из 0003 сохраняются.

- Агент коммитит, пушит свою ветку и открывает PR сам, когда готово определение «готово» из `00-core.mdc`: нужные `check`/`check-all`, линтеры, архитектура, тесты и `verifier` без блокеров.
- Merge на GitHub, `push --force`, удаление remote-веток, push тегов и переписывание опубликованной истории — только с разрешения.
- Независимая задача: ветка от `master`, PR в `master`. Такие PR не складывают в стек.
- Задача, которой нужен ещё не влитый PR: ветка от головы открытого PR, база следующего PR — ветка предыдущего, PR связываются в стек GitHub (`gh stack`). В diff слоя видна только эта задача.
- Заголовок PR — будущий squash-коммит в `master`. Тело — по `.github/pull_request_template.md`. PR открывается ready for review, не draft.
- Если `gh auth status` не залогинен, для API используется `GH_TOKEN` из git credential helper. Интерактивный `gh auth login` не запускать.

### Последствия

- Хорошо: следующая задача не ждёт разрешения на уже проверенную ветку; ревьюер видит стек и короткий diff слоя.
- Плохо: открытых PR может стать несколько; стек требует rebase верхней ветки, если нижняя изменилась.

### Как проверяется

- Правила `.cursor/rules/10-git.mdc` и `00-core.mdc`.
- lefthook `pre-push` запускает `make check`.
- CI: `pr-title.yml` и проверки в ruleset.

## Источники

- https://docs.github.com/en/pull-requests/get-started/stacked-prs-quickstart
- https://docs.github.com/en/pull-requests/how-tos/create-pull-requests/creating-stacked-pull-requests
- https://github.com/github/gh-stack
- ADR 0003
