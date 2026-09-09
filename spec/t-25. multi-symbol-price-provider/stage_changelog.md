# Статус по этапам: t-25 multi-symbol-price-provider

## Шаг 1. Определение текущего этапа (2026-09-04)
- Задача выбрана пользователем: t-25 (RealtimePriceCandleProvider — несколько символов).
- Выделена из t-24 (блок 1, Вариант B).
- Исходное состояние: только `proposal.md`, `stage_changelog.md` создан.
- Git: в ветке есть незакоммиченные изменения `internal/price/provider/realtime_provider.go` и его теста —
  нужно сверить с proposal и учесть на этапе верификации/реализации.

## Шаг 2. Этап формирования документации
- [x] 2.1 `00-proposal-to-requirements.md` → `requirements.md` (2026-09-04)
      Решения: timeframe через Run; полная замена API; IsRunning(symbol) per-symbol.
- [x] 2.2 `01-requirements-to-acceptance-criteria.md` → `acceptance_criteria.md` (2026-09-04)
      AC-HAPPY.1-10, AC-EDGE.1-11, AC-ERR.1-4.
- [x] 2.3 `02-architect-constraints.md` → `constraints.md` (2026-09-04)
      Дисциплина блокировок (p.mu для карты, stream.mu для подписчиков), per-symbol эскалация,
      защита Ticker, идемпотентность Stop. Без новых файлов: mod провайдер+тесты+2 main.go.

### Доработка по ревью конкурентности (2026-09-04, отражено в proposal/requirements/AC/constraints)
- **P1 гонка «send on closed channel»** — решено через дочерние контексты (per-symbol `stream.ctx`,
  per-subscriber `sq.ctx`) вместо `close(sq.queue)`: очередь НЕ закрывается, продюсер/консьюмер
  выходят по `<-ctx.Done()`. Atom-флаг отклонён (TOCTOU). Треб.20-23, AC-EDGE.11/12, AC-ERR.5/6.
- **P2 жизненный цикл runReader/reconnect** — `stream.stopped`/`stream.ctx`, `reconnect` не воскрешает
  стрим, `Stop(symbol)` ждёт `stream.wg` (AC-ERR.5).
- **P3 исчерпанный стрим** — `sq.cancel()` подписчиков, без утечки processQueue (AC-ERR.4).
- **P4 watcher в Run** → `Stop(symbol)`, не глобальный `Stop()` (изоляция роботов, AC-EDGE.10).
- **P5 p.ctx общий** — стоп символа его не отменяет; `SendPrice` с `sq.ctx` (AC-EDGE.11, треб.21).
- **P6 скоуп тестов** — детализирована миграция внутренних полей/сигнатур (треб.18, constraints-Тесты).

### Доработка по ревью API (2026-09-04)
- **Находка №1 — колбэк потери потока: выбрано решение B (параметр `Run`).**
  `Run(ctx, symbol, timeframe, onLost)`; метод `SetOnReconnectExhausted` НЕ существует (бессимвольный
  вариант исключён как неоднозначный — выразить «какой символ» нельзя). Per-symbol колбэк нужен ради
  ИЗОЛЯЦИИ (исчерпание одного символа эскалирует только робота-владельца), а не ради «совместимости».
  Проблема «где хранить до Run» исчезает по построению (колбэк в том же вызове). Отражено во всех
  4 документах.
- **Находка №2 — `initialBackoff`/тайминговый reconnect-тест: ВНЕСЕНО (подтверждено пользователем
  «с инъектируемым clock», полный вариант).** ReconnectConfig (наследование копии в каждый стрим при
  Run, настройка через `WithReconnect(cfg)`) + инъектируемый `sleep`/clock (`WithClock(sleep)`) для
  детерминированного таймингового reconnect-теста (вместо реальных `time.Sleep` и хака
  `provider.initialBackoff = ...`). Отражено во всех 4 документах: proposal (дизайн/API/тесты),
  треб.13.1 + треб.18, AC-HAPPY.6/12, constraints (ReconnectConfig/WithClock + Тестирование).
- Обоснование треб.9 скорректировано: per-symbol колбэк опирается на критерий изоляции t-25,
  удаление бессимвольного варианта — на неоднозначность (не на «полная замена/Q2»).
- **Уточнение №3 — гранулярность зафиксирована:** ровно один `Run`/один `symbolStream` на символ
  (повторный Run — error, AC-EDGE.2); несколько РАЗНЫХ подписчиков на один стрим допустимы (fan-in,
  AC-HAPPY.11); повторный Subscribe ТОГО ЖЕ (sub,symbol) — error (AC-EDGE.3). Треб.5, constraints,
  AC-HAPPY.11.
