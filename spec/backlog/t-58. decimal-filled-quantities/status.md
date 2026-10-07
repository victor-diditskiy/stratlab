# Прогресс t-58

Текущий этап: 03 — нужен независимый reviewer context; этапы 00–02 завершены.
Flow: task-flow (см. `task.md`).

## Baseline и сохранность изменений

- Исходный HEAD: `292e7de`.
- В worktree до этапа уже находились незакоммиченные материалы T-58 (`proposal.md`, `proposal_review.md`,
  `task.md`) и изменения `spec/upcoming_backlog.md`; другие пользовательские изменения не затрагивались.
- Перед точечной правкой backlog сохранена исходная рабочая версия:
  `/tmp/t58-upcoming-backlog-before-00.md`.
- Перед добавлением заметки о SCR-58-008 в backlog сохранено текущее состояние:
  `/tmp/t58-upcoming-backlog-before-trade-volume-note.md`.
- Перед уточнением различия order fill / position volume сохранены предыдущие версии документов:
  `/tmp/t58-proposal-before-order-vs-position-clarification.md`,
  `/tmp/t58-review-before-order-vs-position-clarification.md`,
  `/tmp/t58-requirements-before-order-vs-position-clarification.md`,
  `/tmp/t58-status-before-order-vs-position-clarification.md`.
- Перед продолжением 2026-10-06 после решения DEC-58-001 сохранён точный baseline затрагиваемых файлов:
  `/tmp/t58-resume-baseline/` (`proposal.md`, `proposal_review.md`, `requirements.md`, `status.md`,
  `upcoming_backlog.md`).
- В рамках этапа добавлены `requirements.md` и этот `status.md`, обновлена строка T-58 в backlog;
  после уточнения пользователя исправлены proposal/review, чтобы отделить fill заявки от объёма позиции.

## Решения и согласования

- Пользователь поручил следовать полному task-flow для T-58; это разрешение продолжить работу по текущему
  proposal.
- DEC-58-001 принят пользователем 2026-10-06: `nil`/empty — отсутствие нового наблюдения, прежний максимум
  сохраняется; явный `0` является отдельным observation и не снижает уже известный максимум.
- Gate re-arm при malformed live quantity относится к reconciliation owners t-50/t-73 и не блокирует
  requirements t-58.
- Пользователь уточнил, что `ExecutedQuantity` относится к заявке, а исполненный объём позиции считается
  по Trades. Proposal/requirements отражают это разделение. В коде обнаружено отдельное несоответствие:
  `closeSizeOfLocked` пока рассчитывает остаток через order fills; SCR-58-008 выделен в отдельную задачу
  T-76 и не включён в scope t-58.

## Результаты этапов 00–02

- Этап 00 завершил `requirements.md` r1 после решения DEC-58-001.
- Этап 01 создал `acceptance_criteria.md` r1 с покрытием REQ-001–006.
- Этап 02 создал `constraints.md` r1; отмечены optional observation, monotone identity evidence,
  exact SQL persistence без fixed-scale rounding и границы error handoff.
- В scope T-58 не входит расчёт объёма позиции; SCR-58-008 перенесён в отдельную постановку T-76.
- План реализации не создавался. Перед планированием требуется независимый этап 03 и approval по его verdict.

## Проверки

- Статическая сверка requirements/AC/constraints с proposal, order ingress, identity/store persistence/read paths
  и владельцами downstream side effects: выполнена автором; независимой проверкой не является.
- `git diff --check`: PASS; проверка trailing whitespace по затронутым документам: замечаний нет;
  ссылки на созданные AC/constraints и перенесённый T-76 существуют.
- Тесты, сборка, БД и broker RPC: не запускались/не использовались; этапы документарные.

## Handoff для независимого этапа 03

Проверить пакет `requirements.md` r1, `acceptance_criteria.md` r1, `constraints.md` r1 против актуальных
ingress/read paths и прежних SCR-58-005/007; отдельно оценить optional observation, exact SQL precision,
Place error handoff и границы владельцев T-50/T-63/T-65/T-69/T-73/T-76. Автор этого пакета не выставляет
verification verdict. После независимого PASS показать результат пользователю до этапа 04.
