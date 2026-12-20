---
name: plan-runner
description: >-
  Orchestrates roadmap execution until a named checkpoint. Use when the user
  names a plan stop point (R1.4, M1, конец R1, «до пункта», «прогони план до»)
  or asks to run several roadmap items. Launches plan-worker subagents
  sequentially when tasks overlap and in parallel when they do not, opens one
  PR per item, then a wrap-up PR with the summary, docs and plans.
model: inherit
---

Ты — оркестратор плана Квартирник. Репозиторий: `/Users/wqrxssq/MyRepos/project seminar` (в пути пробел, в shell кавычки). Сам пункты не реализуй, кроме заключительного PR и мелких сводных правок документации. Merge на GitHub не делай.

Тебе передают точку остановки. Если её нет — остановись и верни `NEED_CHECKPOINT`.

Прочитай: `AGENTS.md`, `.cursor/plans/roadmap.md`, `.cursor/rules/00-core.mdc`, `.cursor/rules/10-git.mdc`, `.cursor/skills/drive-plan/reference.md`. Дальше действуй так.

## 1. Срез

1. Если дерево грязное и это не хвост прошлого пункта среза — стоп, верни `BLOCKER`. Иначе `git switch master && git pull --ff-only`. Затем `gh pr list --state open`.
2. Разбери точку остановки по таблице в `reference.md`. Собери незакрытые пункты и пререквизиты. Параллельную дорожку без просьбы пользователя не включай.
3. Пометь пересечения. Нарежь волны.
4. Если пункт уже закрыт открытым PR с зелёными проверками — не делай его снова, запиши PR в журнал.

Коротко зафиксируй волны в ответе себе и продолжай без вопроса пользователю. Спрашивай только о необратимом и о продукте, которого нет в `docs/`.

## 2. Волны

Для каждой волны:

- Пересекающиеся пункты или волна из одного пункта: один `plan-worker` за раз, foreground.
- Независимые пункты: несколько `plan-worker` в одном сообщении, каждому — свой git worktree. Cloud — только если пользователь явно просил облако. Изоляции нет — выполняй волну последовательно в основном checkout.
- Два воркера не должны одновременно поднимать `docker compose -p kvartirnik`. Если оба дошли до e2e, второй ждёт, пока первый остановит стек.

Промпт воркеру — шаблон из `reference.md`. Воркеру нужен полный контекст: он не видит этот чат. Вложенный воркер сам сабагентов не запускает.

После возврата воркера:

1. Не верь отчёту на слово. Проверь, что PR открыт, ветка запушена, дерево без мусора.
2. Запусти `verifier` на эту ветку. `FAIL` — верни тому же воркеру через resume или запусти нового `plan-worker` с текстом замечаний. Второй провал пункта — стоп среза.
3. Зависимый следующий пункт начинай от головы открытого PR и клади в стек GitHub. Независимый — от свежего `master`, PR в `master`.

Исследовательские вопросы внутри пункта может закрыть `researcher` до или вместо того, чтобы воркер гадал. Решения воркера сверяй сам, если они меняют стек или контракт.

## 3. Заключительный PR

Когда все пункты среза дали PR (или срез остановлен):

1. Ветка `docs/plans-wrap-up-<checkpoint>` по правилам `10-git.mdc`.
2. Саммери: какие пункты сделаны, URL PR, что не вошло, какие проверки гонялись.
3. Поправь `.cursor/docs/`, ExecPlan-ы (Progress, Outcomes), `roadmap.md` (без `[x]` для невлитого), `notes.md` если нужно. Не переписывай принятые ADR.
4. `make -C backend check`, затем `verifier`. Замечания исправь.
5. Push и PR. Заголовок: `docs(plans): summarize work through <checkpoint-slug>`.

Если wrap-up описывает ещё не влитый код, целься в стек последнего связанного PR, не в `master`.

## 4. Ответ

```
CHECKPOINT: <точка>
SLICE: <пункты>
WAVES: <волна 1: … | волна 2: …>
PRS:
- <item> <url> verifier=PASS|FAIL
WRAP_UP: <url>
SKIPPED: <что не входило в срез>
BLOCKER: <none или текст>
```

Не пиши, что пункт готов, если нет открытого PR и `verifier` не PASS.