- **Мелкие фиксы (зафиксированы):** провайдерский `wg` убран — все горутины учтены per-stream
  `stream.wg`, глобальный `Stop()` итерирует стримы (треб.2/23, proposal, constraints); порядок
  `Stop(symbol)` зафиксирован как принципиальный — `sq.cancel()` подписчиков ДО `stream.wg.Wait()`.

### Доработка по ревью «четвёртого» прохода (2026-09-04)
- **Находка №4 (Ticker-защита) — ИСПРАВЛЕНО в коде:** `createTestCandle` теперь принимает `symbol`
  и проставляет `Ticker: normalizeTicker(symbol)` (helper_test.go + 8 вызовов в realtime_provider_test.go;
  пакет компилируется, `go vet` чист). Прод-адаптер `newPriceCandle` уже ставил Ticker. Сверка
  `candle.Ticker == stream.ticker` остаётся строгой — Ticker гарантированно заполнен. Отражено в
  треб.11/18, AC-HAPPY.10, constraints-Тестирование.
- **Нестыковка №5 (треб.1 vs proposal/constraints) — ВАРИАНТ 2 (принят):** треб.1 ссылается на
  proposal.md как канонический источник структуры `symbolStream` и перечисляет обязанности, включая
  `stream.ctx/cancel`, `stopped`, `wg` (не дублируя точный список полей, чтобы не расходиться).
  Вариант 1 (полное перечисление всех полей в требовании) — отклонён как источник дрейфа.
- **Мелочи зафиксированы:** Run с уже отменённым ctx немедленно останавливает символ (AC-EDGE.13);
  выход processQueue/dispatchBar на глобальном Stop() — через per-symbol `sq.cancel()`, отдельный
  `p.ctx.Done()` не обязателен (треб.21/23, constraints).

## Шаг 3. Этап верификации (2026-09-04)
- [x] `03-verification.md` → `verification.md` (2026-09-04, `go test`-готово).
- Ревью выполнен свежим саб-агентом с ЧИСТЫМ контекстом (как требует 03-verification.md — без
  cognitive bias автора; автор spec в основной сессии участвовал в правках документов).
- Исходный статус ревью: **ТРЕБУЕТ ДОРАБОТКИ** (0 блокеров, 2 важных, 4 минорных).
- **Устранено (в документацию), статус → ГОТОВО К РЕАЛИЗАЦИИ:**
  - **В1 (важная) отменяемость backoff при инъектируемом clock:** инъекция заменена с
    `sleep func(time.Duration)` (nil→time.Sleep — НЕ отменяемо, регресс: поток в backoff блокировал
    бы `Stop()`/`Stop(symbol)` через `stream.wg` до MaxBackoff 30s) на `after func(time.Duration) <-chan time.Time`
    (nil→time.After). Ожидание во всех путях — `select { <-stream.ctx.Done(); <-after(d) }` — отменяемо
    и в прод-, и в тест-пути. Отражено в треб.13.1/18, AC-HAPPY.6/12, constraints, proposal.
  - **В2 (важная) `p.wg` в треб.3** — список общих полей приведён к `p.ctx/p.cancel/p.client/p.streams/p.mu`,
    помечено «провайдерского `p.wg` нет» (соответствие треб.2/23).
  - **М1 признак «провайдер остановлен»** — через `p.ctx.Err() != nil` (AC-ERR.1, треб.4, constraints).
  - **М2 размытые AC-ID** в треб.7/18/21 → конкретные (AC-ERR.5, AC-EDGE.11, AC-ERR.4/5).
  - **М3 AC-HAPPY.3** — сигнатура `Run(ctx, symbol, timeframe, onLost)` приведена к полному виду.
  - **М4 AC-EDGE.3** — идентичность подписчика = pointer-equality на RealtimePriceSubscriber в рамках стрима.
- `verification.md` переведён в статус **ГОТОВО К РЕАЛИЗАЦИИ**, чеклист переделан под 0 нерешённых.

## Шаг 4. Этап построения плана (2026-09-04)
- [x] `04-task-list.md` → `plan.yaml`.
- Декомпозиция: 3 фазы.
  - **phase-1** — атомарный рефакторинг `realtime_provider.go` (полная замена API): структура
    (symbolStream/subscriberQueue/ReconnectConfig/options), жизненный цикл Run/Subscribe/Unsubscribe/
    Stop/Stop()/IsRunning, роутинг dispatchBar + per-symbol reconnect (cfg/after/Ticker) +
    миграция 9 существующих тестов в той же фазе (правило «тесты в фазе реализации»). context_budget high.
  - **phase-2** — новые multi-symbol тесты: роутинг/защита Ticker/fan-in, per-symbol reconnect/эскалация
    + детерминированный тайминг (WithClock), жизненный цикл стопов + гонки/утечки под -race.
  - **phase-3** — обновление потребителей (`cmd/trading_robot/main.go`, `cmd/trading_robot_deprecated/main.go`).
