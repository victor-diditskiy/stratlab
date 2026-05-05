# Stage changelog: t-11 trading-system

## Статус этапов

| Этап | Статус | Дата |
|------|--------|------|
| 01-proposal | ✓ ГОТОВ | 2026-05-02 |
| 02-requirements | ✓ ГОТОВ | 2026-05-02 |
| 03-acceptance-criteria | ✓ ГОТОВ | 2026-05-02 |
| 02-architect-constraints | ✓ ГОТОВ | 2026-05-02 |
| 03-verification | ✓ ГОТОВ | 2026-05-02 |
| 04-task-list | ✓ ГОТОВ | 2026-05-02 |
| 05-task-execution | ✓ ГОТОВ | 2026-05-03 |
| 06-fixes-and-updates | ⏳ ОЖИДАЕТ | - |

## Прогресс выполнения задач

### Phase 1: Store — доработка Momentum
| Задача | Статус | Дата |
|--------|--------|------|
| task-1.1: MomentumRatio enum + Code→Ratio | ✓ ГОТОВ | 2026-05-02 |
| task-1.2: MomentumFilter | ✓ ГОТОВ | 2026-05-02 |
| task-1.3: GetBy() в MomentumStoreInterface | ✓ ГОТОВ | 2026-05-02 |
| task-1.4: Интеграционный тест GetBy | ✓ ГОТОВ | 2026-05-02 |
| task-1.5: Unit-тесты для MomentumFilter | ✓ ГОТОВ | 2026-05-02 |

### Phase 2: Trading System — исправление ядра
| Задача | Статус | Дата |
|--------|--------|------|
| task-2.1: RebalanceDays вместо RebalanceInterval | ✓ ГОТОВ | 2026-05-02 |
| task-2.2: MomentumTS — использовать интерфейсы | ✓ ГОТОВ | 2026-05-02 |
| task-2.3: DealFactory — PriceCandle вместо Price1m | ✓ ГОТОВ | 2026-05-02 |
| task-2.4: Unit-тесты для getRebalanceDates | ✓ ГОТОВ | 2026-05-02 |

### Phase 3: SimpleTS и Factory
| Задача | Статус | Дата |
|--------|--------|------|
| task-3.1: Реализовать SimpleTS | ✓ ГОТОВ | 2026-05-02 |
| task-3.2: Юнит-тесты для SimpleTS | ✓ ГОТОВ | 2026-05-02 |
| task-3.3: Factory.WithDeps() | ✓ ГОТОВ | 2026-05-02 |
| task-3.4: Юнит-тесты для Factory | ✓ ГОТОВ | 2026-05-02 |

### Phase 4: Конфигурация
| Задача | Статус | Дата |
|--------|--------|------|
| task-4.1: Создать директорию config/trading_systems/ | ✓ ГОТОВ | 2026-05-02 |
| task-4.2: config/trading_systems/momentum.yaml | ✓ ГОТОВ | 2026-05-02 |
| task-4.3: config/trading_systems/simple.yaml | ✓ ГОТОВ | 2026-05-02 |
| task-4.4: config/trading_systems.yaml | ✓ ГОТОВ | 2026-05-02 |

### Phase 5: Консоль — экраны TS
| Задача | Статус | Дата |
|--------|--------|------|
| task-5.1: Типы экранов в common/types.go | ✓ ГОТОВ | 2026-05-03 |
| task-5.2: Пункт меню Торговые системы | ✓ ГОТОВ | 2026-05-03 |
| task-5.3: Экран выбора ТС | ✓ ГОТОВ | 2026-05-03 |
| task-5.4: Экран подтверждения | ✓ ГОТОВ | 2026-05-03 |
| task-5.5: Экраны TS в Model | ✓ ГОТОВ | 2026-05-03 |
| task-5.6: Инициализация Factory в main.go | ✓ ГОТОВ | 2026-05-03 |
| task-5.7: Интеграционные тесты | ✓ ГОТОВ | 2026-05-03 |