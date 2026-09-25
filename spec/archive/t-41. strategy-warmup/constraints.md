# Ограничения: WarmUp — прогрев стейта стратегии при старте (t-41)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Домен → .claude/skills/domain/trading-strategy.md (стратегия/движок; интерфейс `engine.Strategy`, дисциплина «свежий снапшот», селективность к внутреннему стейту)

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/trading_robot/engine/strategy.go` — добавить `WarmUp(ctx, history *PriceHistory, now time.Time) error` в интерфейс `Strategy` → AC-HAPPY.3
- ОБЯЗАН: `internal/trading_robot/engine/engine.go` — (а) горизонт `getHistory`: `to := tm` вместо `tm.Add(-3h)`; (б) порядок `getHistory → GetTime → WarmUp` перед циклом решений; вызов `WarmUp` не фатален → AC-HAPPY.1/3, AC-ERR.1/2, AC-EDGE.4/5
- ОБЯЗАН: `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` — реализовать `WarmUp` (фильтр дня по дате `now`, security, окна SMA + `startWindowIdx/endWindowIdx`, koef/частичный прогрев) → AC-HAPPY.1/2/4, AC-EDGE.1/2/3/6/7
- ОБЯЗАН: `internal/trading_robot/engine/engine_test.go`, `internal/trading_robot/supervisor/strategy_factory_test.go` — no-op `WarmUp` в тестовых `fakeStrategy` + интеграционные тесты движка → AC-HAPPY.1-4, AC-EDGE.4/5, AC-ERR.1/2
- ОБЯЗАН: `internal/trading_robot/strategies/futures/universal_classic/universal_classic_test.go` — `TestWarmUp` (все ветки) → AC-HAPPY.1/2/4, AC-EDGE.1/2/3/6/7
- НЕ ДОЛЖЕН: менять провайдер цен (`internal/price/provider/`) — меняется только вызов `getHistory` (горизонт — параметр вызова, не контракт провайдера) → AC-EDGE.4/5
- НЕ ДОЛЖЕН: трогать `HandleCandle`, `cachedCandle`-ветку и `strategy_snapshots`/store-слой → AC-HAPPY.4, границы требований 6

### Компоненты
- ОБЯЗАН: `WarmUp(ctx context.Context, history *PriceHistory, now time.Time) error` — сигнатура с брокерским временем; `position` не добавлять → AC-HAPPY.3, треб.1
- ОБЯЗАН: `securities` — обязательная зависимость: `NewFuturesUniversalClassic` проверяет `securities != nil` и при nil возвращает ошибку сборки (сигнатура — `(*FuturesUniversalClassic, error)`); ветка fail-open nil-стора из `setSecurityBy`/WarmUp удаляется (упрощение) → AC-EDGE.3, Уточнения
- ОБЯЗАН: в `WarmUp` фильтр по дате: целевой день = дата последней свечи; `!= дата(now)` → `return nil`; дальше работать только со свечами этого дня → AC-EDGE.1/7, AC-HAPPY.1/2
- ОБЯЗАН: частичный прогрев — при отсутствии `EndWindow` ставить `startWindowSMA(+idx)`, `koef=nil` → AC-HAPPY.2
- ОБЯЗАН: заполнять `startWindowIdx`/`endWindowIdx` из истории вместе со SMA → AC-HAPPY.1/2, треб.4.4/4.5
- ОБЯЗАН: вызов WarmUp один раз за `Run`, до первого live-решения; движок создаёт свежую стратегию на каждый `Run` (`runner.go:230`) — переиспользование объектов не требуется → AC-HAPPY.3, AC-EDGE.6
- ОБЯЗАН: нормализация дат при фильтре дня — `day` и `дата(now)` сравнивать как `UTC().Truncate(24*time.Hour)`
  (TZ-защита у ночной сессии) → AC-EDGE.1/7, треб.4.2
- ОБЯЗАН: в `getHistory` дефенс на возможный кламп `to=now` — при старте посреди дня, если последняя свеча
  истории старее `now-3h`, логировать `Warn` (не ошибка) → AC-EDGE.9, треб.9

### Тестирование
- ОБЯЗАН: `go test ./internal/trading_robot/...` зелёным (юнит на фейках, без БД) → все AC
- ОБЯЗАН: `go test -race ./internal/trading_robot/engine/...` — без гонок (WarmUp в горутине run до чтения `e.prices`) → AC-HAPPY.3
- ОБЯЗАН: интеграционные через фейк `LatestCandlesProvider` с горизонтом `to≈now` (не хардкодить connstring, реальная БД не нужна) → AC-HAPPY.1/3, AC-EDGE.4/5, AC-ERR.1/2
- ОБЯЗАН: unit-тест конструктора `NewFuturesUniversalClassic`: `securities == nil` → ошибка сборки; существующие вызовы с `nil`-securities в `universal_classic_test.go` (helper:91 и 564/585/602) перевести на benign-фейк-стор → AC-EDGE.3

## Область изменений
- Создать: нет новых файлов (тесты добавляются в существующие `*_test.go`)
- Изменить: `internal/trading_robot/engine/strategy.go`, `internal/trading_robot/engine/engine.go`,
  `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go`,
  `internal/trading_robot/engine/engine_test.go`, `internal/trading_robot/supervisor/strategy_factory_test.go`,
  `internal/trading_robot/strategies/futures/universal_classic/universal_classic_test.go`,
  `internal/trading_robot/supervisor/runner_wiring.go`,
  `cmd/strategy_comparison_tests/futures_simple/main.go` — оба ТОЛЬКО адаптация под новую сигнатуру
  `NewFuturesUniversalClassic(...) (*…, error)` (nil-check securities); логика не меняется.
- Не трогать: `internal/price/provider/*` — горизонт — параметр `getHistory`, не контракт провайдера;
  `internal/store/*` (strategy_snapshots/заявки/позиции) — персистентный слой вне скоупа;
  `internal/trading_robot/position/*`, `internal/trading_robot/executor/*` — не связаны с прогревом.
