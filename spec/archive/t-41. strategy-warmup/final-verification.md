# Финальная верификация: WarmUp — прогрев стейта стратегии при старте (t-41)
Статус: ГОТОВО (реализация соответствует спецификации)

## Утверждения по требованиям (requirements.md)
- Треб. 1 (интерфейс): `engine.Strategy` дополнен `WarmUp(ctx, history *PriceHistory, now time.Time) error`
  (`engine/strategy.go`); `HandleCandle` не менялся; `position` в сигнатуру не добавлен. ✅
- Треб. 2 (вызов в движке): `engine.run` вызывает `strategy.WarmUp(ctx, priceHistory, brokerTime)` один раз
  после `getHistory`+`GetTime`, до цикла решений, при `priceHistory != nil && !brokerTime.IsZero()`; ошибка —
  `Warn` («will recompute on live candles») и продолжение (нефатально). ✅
- Треб. 3 (горизонт): `getHistory` `to := tm` (было `tm.Add(-3h)`) + комментарий про не-возврат 1-2 мин. ✅
- Треб. 4 (WarmUp-правила): 4.1 nil/пустая → nil; 4.2 фильтр дня (UTC-Truncate) + work-только-день; 4.3 security
  по ticker (ошибку вернуть); 4.4/4.5 окна SMA+индексы; 4.6 koef при обеих ненулевых SMA, иначе partial. ✅
- Треб. 6 (не изменять): `HandleCandle`/cachedCandle-ветка/`strategy_snapshots`/store не тронуты. ✅
- Треб. 7 (фейки): no-op `WarmUp` в fakeStrategy (`engine_test.go`, `supervisor/strategy_factory_test.go`). ✅
- Треб. 8 (тесты): `TestWarmUp_*` (все ветки), регрессия HandleCandle, интеграция движка. ✅
- Треб. 9 (дефенс клампа): `getHistory` — `Warn`, если последняя свеча старее now-3h (AC-EDGE.9). ✅

## Уточнения/решения
- Секьюрити обязателен (верификация): `NewFuturesUniversalClassic` → `(*…, error)`, nil-check `securities`,
  `setSecurityBy` без fail-open ветки; call-сайты адаптированы (runner_wiring, cmd, тесты; helper `newUC`). ✅
- brokerTime (фильтр дня), частичный прогрев, край OpenDeal (задокументирован) — реализованы. ✅

## Критерии приёмки (acceptance_criteria.md)
- AC-HAPPY.1 — интеграция `TestEngineIntegration_PartialWarmupOpens` + unit `TestWarmUp_PartialStartOnly`. ✅
- AC-HAPPY.2 — `TestWarmUp_FullWindows` (koef предвычислен). ✅
- AC-HAPPY.3 — `TestEngine_Run_WarmUpCalledOnce` (спай: вызов, brokerTime, один раз). ✅
- AC-HAPPY.4 — регрессия HandleCandle зелёная (значения SMA консистентны на реальных конфигах). ✅
- AC-EDGE.1 — `TestWarmUp_OtherDaySkips` + `TestEngineIntegration_*` (утро). ✅
- AC-EDGE.2 — `TestWarmUp_EmptyHistory`. ✅
- AC-EDGE.3 — `TestNewFuturesUniversalClassic_NilSecurities` + security-тесты (0/1/multiple). ✅
- AC-EDGE.4 — `TestEngine_Run_DedupeHistoryToNow`. ✅
- AC-EDGE.5 — `TestEngineIntegration_OpenDealInHistorySkipped`. ✅
- AC-EDGE.6 — `TestWarmUp_Idempotent`. ✅
- AC-EDGE.7 — `TestWarmUp_MixedDays`. ✅
- AC-EDGE.8 — `TestWarmUp_DeadZone`. ✅
- AC-EDGE.9 — `TestEngine_Run_ClampWarnStillProcesses`. ✅
- AC-ERR.1 — `TestEngine_Run_WarmUpErrorNotFatal`. ✅
- AC-ERR.2 — `TestEngine_Run_WarmUpSkippedOnZeroBrokerTime`. ✅

## Ограничения (constraints.md)
- Не менялись провайдер цен, store (snapshots/заявки/позиции), position/executor, HandleCandle. ✅
- Горизонт — параметр вызова `getHistory` (контракт провайдера не тронут). ✅
- `-race` на scope-пакетах (engine/strategies/supervisor) — без гонок. ✅
- Тесты на фейках без реальной БД; интеграция через фейк `LatestCandlesProvider` to≈now. ✅

## Итог
Сборка `go build` скапа, `go vet` и `go test -race` зелёные для затронутых пакетов; `cmd/strategy_comparison_tests/
futures_simple` собирается. Полный `go test -race ./internal/trading_robot/...` падает только в `position` и
`risk_management` — ПРЕДСУЩЕСТВУЮЩИЕ ошибки незакоммиченного рабочего дерева (ResetSize), вне зоны t-41
(мои правки их не затрагивают). Шаг 7 (fixes-and-updates) не выполнялся — файла fixes-and-updates.md нет.
