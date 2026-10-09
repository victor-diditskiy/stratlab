# Semantic review: ST-REFERENCE / MIG-004

Срез: B=`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Это статическое исследование исходников;
доменные тесты, рабочая БД, live broker и robot не запускались.

## Инвентаризация и путь потребителей

- Security catalog: SQL `securities` → `SecuritiesStore.GetSecurities/FindBy/GetAllTickers` → TUI,
  Finam/MOEX команды, momentum/dividend calculators, offline futures/backtests, account stream
  metadata reducer, live DI last-day gate и futures strategy/engine. Набор полей модели меньше набора
  колонок SQL; `price_step` и `last_day_of_appeal` nullable.
- Security price step: backtests/deal factory читают `PriceStep`; account stream metadata reducer
  требует конечное положительное значение для futures и принимает его как price metadata. Quantity
  step, lot, multiplier, board и currency моделью не предоставляются. T-62 остаётся backlog proposal.
- Symbol: `trade_code` используется как lookup key. `tools.GetTickerFromSymbol` извлекает часть до `@`
  только если формат `NONEMPTY@...`; account stream, DI и strategy содержат отдельные нормализаторы /
  парсеры. Единой canonicalization/board identity для всех путей не обнаружено.
- Expiry metadata: `LastDayOfAppeal` читают gluer, engine, universal strategy и DI last-day gate.
  Доступность даты nullable; действующий fail-open/close/open effect принадлежит position/live-strategy,
  а не справочнику. Документация называет торговый день MSK, найденные сравнения используют UTC date.
- Calendar: `price_candles.datetime` → SQL `DATE(datetime AT TIME ZONE 'Europe/Moscow') DISTINCT`
  по timeframe → Calculator, который передаёт `Timeframe1d`, сравнивает текущий `DatesMap`, добавляет
  только новые → `trading_dates(date,string_date)`. TUI exposes Calculate. `GetTradingDates` потребляют
  momentum TradingSystem и managed execution/report-context; их использование и значения NULL/empty
  принадлежат соответственно analytics/offline/report owners.
- Sessions: live strategy вызывает `AssetsService/Schedule(symbol)` отдельно от `trading_dates`.
  Это внешний динамический путь broker transport; календарная запись не подтверждает расписание.

## Источники и решения

| Обязанность/ожидание | Источники B/spec | Результат |
|---|---|---|
| Security exact filters и nullable projection | `internal/store/securities.go`; `migrations/20251018205208_securities.sql` | REFERENCE-REQ/AC-001; порядок без ORDER BY не обещан |
| Instrument metadata | `Security`, `price_step` migration, account-stream/backtest consumers; t-62 proposal R1/R2 | REFERENCE-REQ/AC-002; отсутствующие quantity/lot/currency сведения не выводятся |
| Expiry date consumers | `di/last_day_gate.go`, engine, `universal_classic.go`; `docs/robot/engine.md` §2b, `position-book.md` §5a | REFERENCE-REQ-002/CON; UTC-vs-MSK difference GAP-REFERENCE-003; runtime effect не проверен |
| Trading date derivation | `price_candle_store.go`, `trading_dates/calculator.go`, `trading_date_store.go`; T-4 requirements/AC/checkpoint phase-6 | REFERENCE-REQ/AC-003/004; type mismatch GAP-REFERENCE-001; empty legacy string_date GAP-REFERENCE-002 |
| Calendar consumers | `trading_system/momentum.go`, `trading_system/executor.go` | ссылка на market-analytics/offline/report; не смешивать дату с фактом сессии |

T-4 directory archived, но `task.md`, `status.md` и `final-verification.md` там отсутствуют; checkpoint
phase-6 и code on B подтверждают наличие продукта, но не используются как доказательство всех старых AC.
Устаревшие constraints указывают timeframe 1m, тогда как requirements/checkpoint и код используют 1d;
в кандидате зафиксирован фактический 1d путь. DB schema/data не прочитаны, migrations не применялись.

## Полнота и ограничения

Проверены все названные migration_flow ориентиры: securities, trading dates, symbol helper, t-4,
t-62, stores/callers, related docs и consumers. Поиск обращений `GetSecurities`, `FindBy`,
`GetTradingDates`, `GetUniqueDatesFromPriceCandles`, `PriceStep`, `LastDayOfAppeal` охватывал `internal/`
и `cmd/`; тесты использовались только для навигации, не как доказательство PASS. Историческая точность
данных securities и completeness `price_candles` не установлены. Все claims в r01 ограничены кодом B.
