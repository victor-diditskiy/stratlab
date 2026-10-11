# Domain skill: Хранение данных (store)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [identity/r01](../../../spec/contracts/identity/r01.md), [trade-accounting/r01](../../../spec/contracts/trade-accounting/r01.md), [account-reconciliation/r01](../../../spec/contracts/account-reconciliation/r01.md), [offline-trading/r01](../../../spec/contracts/offline-trading/r01.md), [report-metrics/r01](../../../spec/contracts/report-metrics/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-10-12 (t-62: instrument metadata)._

## Суть домена
PostgreSQL: цены, momentum-данные и persistent identity/история торгового робота.

## Ключевые сущности

### Price1m (сырые цены)
- `Ticker` (string): тикер
- `Datetime` (time.Time): время
- `Open, Close, High, Low` (float64): цены
- `Vol` (int64): объём
- `Liquidity` (float64): ликвидность

### PriceCandle (свечи)
- `Timeframe` (Timeframe): 1m, 1h, 1d
- `Ticker`, `Datetime`, `Date`, `Open`, `High`, `Low`, `Close`, `Vol`, `Liquidity`

### MomentumKoefs
- `Ticker`, `Date`
- `SMA5to50, SMA10to100, SMA20to200` (float64): коэффициенты SMA
- `KoefSma5ToSma20` (float64)

### MomentumPrice
- Множественные периоды: 7d, 14d, 30d, 90d, 180d
- Поля: OpeningDate, OpenPrice, ClosePrice, Profit

### Securities
- `ID`, `TradeCode`, `ISIN`, `FullName`, и др.
- Nullable NUMERIC `step_price`, точное чтение и порядок schema/data rollout:
  [instrument metadata](../../../docs/robot/instrument-spec.md). Поконтрактное заполнение
  использует отдельные транзакции; запуск общей транзакции вокруг файла меняет гарантию возобновления.

## Жизненный цикл
Ценовые данные добавляются один раз; запросы фильтруются по ticker, дате, timeframe.
Торговые сущности имеют guarded updates; их account/owner и исходная broker history неизменны.

## Метрики отчётов (t-67)
- SQL `profit_rel` у execution — историческое имя для canonical `profit_fraction`; API/UI работают с долями.
- NULL и 0 различны. Чтение метрики разрешается только при canonical provenance; raw legacy numeric
  без evidence не становится canonical и не используется как fallback.
- Execution context/provenance и report projections сохраняются совместно с публикацией; неизвестные
  значения не backfill-ятся нулями.
- Legacy normalization идёт bounded transactional batches через `report.LegacyNormalizer`; restart
  продолжает committed cursor, повтор batch идемпотентен. API/read path normalizer не запускает.
- Контракт полей и rollout/DOWN guard: [report metrics](../../../docs/trading_system/report-metrics-contract.md),
  [runbook](../../../docs/trading_system/report-metrics-rollout.md).

## Identity и replay торгового робота (t-63)
- Store API получает account явно; пустой account не означает «все счета». Scope проверяется и по UUID,
  включая list/count/write/lease/sweep; label или предварительное чтение не заменяет SQL guard.
- Ключ робота — `(account_id, name)`, UUID остаётся ключом истории. `account_id:name` — только display.
  `CountByAccount` считает все статусы. Account/owner защищены constraints/FK/triggers и parent checks.
- `finam_order_identities` хранит canonical UUID и раздельные aliases O (`OrderId`) / E (`ExecId`).
  Уникальность O и E — отдельно внутри account; trade dedup — `(account_id, trade_id)` без даты.
  E-only не превращается в O; равенство строк разных типов не доказывает общую identity.
- Lookup read-only. Durable evidence/materialization выполняются атомарно под отсортированными
  advisory locks по identity; CAS/concurrent conflict не считается успехом и не сливает историю.
- `OrderRef` передаёт account, UUID и typed aliases; `KnownOrder` добавляет сохранённый payload.
  Раннее evidence может создать identity без фиктивного order payload; UUID сохраняется при materialization.
- Trade outcomes: inserted / compatible replay / legacy replay. Агрегаты применяются только при inserted.
  Replay сравнивает существенные поля, decimal по значению (1.0 = 1.00), без `CreatedAt`;
  content conflict сохраняет первый факт и не уходит в infrastructure retry.
- Orphan/source history сохраняется. Unknown legacy остаётся unresolved; runtime не угадывает alias
  по comment/форме/одному кандидату и не снимает immutable marker. Repair API в t-63 нет.
- Обе миграции t-63 — одно maintenance-окно без old/new writers. D3 down отказывает до изменений;
  после новых facts нужен forward-fix. Backup/restore и gate — в runbook ниже.

Контракты и процедуры: [broker identity](../../../docs/robot/broker-id-contract.md),
[rollout](../../../docs/robot/account-identity-rollout.md). Код: `account_scope.go`,
`order_identity_store.go`, `robot_store.go`, `finam_trade.go` в `internal/store/`.

## Интерфейсы
Repository-методы на структуре Store:
```go
func (s *Store) GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error)
func (s *Store) GetDailyPricesForTicker(ctx context.Context, ticker string) ([]*Price1m, error)
func (s *Store) SaveMomentumPrices(ctx context.Context, momentumPrices []*MomentumPrice) error
```

## Где живёт код
- Сущности: internal/store/struct.go, store.go
- Repository: internal/store/*.go
- Тесты: internal/store/price_candle_store_test.go

## Грабли
- Bulk insert с динамическим количеством параметров — считать правильно ($1, $2...)
- Удалять в правильном порядке (child → parent) из-за FK
