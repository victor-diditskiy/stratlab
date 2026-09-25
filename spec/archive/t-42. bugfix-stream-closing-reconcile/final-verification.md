# Финальная верификация — t-42. bugfix-stream-closing-reconcile
Статус: **ГОТОВО** (все 3 фазы реализованы и проверены)

Файлы исходного кода, затронутые в задаче, прочитаны; изменения сверены с proposal.md,
requirements.md, acceptance_criteria.md, constraints.md.

---

## Баг №2 — атрибуция по двум ключам OrderId/ExecId

### Сверка с требованиями (треб. 1–6)
| Треб. | Суть | Статус |
|---|---|---|
| 1 | колонка `exec_id` + поле `FinamOrder.ExecID` | ✅ миграция + домен (task-1.1) |
| 2 | persistOrder пишет непустой order_id + exec_id | ✅ executor.persistOrder (task-1.4) |
| 3 | stream + GetOrders кладут оба id (единый инпут) | ✅ convertOrderState + brokerOrderToEvent + DTO BrokerOrder.ExecID (task-1.3) |
| 4 | поиск и write-through по обоим id; сбой write-through → ошибка | ✅ orderDualKeyWhere в GetOrderByID/UpdateOrderFilledQuantity; ошибка не подавляется (task-1.2) |
| 5 | дописывание связки (отсутствующее второе id) | ✅ confirm в GetOrderByID (empty-or-null) (task-1.2) |
| 6 | исторические записи не бэкфилятся (догон по position_id) | ✅ миграция только ALTER ADD COLUMN, backfill нет (task-1.1) |

### Acceptance (баг №2)
- AC-HAPPY.1 (матч по ExecId) ✅ — `TestOrderStore_GetOrderByID_MatchesEitherID`
- AC-HAPPY.2 (persist двух ключей, UNIQUE цел) ✅ — `TestOrderStore_CreateOrder_StoresBothIDs`, `TestExecutor_PersistWritesExecIDWithBothIDs`
- AC-HAPPY.3 (дописывание связки) ✅ — `TestOrderStore_GetOrderByID_MatchesEitherID`
- AC-HAPPY.4 (write-through по любому ключу, монотонно) ✅ — `TestOrderStore_GetOrderByID_MatchesEitherID` + `TestOrderStore_UpdateOrderFilledQuantity_MonotoneAndIdempotent`
- AC-ERR.2 (сбой write-through → ошибка) ✅ — ошибка пробрасывается из UpdateOrderFilledQuantity
- AC-ERR.3 (идемпотентность CreateOrder) ✅ — `TestOrderStore_CreateOrder_StoresBothIDs` (повтор → ok=false)
- AC-EDGE.1 (оба ключа пусты → неатрибутируемо) ✅ — guard в orderDualKeyWhere/GetOrderByID
- AC-EDGE.2 (историческая без exec_id, без backfill) ✅ — `TestOrderStore_CreateOrder_EmptyExecID`

## Баг №3 — сегмент по валидной метке
### Сверка с требованиями (треб. 7–9)
| Треб. | Суть | Статус |
|---|---|---|
| 7 | !known-сегмент → GetPositionByID → Segment(robotID) + применить | ✅ ApplyOrderState (task-2.1) |
| 8 | чужой/отсутствующий → прежний ignored, сегмент не плодится | ✅ сохранено (AC-EDGE-STREAM.1) |
| 9 | сбой чтения позиции → ошибка (не ignore) | ✅ возврат ошибки |

### Acceptance (баг №3)
- AC-HAPPY.5 (создание сегмента по валидной метке) ✅ — `TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition`
- AC-HAPPY.6 (фасад переиспользует сегмент, не задваивая) ✅ — `TestApplyOrderState_RaceSegmentPrecreatedByFacade`
- AC-EDGE.3 (чужой/отсутствующий → ignored) ✅ — `_IgnoredForMissingPosition`, `_IgnoredForForeignRobot`
- AC-ERR.1 (сбой чтения позиции → ошибка) ✅ — `_UnknownRobotGetByIDFailure`

## Баг №4 — reconcile-спам
### Сверка с требованиями (треб. 10–12)
| Треб. | Суть | Статус |
|---|---|---|
| 10 | info-подтверждение только при изменении status/filled | ✅ restoreKeptHeld через confirmChanged + fillBreakdown (task-3.1) |
| 11 | defaultConvergeInterval = 1 мин | ✅ runner.go (task-3.2) |
| 12 | детерминированный пер-роботный стартовый джиттер | ✅ convergeStartJitter (fnv32а, НЕ от time.Now()) (task-3.2) |

### Acceptance (баг №4)
- AC-EDGE.4 (изменение только filled → info) ✅ — `TestRestoreKeptHeld_InfoOnFilledChanged`
- AC-EDGE.5 (повтор без изменений → тихо) ✅ — `TestRestoreKeptHeld_InfoSuppressedOnRepeat`
- AC-HAPPY.7 (сверка 1 мин + джиттер) ✅ — `TestConverge_DefaultInterval`, `TestConverge_JitterOffsetsStart`

---

## Constraints-чеклист
- ✅ миграция экзec (goose), домен store, scan/insert
- ✅ согласованный dual-key-матч GetOrderByID и UpdateOrderFilledQuantity
- ✅ все продюсеры событий несут оба id (stream + GetOrders)
- ✅ Segment(robotID) идемпотентен (переиспользование фасадом)
- ✅ restoreKeptHeld info только при изменении; defaultConvergeInterval 1 мин + джиттер
- ✅ Не тронуты: position_store.go (closing→failed — t-43), engine/strategies, механика подтверждения филла

## Прогоны тестов
| Пакет | Результат |
|---|---|
| internal/store (OrderStore*) | ✅ PASS (включая новые dual-key, exec_id, MatchesEitherID) |
| internal/events | ✅ PASS |
| internal/trading_robot/order_stream | ✅ PASS (TestConvertOrderState_CarriesBothIDs) |
| internal/trading_robot/executor | ✅ PASS (PersistWritesExecIDWithBothIDs, SellSideAndExecIDFallback) |
| internal/trading_robot/supervisor | ✅ PASS (TestConverge_*) |
| internal/trading_robot/position (новые) | ✅ PASS (баги №2/3/4 unit-тесты) |
| internal/trading_robot/bench | ✅ build (signatures) |

Сборка `go build ./internal/store/... ./internal/trading_robot/... ./internal/events/... ./internal/di/...` — OK.

## Предсуществующие падения вне области t-42 (не вызваны правками)
- `internal/trading_robot/position: TestBook_RiskSizeInRequest` — из незакоммиченных правок book.go/risk-логики.
- `internal/store: TestExecutionStore_CreateExecutionWithLabels`, `TestAcquireRun_ExtremeLeaseUntil`,
  `TestRenewLeases_ExtendAndPartial`, `TestSweepExpiredLeases`, `TestAmIOwner` — из незакоммиченных правок
  execution_label_store_test.go / robot_run_store.go их тестов.

## Итог
Все 3 дефекта (баги №2, №3, №4) устранены, требования 1–12 выполнены, все AC-HAPPY/EDGE/ERR переходов t-42
покрыты тестами и зелёные. Этап 5 «Реализация» — завершён; финальная верификация — чистая (за вычетом
предсуществующих падений вне области).
