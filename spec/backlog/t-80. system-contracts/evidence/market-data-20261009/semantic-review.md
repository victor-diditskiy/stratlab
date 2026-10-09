# Semantic review: ST-MARKET-DATA / MIG-005

Срез: B=`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Разбор статический. Тесты, DB, сеть,
runtime, broker и robot не запускались.

## Путь данных и обязанности

| Вход / обязанность | Источники и потребители | Результат |
|---|---|---|
| MOEX daily history | TUI PriceLoader → `MoexProvider` → exporter/parser/converter → дневные пакеты | MARKET-REQ/AC-001; deprecated aggregate path и progress path имеют разную глобальную сортировку/dedup |
| Finam Export alternatives | `cmd/finam`, collector/downloader/scanner/exporter | MARKET-REQ/AC-005; самостоятельные export/scanner пути не подменяют provider loader |
| Candle conversion, aggregation, persistence | provider → loader → saver → `price_candles` store/schema | MARKET-REQ/AC-002; completeness дня не проверяется, insert conflict игнорируется без обновления |
| Timeframe aggregation and numbering | `CalculateCandlesForTimeframe`, `CandleNumCalculator` → consumers | MARKET-REQ/AC-003; нумерация зависит от входного порядка и группировки ключей |
| Futures history/cache | Security selection/store → Gluer → `GluedPriceCachePool` → offline/scenario | MARKET-REQ/AC-004; GAP-001/002 отражают cursor и empty-range defects |
| Failure/cancellation | provider retry, async loader, shared saver channel | CON-MARKET-001; GAP-003/004 ограничивают error/cancellation propagation |
| Reference/calendar and realtime boundary | reference-data trading dates; broker-transport live price stream | Передача владельцам по обязанности; исторический row completeness не утверждается |

Проверены исходники provider/converter/exporter, loader, candle calculators, store/migration,
gluer/cache, Finam collector/exporters и callers в TUI, TradingSystem и scenarios. Исторические
T-1/T-2/T-3/T-5/T-8/T-12/T-17 использованы только как прежние ориентиры: отсутствие task/status/final
evidence не заменялось выводом о завершении задачи.

## Отбор норм и ограничения

REQ-001…005 фиксируют входные пути и фактические обязанности; AC-001…005 ограничивают вывод кодом B.
CON-MARKET-001 распределяет provider/loader/store/calculator/gluer и соседние обязанности. Существенные
дефекты записаны как GAP-MARKET-DATA-001…004. Их нельзя закрыть формулировкой кандидата: исправление
поведения не входит в документарную миграцию.

Отдельно проверены обе стороны покрытия: элементы инвентаризации сопоставлены с пунктами или
обоснованной передачей; каждый REQ/AC/CON имеет найденный кодовый путь/потребителя. Внешняя
доступность API, полнота исторических данных, DB state и timing-sensitive последствия не установлены.
