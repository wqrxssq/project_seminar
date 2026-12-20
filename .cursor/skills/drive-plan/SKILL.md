---
name: drive-plan
description: >-
  Drive .cursor/plans/roadmap.md until a named checkpoint by launching
  plan-worker subagents sequentially when tasks overlap and in parallel when
  they do not, opening one PR per item, then a final wrap-up PR that
  summarizes the work and updates docs and plans. Use when the user names a
  roadmap stop point such as R1.4, M1, «до пункта», «прогони план до»,
  «дойди до», drive the plan until, or asks to run several roadmap items.
---

# Drive plan

Пользователь называет точку остановки. Дальше работа идёт до этой точки включительно: сабагенты, PR на каждый пункт, в конце заключительный PR.

Полный цикл исполнителя — сабагент `plan-runner` (`.cursor/agents/plan-runner.md`). Этот скилл — как его запустить и что проверить в ответе.

## Когда какой путь

- Ты основной агент чата: запусти `plan-runner` через Task (`subagent_type: plan-runner`) и передай точку остановки, исходную формулировку пользователя и текущее состояние git. Сам пункты roadmap не реализуй.
- Ты уже `plan-runner`: этот файл не пересказывай, исполняй `.cursor/agents/plan-runner.md`.
- Точки остановки нет: спроси через `AskQuestion` (варианты — ближайшие незакрытые пункты `roadmap.md`). Без ответа не стартуй.

Сабагент не видит этот чат. В промпт `plan-runner` положи всё нужное.

## Что передать plan-runner

```
Checkpoint: <R1.4 | M1 | конец R1 | …>
User wording: <как сказал пользователь>
Repo: /Users/wqrxssq/MyRepos/project seminar
Git: <branch, clean/dirty, open PRs if known>
Stop after wrap-up PR. Do not merge.
Return the report format from .cursor/agents/plan-runner.md.
```

Путь репозитория содержит пробел: в shell всегда кавычки.

## Как читать ответ

Прими работу только если в отчёте есть:

1. Точка остановки и список пунктов, которые входили в срез.
2. По каждому пункту: ветка, PR URL, вердикт `verifier`.
3. URL заключительного PR.
4. Что сознательно не делалось (параллельная дорожка M/R, merge, вопросы без ответа).

Если `plan-runner` остановился на блокере — покажи блокер пользователю, не продолжай срез сам в том же ходе.

## Примеры

- «прогони план до R1.4» → checkpoint `R1.4`
- «дойди до M1» → checkpoint `M1`
- «закрой R1» / «до конца R1» → checkpoint `конец R1` (все незакрытые R1.*)
- `/plan-runner до R1.5` → пользователь вызвал агента напрямую

## Дополнительно

- Разбор пересечений, волны и шаблоны промптов: [reference.md](reference.md)
- Как устроен один пункт: `AGENTS.md`, `.cursor/rules/00-core.mdc`, `.cursor/rules/10-git.mdc`
