# Store — слой хранения и сверка DB ↔ брокер

PostgreSQL-хранение состояния робота: роботы, run'ы, ордера, позиции. Конкретизирует полюс «факт» модели «желаемое ↔ факт». Задача t-35 (сверка DB↔broker).

## 1. Таблицы

| Таблица | Сущность | Кто пишет | Кто читает |
|---|---|---|---|
| `robots` | роботы + желаемый `status` | [RobotService](robot-service.md) | Supervisor, bootstrap |
| `robot_runs` | запуски + heartbeat + владелец (lease) | [RunManager](run-manager.md) | Supervisor, lease/take-over |
| `finam_orders` | размещённые заявки + метки `robotID:positionID:side` + статус | [Executor](executor.md) | restore, [OrderManagement](order-management.md) |
| `finam_positions` | позиции (статусы `draft→…→closed/failed`) + агрегаты метрик (`size`, `signal_entry/exit_price`, `entry_fill_price`, `exit_fill_price`, `profit`, `slippage_entry/exit`) | [PositionBook](position-book.md) (статусы), Трейд-лента `ApplyTrade` (метрики) | restore, сверка, пересчёт |
| `finam_trades` | исполнения — append-only, единый автор агрегирующих метрик: `trade_id` UNIQUE (idempotency-ключ, `ON CONFLICT DO NOTHING`), `order_id` (атрибуция), `comment` (метка `robotID:positionID:side`), `price` (float, R4.1), `size` (`NUMERIC`, decimal, дробный, магнитуда; направление — `side`), `side` (только хранение), `symbol`, `transact_at`, атрибуция `position_id NOT NULL` (индекс), `robot_id/run_id`. **Без FK на позицию** — позиция может быть удалена, лента остаётся источником истины исполнений | Трейд-лента `ApplyTrade` (`position/trade_apply.go`) | пересчёт агрегатов (`recalcPosition`/`computeTradeLens`), восстановление `ReconcileFromTrades` |

## 2. Принципы персиста

- **Persist до side-эффекта**: статус позиции/заявки пишется в БД *до* отправки заявки на брокер (иначе краш между эффектом и записью теряет состояние).
- **Идемпотентные restore**: повторное применение восстановления безопасно.
- **Статусы монотонны**, применяются без опоры на клиентскую дату.
- **Единый автор метрик — трейд-лента**: `profit`/цены исполнения/`slippage` в `finam_positions` пишет только
  `ApplyTrade` (`finam_trades`); статус-лента (`ClosePosition`) метрик не пишет; `close_price`/`pnl` сохраняются
  (не удаляются в t-34, обратная совместимость читателей).

## 3. Сверка DB ↔ брокер (t-35)

Периодическая сверка сводит `finam_orders`/`finam_positions` с фактом у брокера (GetOrders/позиции счёта):

- Расхождение → переходы позиции к `failed` (`restorePhantomOpen`), откат «зависших» draft, восстановление pending.
- Детали статус-переходов — в [position-book.md](position-book.md#2-статус-автомат-позиции).

## 4. Связанные

- [position-book.md](position-book.md), [order-management.md](order-management.md), [executor.md](executor.md), [run-manager.md](run-manager.md), [robot-service.md](robot-service.md).
- `finam_trades` и пересчёт агрегатов — трейд-лента (t-34), см. [order-management.md](order-management.md#6-трейд-лента-только-исполнения-t-34).
- Задачи: t-35, t-34 (трейд-лента), t-40.
