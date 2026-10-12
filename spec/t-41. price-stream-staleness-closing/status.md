# Статус: Восстановление потоков и транспорта Finam (T-41)

Дата обновления: 2026-10-10.

## Baseline

- HEAD локального `master`: `b6cecce` («[docs][t-80. system-contracts][phase-22][checkpoint] зафиксировать
  интеграцию в master»).
- WIP-особенность рабочего дерева: ранняя schema/store/query часть T-63 частично реализована в коде вне
  коммитов — `positionColumns` с `account_id`, сканирование `AccountID`, `GetHeldPositionsByAccount` по
  `account_id` (статусы open/closing/opening) с вызовами из trade recovery/shared paths
  (`internal/store/position_store.go:109,112-133,405-425`), а также `ReconcileFromTradesForCatchUp`
  без `sync.Once` с account scope (`internal/trading_robot/position/trade_recovery.go:65-81`).
  Это учтено в EVD-014/EVD-015; PASS реализации T-63 не заявлен.
- Базовая миграция `migrations/20260826000003_create_finam_positions.sql` `account_id` не содержит;
  в дереве присутствует более поздняя WIP-миграция.

## Source snapshot

- Нормативные файлы задачи: task.md, proposal.md, proposal_review.md, requirements.md (r4),
  acceptance_criteria.md (r4), constraints.md (r4), integration-contract-t50.md.
- Потребляемые контракты: [карта доменов](../../contracts/README.md);
  [broker-transport r01](../../contracts/broker-transport/r01.md) (TRANSPORT-REQ-001/L-001/L-007/L-008);
  [account-reconciliation r01](../../contracts/account-reconciliation/r01.md)
  (RECON-REQ-005/006, RECON-AC-005/006, L-001/L-008);
  [order-management r01](../../contracts/order-management/r01.md) (ORDERS-REQ-001/L-001);
  [t-63 constraints r10](../../backlog/t-63.%20account-identity-scoping/constraints.md) — «ГОТОВО К ВЕРИФИКАЦИИ».
- Все контрактные редакции — кандидаты T-80, не опубликованы; применено переходное правило методики.

## Текущий этап

- Постановка согласована на ревизии 4 между requirements/acceptance_criteria/constraints.
- Приведена к модели доменных контрактов: дубли RECON-норм заменены ссылками на
  `spec/contracts/account-reconciliation/r01.md`; пересечения с broker-transport и order-management
  зафиксированы как требуемые будущие ревизии (requirements, раздел 12); ревизия r4 не повышалась.
- Дельта к контракту broker-transport (запрет generic retry для mutating RPC) и дельта order-management
  (удаление `PlaceRetry` из live-path) НЕ внесены в контрактные редакции; ожидают независимого SPEC-03.
- Дельта runtime publisher (`REQ-REC-010` / `AC-REC-011` / `CON-OWN-006`) остаётся draft до независимого
  SPEC-03 — см. [integration-contract-t50.md](integration-contract-t50.md).

## Решения

Зафиксированы в requirements, раздел 4: DEC-001…DEC-010 (D1/D2/D3, поглощение T-49, ранний coordinator
T-50, ownership T-48/T-50/T-69/T-73, prerequisite T-63, исключение unary `GetAccount` из catch-up).

## Evidence

- EVD-001…EVD-013 — без изменений; граница актуальности — исходный срез постановки (2026-10-01/05).
- EVD-014 — обновлён 2026-10-10: legacy `ReconcileFromTrades` остаётся `sync.Once`, но
  `ReconcileFromTradesForCatchUp` (coordinator-путь T-50) уже реализован в рабочем дереве (CODE_ONLY);
  PASS не заявлен.
- EVD-015 — обновлён 2026-10-10: прежнее утверждение «`finam_positions` не содержит `account_id`»
  устарело для рабочего дерева; пререквизит T-63 частично реализован, consumed revision — t-63
  constraints r10; PASS не заявлен. Граница актуальности: срез рабочего дерева, не HEAD.
- Остальные EVD и трассировка §20 синхронизированы с этими обновлениями.

## Открытые GAP

- RISK-001…RISK-005 (requirements, раздел 5) — действуют до своих событий (heartbeat/T-48/T-69/T-73/T-63).
- Владелец session checker (ADR-006) не назначен картой доменов; кандидаты — `reference-data` и
  `robot-lifecycle`. Решение требуется до/в SPEC-03.
- Владелец пакета TradingGate (ADR-005) не определён картой доменов; частичное пересечение с
  `risk-admission`. Решение требуется до/в SPEC-03.
- SPEC-03 pending: `REQ-REC-010` / `AC-REC-011` / `CON-OWN-006` (runtime publisher и T-50 wiring);
  требуемые ревизии TRANSPORT-REQ-001 и ORDERS-REQ-001/L-001 (requirements, раздел 12).
- Реализация T-63 не завершена: PASS не заявлен, T-63 constraints r10 «ГОТОВО К ВЕРИФИКАЦИИ».

## Следующий шаг

1. Независимый SPEC-03 по draft-дельте (runtime publisher, требуемые ревизии доменных контрактов,
   владельцы session checker/TradingGate).
2. Только после SPEC-03 — `plan.yaml` и `verification.md` по выбранному flow; до этого они сознательно
   не создаются.
3. Inventory-dependent work и финальная приёмка T-41 — после prerequisite evidence T-63.
