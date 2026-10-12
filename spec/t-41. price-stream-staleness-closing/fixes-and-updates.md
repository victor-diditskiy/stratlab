# Исправления и обновления: T-41

## Цикл 2026-10-10 — приведение к модели доменных контрактов (редакционно-привязочный)

Тип: редакционные привязки и обновление evidence. Нормативный смысл ревизии 4 не изменён; ревизия
requirements/AC/constraints НЕ повышалась. По правилу refactor-task-spec повторная независимая проверка
затронутых пунктов ограничивается сверкой ссылок; прежнее evidence сохранено с указанием границ
актуальности. Повторная независимая проверка нормативных пунктов не требуется.

### 1. Замена дублей RECON-норм ссылками

- `requirements.md` REQ-CONC-005: нормативный пересказ singleflight заменён ссылкой на RECON-REQ-006/
  RECON-AC-006 (`spec/contracts/account-reconciliation/r01.md`); task-local дельта — trigger только через
  coordinator T-50.
- `requirements.md` REQ-DATA-005: generation lock/apply ack/Fresh заменены ссылкой на RECON-REQ-005/
  RECON-AC-005; task-local дельта — stale до live frame apply ack текущего generation, unary `GetAccount`
  не является catch-up source (DEC-010); production publisher остаётся в REQ-REC-010 (не тронут).
- `requirements.md` REQ-REC-005: bounded retry failed source заменён ссылкой на RECON-REQ-006/
  RECON-AC-006; task-local дельта — повтор только через coordinator, Account frame не заменяется unary read.
- `acceptance_criteria.md` AC-CONC-005: singleflight-поведение заменено ссылкой на RECON-AC-006;
  task-local проверка — отсутствие обхода coordinator.
- `acceptance_criteria.md` AC-DATA-006: generation lock/Fresh-семантика заменены ссылкой на RECON-AC-005;
  task-local проверка — reason после смены generation и отказ от unary `GetAccount`.
- Матрица покрытия (раздел 2 AC), трассировки §20 requirements и §19 constraints не изменялись: ID
  REQ/AC сохранены, ссылки теперь ведут к контракту через текст пунктов.

### 2. Зафиксированы пересечения с действующими кандидатами контрактов

- `requirements.md`, раздел 12: добавлен подраздел «Требуемые ревизии доменных контрактов» — дельта T-41
  отменяет/сужает TRANSPORT-REQ-001 (generic auth retry для mutating RPC) и ORDERS-REQ-001/L-001
  (`PlaceRetry` как поведение-дефект); оформлено как требование будущих ревизий (SPEC-03 pending),
  не как сделанное.
- `constraints.md`, раздел 1: в базис добавлены строки для
  `spec/contracts/broker-transport/r01.md`, `spec/contracts/order-management/r01.md` и
  `spec/contracts/account-reconciliation/r01.md` (потребление ссылками).

### 3. Открытые решения о владельцах

- `requirements.md` §22 и `constraints.md` §22: добавлены открытые пункты — владелец session checker
  (ADR-006) не назначен картой доменов (кандидаты: `reference-data`, `robot-lifecycle`); владелец пакета
  TradingGate (ADR-005) не определён (частичное пересечение с `risk-admission`). Решения требуются
  до/в SPEC-03; ответ не изобретался.

### 4. Обновление устаревшего baseline (evidence, не нормы)

- EVD-015: устаревшее заявление «`finam_positions`/`store.FinamPosition` не содержат `account_id`»
  заменено фактом частичной реализации пререквизита T-63 в рабочем дереве (`positionColumns` с
  `account_id`, `GetHeldPositionsByAccount` по `account_id`, вызовы из trade recovery/shared paths);
  PASS не заявлен; consumed revision — t-63 constraints r10 «ГОТОВО К ВЕРИФИКАЦИИ» (сверено чтением
  файла). Граница актуальности: срез рабочего дерева, не HEAD.
- EVD-014: дополнен фактом существования `ReconcileFromTradesForCatchUp` без `sync.Once` (coordinator-путь
  T-50, CODE_ONLY, соответствует RECON-REQ-006).
- AC-HAPPY-008 и AC-COMP-010: consumed revision T-63 зафиксирована как r10 (не r3).
- constraints §20 (строка Account-scoped persisted inventory) и §22 (BLOCKER-001): синхронизированы
  с EVD-015/EVD-014.
- Трассировка §20 requirements (строка BLOCKER-001/EVD-015/DEC-009): статус «downstream AC/constraints
  revision 1 stale» заменён актуальным состоянием потребления r10.

### 5. Исправление битых ссылок

- `requirements.md` EVD-015: путь `spec/t-63. account-identity-scoping/...` →
  `spec/backlog/t-63. account-identity-scoping/...`.
- `constraints.md`, раздел 1: тот же путь исправлен; «revision 3» → фактическая ревизия 10 («ГОТОВО К
  ВЕРИФИКАЦИИ»), сверено чтением `spec/backlog/t-63. account-identity-scoping/constraints.md`.
- Остальные ссылки (t-48/t-49/t-50/t-73/t-69) проверены просмотром и оставлены без изменений.

### Границы актуальности

- Все обновления evidence п.4 описывают рабочее дерево на 2026-10-10; после коммита WIP T-63 или его
  отката строки EVD-014/EVD-015 требуют пересверки.
- `integration-contract-t50.md` не изменялся: противоречий с внесёнными правками нет (REQ-REC-010/
  AC-REC-011/CON-OWN-006 остаются draft до SPEC-03).
- Новые артефакты: [status.md](status.md) создан; `plan.yaml` и `verification.md` сознательно не созданы —
  появляются после независимого SPEC-03.
