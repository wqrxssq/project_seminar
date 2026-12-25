# Drive plan — справочник

Читай, когда собираешь граф пунктов или пишешь промпт воркеру. Исполнитель цикла — `plan-runner`.

## Точка остановки

Источник правды: `.cursor/plans/roadmap.md`.

| Формулировка | Срез |
|---|---|
| `R1.4`, `до R1.4` | все незакрытые пункты дорожки R от текущего места до R1.4 включительно |
| `конец R1`, `закрой R1` | все незакрытые `R1.*` |
| `R2` | незакрытые пререквизиты R2 (как минимум незакрытый R1, если R2 от него зависит) и пункты R2 |
| `M1` | незакрытые пререквизиты M1 и сам M1 |
| `H` | только если пользователь явно назвал H; иначе не включать |

Уже отмеченные `[x]` пропускай. Открытый PR по пункту — не начинай пункт заново: учти его как сделанный в этом срезе, если PR открыт и проверки на нём зелёные; иначе сначала доведи этот PR.

Параллельная дорожка (`M` рядом с `R`, и наоборот) входит в срез только если пользователь её назвал или пункт является пререквизитом названной точки (`M3` после `M2`, `M12` после `R9.1`). Иначе перечисли её в отчёте как не входившую в срез.

Пререквизит — явная пометка в roadmap (`после M1`, `после R9.1`) или предыдущий пункт той же дорожки (`R1.3` после `R1.2`).

## Пересечение

Пункты **пересекаются**, если верно хотя бы одно:

- один должен быть готов до другого;
- оба меняют одни и те же файлы или сервисы (`openapi.yaml`, gateway, `go.mod`, `platform/`, compose, CI, `.cursor/docs/architecture.md`, `.cursor/docs/notes.md`, `roadmap.md`);
- второй читает контракт или поведение, которое первый ещё не влил и не открыл в PR;
- оба требуют `make -C backend up` / e2e / `check-all` на одной машине в одну волну.

Пункты **независимы**, только если нет пересечения по списку выше. Сомнение → считать пересекающимися и вести последовательно.

`roadmap.md` в рабочих PR пунктов не отмечай: отметка после merge. Общие `.cursor/docs/notes.md` и `architecture.md` воркер может дополнять фактами своего пункта; заключительный PR сводит расхождения.

## Волны

1. Собери незакрытые пункты среза в порядке roadmap.
2. Нарежь на волны: внутри волны только взаимно независимые пункты; следующий пункт с зависимостью ждёт предыдущую волну.
3. Волна из одного пункта или из пересекающихся — строго по одному `plan-worker`.
4. Волна из двух и более независимых — сначала worktree, потом параллельные `plan-worker`. Cloud — только по явной просьбе пользователя. Worktree не создался — волна последовательная.

```bash
git worktree add "/Users/wqrxssq/MyRepos/project seminar/.tmp/wt-<slug>" -b <type>/<scope>-<slug> <base>
```

5. Реализацию в изолированных копиях можно вести параллельно. `check-all`, `docker compose -p kvartirnik` и e2e на этой машине — только по одному стеку за раз: порты 8080, 8081, 18081–18092 общие.
6. Воркер сдаёт ветку после своих `check`/`check-all` и **не открывает PR**. Оркестратор запускает `verifier`. После PASS воркер пушит и открывает PR. Воркер — внук основного агента и дальше сабагентов не запускает.

Зависимый пункт при открытом нижнем PR: ветка от головы нижней ветки, база PR — эта ветка, стек GitHub (`10-git.mdc`). Независимые PR в стек не складывай.

## Промпт plan-worker

```
You are implementing exactly one roadmap item. Do not start the next item.
Do not launch subagents. Do not merge. Do not mark roadmap.md checkboxes.

Repo: <absolute path, quote it in shell>
Worktree: <absolute path or "main checkout">
Item: <R1.3 JWT …>
ExecPlan: <path or "create from TEMPLATE.md">
Branch: <type/scope-slug>
Base: <master | previous branch>
PR base: <master | previous branch>
Stack: <none | link to PR #N>
Isolation: stay inside Worktree; do not switch the main checkout.

Follow AGENTS.md, 00-core.mdc, 10-git.mdc.
Commit after each green step. Run check-all or the docs/mobile equivalent.
Do not push and do not open a PR until the orchestrator returns verifier PASS.
Then push and open the PR.

Return:
ITEM: <id>
BRANCH: <name>
WORKTREE: <path>
PR: <url or NONE>
COMMITS: <oneline list>
CHECKS: <commands and ok/fail>
DOCS: <files touched>
BLOCKER: <none or text>
```

## Заключительный PR

После PR всех пунктов среза (или стопа с частичным срезом — тогда wrap-up всё равно опиши честно):

- Слаг точки: `R1.4` → `r1-4`, `M1` → `m1`, `конец R1` → `r1`. Ветка `docs/plans-wrap-up-<slug>` от актуального `master`, если итог не опирается на невлитый код.
- Если документация описывает поведение, которого ещё нет в `master`, стек на последний связанный PR.
- Содержание: саммери, список PR, правки `.cursor/docs/`, планов (Progress, Outcomes), `roadmap.md` без ложных `[x]` для невлитого, `notes.md` если всплыли грабли.
- Проверка: `make -C backend check`, сабагент `verifier`.
- Заголовок вида `docs(plans): summarize work through r1-4`.

## Стоп

Останови срез и не открывай «успешный» wrap-up как будто всё сделано, если:

- нужен ответ пользователя (продукт, которого нет в `docs/`, merge, секреты, платный сервис);
- воркер дважды не довёл пункт до зелёного `verifier`;
- грязное дерево на основном checkout, которое нельзя отнести к текущему пункту.

Частичный wrap-up допустим: перечисли, что открыто, что нет, и почему остановились.
