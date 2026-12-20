# Workflow: git, CI, GitHub

ADR 0009 (заменяет 0003). Правила — `.cursor/rules/10-git.mdc`.

## Цикл задачи

```
master ──┬──────────────────────────── squash ──▶ master
         └─ feat/content-stories: commit, commit, check-all, verifier ─ push → PR → CI → squash merge
```

1. Независимая задача: `git switch master && git pull --ff-only && git switch -c <type>/<scope>-<slug>`.
2. Маленькие коммиты, перед каждым `make -C backend check` (или `pnpm -C mobile check` для `mobile/`).
3. Перед PR — `make -C backend check-all` для кода, `make -C backend check` для docs/rules, для `mobile/` ещё `pnpm -C mobile doctor:expo`, и `verifier`.
4. Если проверки зелёные, агент сам делает `git push -u origin HEAD` и открывает PR. Заголовок — Conventional Commits, тело — шаблон репозитория, PR ready for review.
5. CI зелёный → squash merge делает пользователь → удалить ветку с разрешения → `git switch master && git pull --ff-only`.
6. Merge, `push --force`, удаление remote-веток и теги — только с разрешения. `--force-with-lease` в свою feature-ветку после rebase стека агент делает сам. Force в `master` запрещён.

Пока PR не влит, следующую **независимую** задачу начинай от свежего `master` и открывай отдельный PR в `master`. Следующую **зависимую** задачу начинай от головы открытого PR: база нового PR — ветка предыдущего, PR свяжи в стек GitHub, чтобы в diff был только слой и в шапке была карта стека.

Несколько пунктов roadmap до названной точки ведёт `plan-runner` (скилл `drive-plan`): пересекающиеся пункты — последовательно, независимые — параллельно в изолированных копиях. После PR среза открывается заключительный PR с саммери, планами и документацией.

## Стек GitHub

Нужны `gh` ≥ 2.90 и расширение `github/gh-stack` (`gh extension install github/gh-stack`).

- Нижний PR: `--base master`.
- Верхний PR: `--base <ветка нижнего>`.
- Связать без интерактива: `gh stack link --open <pr-низ> <pr-верх>`. Если ведёшь стек командами `gh stack`, передавай имена веток и `submit --auto --open`.
- Независимые PR в один стек не класть: иначе merge нижней без нужды держит верхнюю.

Документация: https://docs.github.com/en/pull-requests/get-started/stacked-prs-quickstart

## GitHub CLI

`gh auth login` на этой машине может не пройти: у git-credential нет scope `read:org`. Для `gh pr create` и `gh api` достаточно `GH_TOKEN` из `git credential fill` (`protocol=https`, `host=github.com`). Токен в логи и в файлы репозитория не писать. Интерактивный логин не запускать.

## Локальные хуки

`lefthook install` один раз на клон (lefthook ставится через brew).

| Хук | Что проверяет |
|---|---|
| pre-commit | `golangci-lint fmt` и `run --new-from-rev`, `make arch`, ruff, actionlint; для `mobile/` — prettier, eslint, `tsc` |
| commit-msg | формат Conventional Commits |
| pre-push | `make check`, `pnpm check` в `mobile/` |

## Настройки GitHub (сделать владельцу репозитория один раз)

Репозиторий: `github.com/wqrxssq/project_seminar`, trunk — `master`.

- **Settings → General → Pull Requests:**
  - оставить только «Allow squash merging», default message: «Pull request title»;
  - включить «Automatically delete head branches».
- **Settings → Rules → Rulesets → New ruleset** для `master`:
  - Require a pull request before merging;
  - Require status checks: `lint`, `unit`, `integration`, `vuln`, `e2e`, `openapi`, `workflows`, `mobile`, `conventional`;
  - Require linear history;
  - Block force pushes;
  - Restrict deletions.
- Ветку `main` на remote (в ней только «first commit») удалить: `git push origin --delete main`, только с разрешения.
- **Dependabot** включается файлом `.github/dependabot.yml`. Его PR проходят тот же CI.
