# Workflow: git, CI, GitHub

ADR 0003. Правила — `.cursor/rules/10-git.mdc`.

## Цикл задачи

```
master ──┬───────────────────────────── squash ──▶ master
         └─ feat/content-stories: commit, commit, check-all ─ (разрешение) push → PR → CI → squash merge
```

1. `git switch master && git pull --ff-only && git switch -c <type>/<scope>-<slug>`.
2. Маленькие коммиты, перед каждым `make -C backend check` (или `pnpm -C mobile check` для `mobile/`).
3. Перед PR — `make -C backend check-all`, для `mobile/` ещё `pnpm -C mobile doctor:expo`, и `verifier`.
4. Спросить пользователя про push. После «да»: `git push -u origin <branch>`, PR с заголовком в формате Conventional Commits.
5. CI зелёный → squash merge → удалить ветку → `git switch master && git pull --ff-only`.

## Локальные хуки

`lefthook install` один раз на клон (lefthook ставится через brew).

| Хук | Что проверяет |
|---|---|
| pre-commit | `golangci-lint fmt` и `run --new-from-rev`, `make arch`, ruff, actionlint; для `mobile/` — prettier, eslint, `tsc` |
| commit-msg | формат Conventional Commits |
| pre-push | `make check`, `pnpm check` в `mobile/` |

## Настройки GitHub (сделать владельцу репозитория один раз)

Репозиторий: `github.com/wqrxssq/dev`, trunk — `master`.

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
