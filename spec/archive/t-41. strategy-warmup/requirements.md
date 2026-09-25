# Требования: WarmUp — прогрев стейта стратегии при старте (t-41)

## Резюме задачи
Добавить в `engine.Strategy` метод `WarmUp(ctx, history, now)` и вызывать его один раз при старте движка
после загрузки истории и получения брокерского времени. `FuturesUniversalClassic` прогревает вычислительный
стейт (`security`, окна SMA, `koef`) из `PriceHistory` до прихода live-свечей, чтобы робот не терял торговый
день при рестарте после прохождения `StartWindow`-окна. Для этого горизонт истории в `getHistory` меняется
с `[now-48h, now-3h]` на `[now-48h, now]`. `HandleCandle` не изменяется и остаётся источником истины для
live-решений.

## Уточнения
- [Q]: Чем определять «актуальный день» для фильтра чужих (прошлых) дат в WarmUp?
  [A]: **Брокерским временем** — `brokerTime` из `GetTime` передаётся в `WarmUp(ctx, history, now)`. Порядок
  в `run()`: `getHistory → GetTime → WarmUp`. Исключает рассинхрон системных/брокерских часов.
- [Q] (верификация t-41): как WarmUp относится к `securities == nil` (nil-стор, fail-open)?
  [A]: **Зависимость обязательная.** `NewFuturesUniversalClassic` проверяет `securities != nil` и при nil
  возвращает ошибку сборки (сигнатура — с `error`). Ветку fail-open nil-стора у `setSecurityBy`/WarmUp
  убираем (упрощение логики заполнения): nil-стор в рантайме невозможен, `setSecurityBy` всегда работает
  с реальным стором → AC-EDGE.3 переформулирован.
- [Q]: Как WarmUp ведёт себя, если в истории найдено только `StartWindow` (End не прошёл)?
  [A]: **Частичный прогрев**: ставим `startWindowSMA(+idx)`, `koef=nil`; `EndWindow` придёт live и досчитает
  `koef` до `OpenDealTime`. Это закрывает сценарий рестарта `[StartWindow, EndWindow)`.
- [Q]: Как отнестись к краю `to=now` (рестарт в минуту `OpenDealTime`, свеча уже в истории → дедуп
  `hasPriceInHistory` пропустит live-свечу и открытие)?
  [A]: **Принять как край**: штатно свеча `OpenDeal` свежее лага брокера (1-2 мин) и идёт live. Край
  фиксируется комментарием и покрывается интеграционным тестом; dedupe не усложняем.

## Финальные требования

1. **Интерфейс.** В `engine.Strategy` добавить `WarmUp(ctx context.Context, history *PriceHistory, now time.Time) error`.
   Сигнатуру `HandleCandle` НЕ менять. `position` в сигнатуру не добавлять (не используется ни одной
   стратегией — YAGNI).

2. **Вызов в движке.** В `engine.run()`, после `getHistory` и `GetTime(brokerTime)`, до цикла решений, при
   `priceHistory != nil && !brokerTime.IsZero()` вызвать `e.strategy.WarmUp(ctx, priceHistory, brokerTime)`
   один раз. Вызов **нефатален**: при ошибке — `logger.Warn` («will recompute on live candles») и продолжение
   (`HandleCandle` пересчитает live). Единственный источник ошибки — `setSecurityBy` (БД), он выполняется до
   установки окон → частичное состояние не возникает.

3. **Горизонт истории.** В `getHistory` заменить `to := tm.Add(-3 * time.Hour)` на `to := tm` (до текущего
   момента). Брокер может не вернуть свечи последних 1-2 минут — это допустимо (для прогрева нужны свечи
   только ДО момента окна). Комментарий в коде зафиксировать. Следствие-край `hasPriceInHistory`-дедупа —
   задокументировать (треб. 8) без усложнения dedupe.