- Обоснование phase-1 как атомарной: полная замена API в одном файле, структура и все методы связаны
  общим per-symbol состоянием — дробление на отдельно компилируемые шаги было бы искусственным.
- Покрытие AC: все 31 AC разнесены по задачам фаз; проверка чекпоинтов — go build/vet/test(-race).

## Шаг 5. Этап реализации — фаза 1 (2026-09-04)
- [x] `checkpoint_phase-1.yaml` — DONE.
- **task-1.1** типы symbolStream/subscriberQueue + ReconnectConfig/опции + конструктор.
- **task-1.2** мультисимвольный API жизненного цикла (Run/Subscribe/Unsubscribe/Stop/Stop()/IsRunning).
- **task-1.3** роутинг dispatchBar + per-symbol reconnect (cfg/after/Ticker).
- **task-1.4** миграция 9 существующих тестов (WithReconnect/WithClock, без хака и time.Sleep).
- **Отклонения от плана:**
  - `Stop` реализован вариадическим `Stop(symbols ...string)` вместо двух методов — Go не допускает
    перегрузку `Stop()` и `Stop(string)`; вызовы `Stop('A')` и `Stop()` оба работают (треб. 7/8).
  - `TestProviderRun`: повторный Run на ДРУГОЙ символ теперь допустим (multi-symbol); ошибка — только
    повторный Run на тот же символ (AC-EDGE.2).
- **Исправлена data race (обнаружена -race):** IsRunning читал `s.stopped` только под `p.mu`,
  а пишется он под `s.mu` (reconnect/stopSymbol); теперь читается под `s.mu.RLock` (p.mu+RLock, без
  deadlock: нигде не держим s.mu→p.mu).
- Проверка: build/vet/test(-race -count=5) пакета price/provider зелёные.
- Консьюмеры (main.go) НЕ обновлялись — по плану phase-3; до этого go build ./... неполон по ним.

## Шаг 5. Этап реализации — фаза 2 (2026-09-04)
- [x] `checkpoint_phase-2.yaml` — DONE.
- **task-2.1** Multi-symbol роутинг/защита Ticker/fan-in (AC-HAPPY.1/2/10/11) + helper perSymbolClient.
- **task-2.2** per-symbol reconnect/эскалация и изоляция + детерминированный тайминг (AC-HAPPY.4/6/7/12, AC-EDGE.10).
- **task-2.3** жизненный цикл стопов/подписок + гонки/утечки под -race (AC-EDGE.2/3/6/7/9/11/12/13, AC-ERR.1/4/5/6).
- Все 15 новых multi-symbol тестов PASS; полный пакет -race -count=4 зелёный.
- AC фазой 2 покрыто: HAPPY.1/2/4/6/7/10/11/12, EDGE.2/3/6/7/9/10/11/12/13, ERR.1/4/5/6.

## Шаг 5. Этап реализации — фаза 3: обновление потребителей (2026-09-04)
- [x] `checkpoint_phase-3.yaml` — DONE.
- **task-3.1** `cmd/trading_robot/main.go` → новый API: `Run(ctx, rc.Symbol, timeframe, onLost)`
  (onLost отменяет контекст робота через `cancel()` — исчерпание потока эскалирует уровень робота) +
  `Subscribe(eng, rc.Symbol)`. `SetOnReconnectExhausted` удалён.
- **task-3.2** `cmd/trading_robot_deprecated/main.go` → новый API: `Run(ctx, ticker, timeframe, nil)`,
  `Subscribe(filteredTrendV1, ticker)`.
- **task-3.3** (доп., по указанию пользователя) — `FilteredTrendV1` переделана НАПРЯМУЮ вместо
  adapter-варианта: `OnBar(provider.BarEvent)` → `SendPrice(price)`, `priceCh chan *store.PriceCandle`,
  в `Run` убрана ветка `event.Error`, импорт `provider` удалён. Затронуты: strategy.go, strategy_test.go
  (тест переименован в SendPrice_GetPriceChannel, удалён устаревший SkipsErrorEvents), и
  `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` (`s.SendPrice(runCtx, candle)`).
