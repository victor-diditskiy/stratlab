# Финальная верификация задачи t-25 "multi-symbol-price-provider"

_Дата: 2026-09-04_
_Метод: сверка реализации (код + тесты) с 4 документами спецификации; go vet; go test -race._
_Статус: PASS. После верификации в Шаге 7 исправлен Finding-1 (Minor) — см. блок «Исправления (Шаг 7)»._

## Статус по документам

| Документ | Статус | Комментарий |
|---|---|---|
| proposal.md | РЕАЛИЗОВАНО | Целевой дизайн (symbolStream/subscriberQueue/ReconnectConfig/WithClock), изменения API, поведение reconnect, критерий готовности — воплощены в коде. Одно отклонение Minor (см. Finding-1). |
| requirements.md | РЕАЛИЗОВАНО | Требования 1–23: per-symbol структура, полная замена API, рутинг dispatchBar, per-symbol reconnect с отменяемым backoff, per-by-processQueue через контексты (без close), изоляция символов. |
| acceptance_criteria.md | ПОКРЫТО | 31 AC (HAPPY.1-12, EDGE.1-13, ERR.1-6) реализованы и протестированы; пакет зелёный под -race. AC-HAPPY.9 (весь пакет зелёный) — подтверждено. Два AC без отдельного теста (Info, Finding-2). |
| constraints.md | СОБЛЮДЕНО | Дисциплина блокировок (p.mu→s.mu, никогда s.mu→p.mu), жизненный цикл Stop (sq.cancel ДО stream.wg.Wait), очереди не закрываются, ReconnectConfig/WithClock, эскалация onLost параметром Run — выполнены. |
| plan.yaml | ВЫПОЛНЕН | 3 фазы закрыты (см. checkpoints). |
| verification.md | ГОТОВО К РЕАЛИЗАЦИИ | Находки ревью В1/В2/М1-М4 устранены в документации; реализация им соответствует. |
| checkpoint_phase-1.yaml | DONE — подтверждено | Структура, API, routing/reconnect, миграция тестов; IsRunning-race закрыт. |
| checkpoint_phase-2.yaml | DONE — подтверждено | 15 новых multi-symbol тестов, -race зелёный. |
| checkpoint_phase-3.yaml | DONE — подтверждено | Потребители (2 main.go) + FilteredTrendV1 переведены на новый API. |
| stage_changelog.md | СООТВЕТСТВУЕТ | Логика этапов и отклонений воспроизводится по фактам в коде. |

## Проверки (Шаг D)

- `go vet` по `internal/price/provider/...`, `internal/trading_system/strategies/filtered_trend_v1/...`,
  `cmd/trading_robot/...`, `cmd/trading_robot_deprecated/...`,
  `cmd/strategy_comparison_tests/filtered_trend_v1/...` — **чисто** (0 предупреждений).
- `go test -race -count=1 ./internal/price/provider/...` — **ok** (75s).
- `go test -race -count=3` по конкурентным multi-symbol/stop/dispatch/подписке тестам — **ok**, без гонок/паник.
- `go test -race` по strategy-пакету: **4 предсуществующих FAIL** подтверждены (детали ниже).
- `go build ./...` — **неполон** из-за неродственных WIP-пакетов (см. Finding-3); все пакеты, затронутые t-25, собираются OK.
- grep: `SetOnReconnectExhausted` — нигде; `.OnBar(`/`BarEvent` — только в untracked-WIP `internal/trengin/` и отдельном worktree `.claude/worktrees/session1/` (вне скоупа t-25).

## Находки

### Finding-1 (Minor): исчерпание reconnect не вызывает `s.cancel()` — отклонение от буквы спеки
- Где: `internal/price/provider/realtime_provider.go`, ветка исчерпания в `reconnect()` (`s.reconnectAttempts > s.cfg.MaxAttempts`).
- Спека (треб. 14, AC-ERR.4) требует: «`stream.cancel()` + `sq.cancel()` всех подписчиков A, стрим удалён из `streams`, помечен `stopped`».
- Факт: в коде вызываются `sq.cancel()` подписчиков, `removeStream`, `stopped = true`, `onLost()` — но **`s.cancel()` (отмена stream.ctx) НЕ вызывается**.
- Доказательство безвредности: исчерпание наступает ТОЛЬКО после закрытия канала текущего стрима (`case bar, ok := <-s.barChan: if !ok` → `reconnect()`), т.е. `runReader` уже выходит сам (`return false` → `wg.Done()`); `processQueue` завершаются через `sq.cancel()`; стрим отцепляется из `streams`, `IsRunning`→false, повторный `Subscribe`→ошибка. Утечки горутин нет (тест `TestProviderStopExhaustedSymbolNoLeak` под -race проходит). Вердикт: поведенчески корректно, но отклонение от дословной формулы спеки. Рекомендация: добавить `s.cancel()` в эту ветку для полного соответствия.

### Finding-2 (Info): AC-EDGE.5 и AC-ERR.2 не имеют выделенных тестов
- AC-EDGE.5 (пустой тикер из symbol → ошибка в `Run`): валидация присутствует (`if ticker == ""`), но достижима лишь через символ вида `@MIC`; отдельного теста нет.
- AC-ERR.2 (Subscribe на остановленный стрим): ветка `if s.stopped` в `Subscribe` не покрыта отдельным тестом (в обычном сценарии остановленный стрим уже удалён из `streams`, и срабатывает ветка AC-EDGE.1).
- Логика обоих путей в коде корректна; только тест-покрытие не выделено. Не влияет на вердикт.

