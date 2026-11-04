# T-41: handoff независимого SPEC-03

Дата: 2026-10-12. Входы: requirements r16 / acceptance_criteria r17 / constraints r16.
Handoff исполнен: независимый SPEC-002 завершён с verdict «ГОТОВО К ПЛАНИРОВАНИЮ ПО ПРОВЕРЕННОЙ
ПОСТАНОВКЕ», новых findings по AC r17 delta нет. Следующий gate по task_flow §4 — approval пользователя
на переход к этапу 04; до него планирование не начинать.

Рабочий checkout: `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/cd08/finam-downloader`,
HEAD `85073471ba65bb34f23560e9dcc6419e87cd9048` (локальный `master`). Старый worktree `69b7`
удалён после переноса; архив его незакоммиченного WIP находится в `/private/tmp/finam-69b7-preserved`.

## Контекст и принятые решения

- DEC-41-011: минимальный periodic/event catch-up T-41; source progress отдельно T-82, не blocker T-41.
- DEC-41-012: общее account epoch; заменяются Order/Trade/Account, новый Account ack обязателен.
- DEC-41-013: late Trade raw-only с исходным provenance; business apply только актуальным permit.
- Account max_age=24ч, успешно обработанный текущий dedup обновляет freshness без persistence.
- Periodic=30м ±60с, pass deadline=30с, максимум 15 реальных broker RPC attempts, включая retries.
- Raw intake/DB timeout/Finish принадлежат T-53; T-41 сохраняет bounded transport handoff/lifecycle.
- Клиентские RPC и stream metrics: REQ-OBS-009…012. Existing metric compatibility сохраняется.
- GetOrders/Trades: вся доступная выдача, merge с durable local facts; исчезновение resolved истории
  не ошибка. Отсутствие pending order, в том числе GetOrder NotFound, не terminal evidence.

## Конкретный API/evidence

В main vendor GetOrders принимает только account_id; response orders без cursor/has_more.
AccountsService.Trades принимает account_id/interval/limit; response trades без pagination metadata.
E41-API-20261012-01 в proposal_review.md: пользователь проверил explicit 2026-10-01…2026-10-12 и
limit=1000, 65 уникальных trades, account/interval соответствуют, descending timestamps в этом sample.
Результат не доказывает server maximum, omission semantics, retention или universal completeness.
Проверка nil/0 необязательна для подтверждённого explicit режима. Live broker агентом не вызывался.

## Что reviewer должен проверить особенно внимательно

1. Trades interval принят: end=фактический старт pass, start=end−168ч; retry stable, следующий
   pass пересчитывает. GetOrders без дат. Не возвращаться к вопросу выбора начала или nil/0.
2. Domain gap отсутствующих pending orders передан пользователем в T-51 R2/R3 (P1 сохранён).
   Не требовать его исправления как реализации T-41: проверить consumption existing source verdict
   success/incomplete/error/stale и отсутствие нового blocker edge. Риск legacy predicate отмечен явно.
3. T-53 интегрирована в main HEAD 019c5d4. Raw-only API есть: Gateway.IntakeLive с captured SourcePass;
   SendTrade дополнительно вызывает ApplyStored и не подходит stale callback. Для overlapping handles
   завершать исходный PassScope.Finish, не OnLiveSessionEnd→FinishCurrent чужого handle.
4. Budget 30с включает apply: нельзя обещать rollback/мгновенный drain при unknown commit.
   RPC metrics/budget должны учитывать hidden retries; 15-й запрос допустим, 16-й — нет.
5. Метрики current ack vs ingress/dedup/pre-persist gauges, bounded cardinality, stream lifecycle,
   один slow handle не скрывается активным, shutdown не дублирует terminal counters.
6. REQ/AC/CON исторические r12 notes явно исторические. Нормы r16/REQ-REC-015 имеют приоритет;
   не восстанавливать календарное coverage требование или обязательную гипотетическую пагинацию.
7. Для текущей delta проверить устранение T41-R21: AC-SEC-003 разрешает только scoped raw persistence
   валидного account Trade по AC-COMP-011/013; freshness/gate/business effects остаются zero, mismatch
   account не получает raw attribution. AC r17 — единственный изменённый нормативный файл.
8. Code baseline SPEC-001 был b6cecce/main f087a4c; текущий HEAD 8507347 содержит дополнительные
   изменения T-53 raw intake/store, order stream, position recovery и DI. Повторно проверь только
   затронутые пути и свежесть evidence; не приписывай статическому обзору runtime PASS.
9. Review всех существенных дельт r5…r14: R03 effect fencing/drain, R11 price ack/unknown outcome,
   R17…R20. Не ограничиваться только последними API-абзацами. Проверить оба направления traceability.

## Worktrees и связанные документы

Master checkout: `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader`.
Session1/T-53: `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/e276/finam-downloader`.
Session2/T-62: `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/689f/finam-downloader`.
Main T-53 COMPLETE и committed в 019c5d4; новый проход проверил код, tests не повторял.
T-62: `spec/backlog/t-62. instrument-risk-specification/`; перечитать свежий status перед review.
Задачные артефакты T-41 и связанные T-36/T-50/T-51/T-53/T-82 уже перенесены в текущий checkout.
Не удалять и не переименовывать их в рамках независимой проверки.

## Проверки и границы

Baseline авторского завершающего прохода: `/private/tmp/t41-handoff-_jfg49lb`.
Ранее выполнены document-only checks, source review и разрешённая read-only диагностика Account
частоты; это не runtime PASS и не независимый SPEC-03. Новому контексту нужен собственный апрув на БД;
для SPEC-03 БД/live broker не требуются. Не читать запрещённые .env/.idea/credential paths.
Результат записан в `verification.md` как SPEC-002. Повторный review нужен при изменении входов или
новых findings. Тесты, БД и live broker для спецификационного verdict не запускались и не требовались.