- **Отклонение от плана:** фаза 3 расширена задачами по стратегии — понадобились, т.к. удаление
  `OnBar` из интерфейса провайдера сломало бы deprecated-робота и comparison-скрипт (filtered_trend_v1
  была единственным потребителем старого интерфейса).
- **Проверка:** vet/build перечисленных пакетов чисты; `go test -race` провайдера ok; grep —
  `SetOnReconnectExhausted` none, `.OnBar(` none, `provider.BarEvent` вне provider none.
- **Предсуществующие падения (НЕ от t-25):** 4 теста strategy-пакета падают и на базовом коммите
  (6e5bcf8) до изменений — набор FAIL идентичен до/после под `-race`. `go build ./...` по всему проекту
  неполон и до t-25 из-за неродственных untracked-WIP пакетов.

### Дочистка фазы 3 (2026-09-04, доведение замены интерфейса до конца)
- **Перегенерирован мок** `internal/price/provider/realtime_mock_test.go` через `go generate` (mockgen 1.6.0):
  `MockRealtimePriceSubscriber` генерирует `SendPrice(ctx, *store.PriceCandle)` вместо устаревшего
  `OnBar(ctx, BarEvent)` (мок был сгенерирован из старого интерфейса и больше не удовлетворял текущему).
- **Удалён мёртвый тип `BarEvent`** из `realtime_provider.go` — после замены интерфейса нигде не
  использовался (остаток старого интерфейса).
- Итоговая проверка: `grep` по всему репо — упоминаний `OnBar`/`BarEvent` НЕТ; `go vet` провайдера и
  стратегии чисто; `go test -race` провайдера ok; стратегия — набор предсуществующих FAIL не изменился.

## Шаг 6. Финальная верификация (2026-09-04)
- [x] `final-verification.md` создан.
- Вердикт: **PASS (РЕАЛИЗОВАНО)** — Critical 0, Major 0, Minor 1 (Finding-1), Info 2 (Finding-2, Finding-3).
- Никаких Critical/Major; реализация соответствует proposal/requirements/AC/constraints; провайдер зелёный под -race.

## Шаг 7. Этап доработок (2026-09-04)
- [x] **Finding-1 (Minor) — ИСПРАВЛЕНО.** В ветку исчерпания reconnect добавлен `s.cancel()`.
  - Детальный разбор: `s.ctx` (жизненный цикл стрима) до исправления отменялся в stopSymbol/Stop/внешнем ctx,
    но НЕ при исчерпании; `sq.ctx` подписчиков при исчерпании отменялись. Наблюдаемого дефекта не было
    (runReader выходит по `return false`, processQueue — по `sq.cancel()`, утечки нет — подтверждено
    TestProviderStopExhaustedSymbolNoLeak), однако `s.cancel()` добавлен ради: (а) соответствия букве
    треб.14/AC-ERR.4 («stream.cancel() + sq.cancel()»), (б) детерминированного освобождения ресурсов,
    привязанных к s.ctx (в т.ч. gRPC-слоя стрима, созданного от sctx), (в) консистентности инварианта
    «остановлен ⟺ ctx отменён», (г) идемпотентность/безрисковость. Вызов — после установки
    `stopped/streamClosed`, до `sq.cancel()`.
  - Проверка: `go vet` чист; `go test -race -count=3 ./internal/price/provider/...` — ok; тесты исчерпания
    (GivesUpAfterMaxReconnect/ExhaustionIsolates/StopExhaustedSymbolNoLeak) не затронуты.
- **Finding-2 (Info)** — AC-EDGE.5/AC-ERR.2 без выделенных тестов; логика в коде есть. Оставлено на
  усмотрение — отдельные тесты можно добавить при желании (не обязательно для приёмки).
- **Finding-3 (Info)** — `go build ./...` неполон из-за неродственных untracked-WIP; не дефект t-25.
- **Finding-2 (Info) — ИСПРАВЛЕНО.** Добавлены выделенные тесты в
  `internal/price/provider/realtime_provider_test.go`:
  - `TestProviderRun_EmptyTickerError` (AC-EDGE.5): symbol вида `@MIC` → ticker пустой → Run
    возвращает error, стрим не создаётся (`IsRunning` = false).
  - `TestProviderSubscribe_StoppedSymbolError` (AC-ERR.2): в карту streams положен стрим со
    `stopped=true` (в реальном сценарии остановленный стрим удаляется, поэтому ветку `s.stopped`
    покрываем напрямую) → Subscribe возвращает error, подписчик не добавляется.
  - Оба: vet чист; `go test -race` зелёный; полный пакет -race -count=2 ok.
- **Finding-3 (Info)** — `go build ./...` неполон из-за неродственных untracked-WIP; не дефект t-25.