### Finding-3 (Info): `go build ./...` неполон из-за неродственных WIP — не дефект t-25
- Не собираются только: `internal/trengin/...` (untracked WIP, ссылается на удалённый `provider.BarEvent` — устаревший дубль покуда вне скоупа t-25), `cmd/app/feature_importance/wlattner` (дрейф вызова `store.SaveFeatureImportance`, непрофильный), `cmd/app/trading_system/fund_index/` и `internal/trading_system/backtests/fund/` (untracked WIP).
- Все 5 пакетов, затронутых t-25 (provider, cmd/trading_robot, cmd/trading_robot_deprecated, cmd/strategy_comparison_tests/filtered_trend_v1, filtered_trend_v1-strategy), собираются OK. Согласуется с пометкой checkpoint_phase-3.

### Подтверждение предсуществующих FAIL strategy-пакета (НЕ t-25)
4 FAIL под -race совпадают с объявленными в задании и являются багами логики са­мой стратегии FilteredTrendV1, не связанными с price-провайдером:
- `TestHelper_CalculateMA/период равен длине истории` — **panic: index out of range [-1]`** в `calculateMA` (`helper.go:37`, `start := curIdx - period` при `period == len(history)` даёт `-1`). Чистый баг `calculateMA`.
- `TestFilteredTrendV1_ProcessBar_BearishCrossCloseLongThenOpenShort` — не доставлены ожидаемые SELL-заявки (`require.False(*s.prevBullish)` провален) — баг торговой логики processBar.
- `TestFilteredTrendV1_ProcessBar_CloseOrderError` — ожидалась ошибка, получена nil (позиция не была закрыта).
- `TestFilteredTrendV1_Run_FullFlow_BullishCrossOpenLong` — таймаут ожидания BUY: SMA-сигнал не срабатывает из-за сдвига в `calculateMA` (новая свеча исключена из расчёта), что прямо зафиксировано в комментарии `Run` (строки ~96-102 «SMA со сдвигом на 1 бар назад»).
- Доказательство непричастности t-25: uncommitted diff t-25 по `strategy.go` меняет ТОЛЬКО интерфейс (`OnBar/provider.BarEvent` → `SendPrice/*store.PriceCandle`); `processBar`/`calculateMA`/`calculateSMA` не тронуты. FAIL не зависят от изменения канала цен и воспроизводятся идентично до/после изменений (по checkpoint_phase-3).

## Итоговый вердикт

**PASS (РЕАЛИЗОВАНО).** Реализация t-25 полностью соответствует спецификации по функциональности и API: полная замена односимвольного API на multi-symbol (Run/Subscribe/Unsubscribe/Stop variadic/IsRunning), per-symbol symbolStream с дочерними контекстами и per-subscriber subscriberQueue, роутинг dispatchBar со сверкой Ticker, per-symbol reconnect с ReconnectConfig/WithClock и отменяемым backoff, изоляция символов и per-symbol эскалация onLost, очереди без close (контексты вместо закрытия), корректная дисциплина блокировок и жизненного цикла (sq.cancel до stream.wg.Wait). Пакет провайдера зелёный под `-race` без гонок/утечек; потребители и стратегия переведены на новый API; старые сигнатуры нигде не остались.

- Critical: 0, Major: 0
- Minor: 1 (Finding-1 — **ИСПРАВЛЕН в Шаге 7**: добавлен `s.cancel()` на исчерпание)
- Info: 2 (Finding-2 — **ИСПРАВЛЕН**: тесты AC-EDGE.5/AC-ERR.2 добавлены; Finding-3 — неродственный WIP, вне скоупа)

Блокеров к мержу нет.

## Исправления (Шаг 7)

### Finding-1 — ИСПРАВЛЕНО: `s.cancel()` добавлен в ветку исчерпания
- Файл: `internal/price/provider/realtime_provider.go`, ветка `s.reconnectAttempts > s.cfg.MaxAttempts`.
- Изменение: после `s.stopped = true; s.streamClosed = true` и ДО `sq.cancel()` подписчиков добавлен `s.cancel()`.
- Разбор (почему именно так): до исправления `s.ctx` (жизненный цикл стрима) при исчерпании не отменялся,
  хотя спека (треб.14/AC-ERR.4) требует `stream.cancel() + sq.cancel()`. Наблюдаемого дефекта не было
  (runReader выходит по `return false`, processQueue подписчиков — по `sq.cancel()`, утечки нет), но вызов
  добавлен ради соответствия букве спеки, детерминированного освобождения ресурсов, привязанных к `s.ctx`
  (в т.ч. gRPC-слоя, созданного от `sctx`), и консистентности инварианта «остановлен ⟺ ctx отменён».
  `context.CancelFunc` идемпотентна и безрискова (runReader в этот момент уже исполняется, а не ждёт
  `<-s.ctx.Done()`).
- Верификация после фикса: `go vet` чист; `go test -race -count=3 ./internal/price/provider/...` — ok.

### Finding-2 — ИСПРАВЛЕНО: выделенные тесты для AC-EDGE.5 и AC-ERR.2
- Файл: `internal/price/provider/realtime_provider_test.go`.
- `TestProviderRun_EmptyTickerError` (AC-EDGE.5): symbol `@MIC` → пустой ticker → Run возвращает error,
  стрим не создаётся.
- `TestProviderSubscribe_StoppedSymbolError` (AC-ERR.2): в streams положен стрим со `stopped=true`
  (реальный остановленный стрим удаляется из карты, поэтому ветку `s.stopped` покрываем напрямую) →
  Subscribe возвращает error, подписчик не добавляется.
- Верификация: vet чист; оба теста PASS; полный пакет `go test -race -count=2` — ok.