4. **`FuturesUniversalClassic.WarmUp` — правила:**
   - 4.1. `history == nil || len(history.Slice)==0` → `return nil`.
   - 4.2. **Фильтр дня.** Целевой день `day` = дата последней свечи слайса. Если `day != дата(now)` →
     `return nil` (утренний старт: последняя свеча вчера — не греем чужим днём, чтобы не протащить stale-`koef`).
     Далее работать только со свечами даты `day` (остальные дни слайса отбросить). **Нормализация дат:**
     `day` и `дата(now)` приводить к `UTC().Truncate(24*time.Hour)` (защита от TZ-рассогласования ~ночной сессии).
   - 4.3. Если `state.security == nil` → `setSecurityBy(ctx, ticker)` по ticker первой свечи **отфильтрованного
     (по дню)** слайса; ошибку вернуть. `securities` — ОБЯЗАТЕЛЬНАЯ зависимость (nil → ошибка сборки
     стратегии в конструкторе, см. Уточнения); ветка fail-open nil-стора у `setSecurityBy` отсутствует.
   - 4.4. Индекс `i` свечи c `GetPriceTimeInMinutes == StartWindowTime && дата == day` →
     `startWindowSMA = CalculateSMA(filteredSlice, i, 5)`; **`startWindowIdx = i`**.
   - 4.5. Индекс `j` для `EndWindowTime` → `endWindowSMA = CalculateSMA(filteredSlice, j, 5)`; **`endWindowIdx = j`**.
   - 4.6. **koef.** Если обе SMA найдены и ненулевые → `koef = (endWindowSMA - startWindowSMA) / *startWindowSMA`
     (формула `universal_classic.go:162`). Иначе `koef == nil` (частичный прогрев, треб. 4.4-koef lives).
     Примечание по реальной механике: на текущих конфигах `open_deal = end_window + 1`, поэтому полное
     предвычисление `koef` до `OpenDealTime` практическими недостижимо (свеча End попадает в историю ~к
     моменту открытия); реальная ценность — восстановление `startWindowSMA` (частичный прогрев) + досчёт
     `koef` на live-EndWindow. Полное предвычисление — опциональная ветка для конфигов с `end << open`.

9. **Учёт ограничений (документируемые границы приёмки):**
   - **Мёртвая зона:** рестарт в `[StartWindowTime, StartWindowTime + лаг брокера)` — свеча StartWindow ещё
     не в истории, но уже прошла live → `startWindowSMA` не восстановить ни WarmUp, ни live; день не сохраняется.
     Неустранимо без `strategy_snapshots` (вне скоупа). Не считать дефектом.
   - **Кламп `to=now`:** фактическая гранулярность возврата истории у брокера неизвестна. Эмпирически
     проверить; дефенс — явный `Warn`, если при старте посреди дня последняя свеча истории старее `now-3h`
     (подозрение на кламп → WarmUp может не найти окна; деградация до live безопасна).
   - 4.7. Значения SMA, вычисленные по статическому слайсу, совпадают с on-arrival веткой `HandleCandle`
     (`:141`/`:158`), т.к. используются те же 5 предшествующих свечей.

5. **Идемпотентность/безопасность.** `WarmUp` вызывается на свежем объекте стратегии (создаётся на каждый
   `Run`, `runner.go:230`) и один раз на запуск; повторный вызов не задваивает/не ломает состояние. Гонок нет:
   выполняется в горутине `engine.run` до цикла решений (single-author стейта).

6. **Не изменять** `HandleCandle`, `cachedCandle`-логику и ветку «НЕ открывать по cached-свече».
   Не трогать `strategy_snapshots`/персистентный слой; единственная БД-зависимость — существующий
   `setSecurityBy`.

7. **Фейки.** Добавить no-op `WarmUp(ctx, history, now) error { return nil }` в тестовые реализации
   `engine.Strategy`: `engine_test.go` (`fakeStrategy`) и `supervisor/strategy_factory_test.go`. gomock-мок
   не нужен (его нет).

8. **Тесты.**
   - Юнит `TestWarmUp`: полные окна за `now`-день → SMA+индексы+koef; только StartWindow → частичный прогрев;
     вчерашняя история → ничего (фильтр дня); `now`-даты нет в истории (утро) → ничего; пустая история → nil;
     смесь вчера+сегодня → только сегодняшние окна; `security` по ticker; идемпотентность повторного вызова.
   - Регрессия: существующие тесты `HandleCandle` остаются зелёными.
   - Интеграционные (движок, `engine_test.go`, фейк `LatestCandlesProvider` с `to≈now`): (а) mid-session
     after windows до `OpenDeal` → koef предвычислен, open на `OpenDealTime`, на `cached`-свече не открывается;
     (б) дедуп при `to=now` — live-свеча, уже в истории, не зовёт `HandleCandle`; (в) край `OpenDealTime`
     (свеча в истории) → открытие пропускается; (г) утренний старт (история только вчера) → `WarmUp` no-op,
     открытие по live как сейчас. Провязать спай-вызов `WarmUp(ctx, history, brokerTime)` на старте.

## Область изменений
- Домены этого сервиса: `engine` (`engine.go`, `strategy.go`), `strategy` (`futures/universal_classic`),
  тесты движка/стратегии. Косвенно — горизонт запроса истории в `getHistory` (провайдер не меняем).
- Зависимости от других сервисов: нет (оффлайн из `PriceHistory` + уже существующий `GetTime`/`setSecurityBy`).
