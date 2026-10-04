# Верификация proposal: t-39 position-capital-dashboards

## Решения

- **2.1 — ПРИМЕНЕНО ПО КОММЕНТАРИЮ.** Futures notional зафиксирован по нормализованному символу как
  `|Σ(qtyᵢ × current_priceᵢ / price_stepᵢ × 1)|`: каждый `qtyᵢ` знаковый, модуль берётся после
  суммирования. `step_price=1` — явное модельное допущение T-39;
  поле в `securities` не добавляется, универсализация вынесена в последующую задачу.
- **2.2 — ПЕРЕСМОТРЕНО И ПРИМЕНЕНО.** Под ГО понимаются фактически занятые брокером средства. Введена
  `trading_account_margin_used`: MC → `PortfolioMC.InitialMargin`, FORTS → `PortfolioFORTS.MoneyReserved`.
  `available_cash` берётся из активной ветки; `maintenance_margin` остаётся MC-only.
- **2.3 — ПРИНЯТО КАК ВРЕМЕННОЕ ДОПУЩЕНИЕ.** DB open/closed counts получают константный account процесса.
  Добавление `account_id` в `finam_positions` остаётся отдельной последующей задачей. Ограничение: общая БД
  не должна одновременно содержать позиции другого счёта, иначе label будет семантически ложным.
- **2.4 — ПРИМЕНЕНО.** `trading_position_size` имеет одного автора: `syncPositionSizeMetric` после успешной
  мутации канонического held-state. `ApplyTrade` не пишет gauge самостоятельно.
- **3.1 — ПРИМЕНЕНО.** Полное закрытие сначала эмитит `Set(0)`; delete допустим только позднее при cleanup.
- **3.2 — ПРИМЕНЕНО.** Канонический symbol label — нормализованный `trade_code`.
- **3.3 — ПРИМЕНЕНО.** Исправлен путь `securacies.go` → `securities.go`. Для текущей одной площадки
  `trade_code` считается уникальным; preload валидирует дубликаты и исключает неоднозначные ключи с warn.
  Multi-venue потребует `(trade_code, board)`. Lazy reload выполняется не более одного раза на каждый неизвестный
  символ, отрицательный результат запоминается, warn пишется один раз.
- **3.4 — ПРИНЯТО.** Breaking label migration выполняется атомарно. В область проверки включены
  `robots-health.json` и обе копии T-34 dashboard; канонический каталог новых dashboard — observability.
- **3.5 — ПРИМЕНЕНО.** Полный account ID разрешён. Grafana параметризуется переменной `$account` из
  `label_values(trading_account_equity, account)`; запросы используют `{account=~"$account"}`. Это сохраняет
  отдельную историю после смены `FINAM_ACCOUNT_ID` и не требует alias/hash.
- **4.1 — ПРИМЕНЕНО.** Proposal приведён к разделению futures/shares; для futures явно принято
  `step_price=1`.
- **4.2/4.3 — ПРИМЕНЕНО.** `trading_account_unrealized` добавлен в основную таблицу; зафиксировано пять
  value-gauge account state плюс отдельный freshness gauge.
- **4.4 — ПРИМЕНЕНО.** Все reconcile metrics, включая `trading_reconcile_errors_total`, получают `{account}`;
  противоречивое включение в глобальные метрики удалено.
- **4.5 — ПРИМЕНЕНО.** `accountID` зашивается также в `SupervisorMetrics`; публичные методы не меняются.
- **4.6 — ПРИМЕНЕНО.** Только preload при старте + bounded lazy reload per unknown symbol; фонового ticker нет.
- **4.7 — ПРИМЕНЕНО.** Proposal обновлён и помечен как уточнённый, реализация по-прежнему не начата.
- **5.1 — ПРИМЕНЕНО.** Retention установлен в `365d`. Период сравнения вынесен в `$capital_offset`
  (`1d/7d/30d`, default `7d`) и не смешивается с time range Grafana. Stat использует instant query и
  `last_over_time(...[1h] offset $capital_offset)`; обычный equity-график offset не использует. Панели cash и
  unrealized показываются рядом, но не называются строгой декомпозицией equity.
- **5.2 — ПРИМЕНЕНО.** Добавлен `trading_account_state_timestamp_seconds{account}` и dashboard freshness.
- **6 — ПРИНЯТО.** Account-state metrics остаются отдельной бизнес-группой; account зашивается в process-scoped
  helpers; PositionBook остаётся единственным источником robot held-size.

### Что осталось нерешённым

По оставленным комментариям решений больше нет:

1. `step_price=1` принят явно; универсализация — последующая задача.
2. Single-account DB принято без guard; `account_id` понадобится только при переходе к нескольким счетам.
3. Single-venue `trade_code` принято; `(trade_code, board)` — последующая задача.
4. Cleanup назначен на `AccountReducer.Stop()` после прекращения приёма и дренирования; штатное закрытие
   позиции до Stop сохраняет обязательный `Set(0)`.

## Итог

Решения применены к proposal/requirements/constraints/AC. Ownership gauges, label policy, lazy reload,
reconcile scope, zero-step, freshness и Grafana account variable теперь определены однозначно.

Переход к plan.yaml больше не заблокирован открытыми решениями: `step_price=1`, single-account DB и single venue
приняты как явные ограничения текущего deployment scope.

Ниже сохранён исходный аудит причин решений; актуальный статус каждого пункта находится в разделе «Решения».

---

## 1. Что в proposal соответствует исходному коду

### 1.1. Account stream является правильным источником капитала

Нужные данные уже представлены в `AccountState`:

- `Equity`;
- `UnrealizedProfit`;
- `Positions`;
- `PortfolioMC`;
- `PortfolioFORTS`.

Поля позиции также достаточны для первого варианта position metrics:

- `Symbol`;
- `Quantity`;
- `CurrentPrice`;
- `MaintenanceMargin`;
- PnL.

Получать account-level gauges из редуктора архитектурно правильно: он является single-author нормализованного состояния счёта.

### 1.2. Эмиссия метрик до дедупа обоснована

Сейчас `AccountReducer.process` возвращается на идентичном состоянии до любой последующей обработки (`internal/account_stream/reducer.go:165-176`).

При этом `CurrentPrice` намеренно не участвует в `Changed`. Поэтому возможен сценарий:

- брокер прислал новый кадр;
- current price изменилась;
- состояние признано идентичным;
- событие не сохраняется;
- notional всё равно должен быть обновлён.

Требование эмитить gauges до дедупа соответствует текущему поведению.

### 1.3. Необходимость seed при гидрации подтверждается

`hydrate` сейчас восстанавливает `lastState`, но никаких gauges не устанавливает (`internal/account_stream/reducer.go:134-163`).

Без seed после рестарта:

- Prometheus-регистр новый;
- gauges ещё не имеют значений;
- первый кадр может быть идентичен snapshot;
- редуктор сделает dedup;
- gauges появятся только после следующего фактического изменения.

Proposal правильно обнаруживает эту проблему.

### 1.4. Account stream metrics можно расширить

Сейчас `AccountStreamMetrics` содержит только stream/event counters, а реализация уже использует `{account}` (`internal/monitoring/account_stream_metrics.go`).

Добавление GaugeVec не конфликтует с текущей структурой. Однако желательно разделить:

- метрики транспорта потока;
- метрики текущего account state.

Иначе `AccountStreamMetrics` будет смешивать transport health и бизнес-состояние счёта.

### 1.5. Зашивание account в экземпляр метрик соответствует архитектуре

Процесс работает с одним `FINAM_ACCOUNT_ID`, который определяется до создания метрик в `BuildRobotProcess`.

Подход:

```go
recorder := NewTradingRecorder(accountID)
```

с последующим использованием:

```go
metric.WithLabelValues(recorder.accountID, robotID, symbol)
```

лучше, чем протягивание account через методы data-plane.

Это подходит для:

- `TradingRecorder`;
- `TradeLensMetrics`;
- `PriceStreamMetrics`;
- `HealthRegistry`;
- `PanicMetrics`;
- `SupervisorMetrics`.

### 1.6. Cleanup-проблема определена правильно

После добавления `{account}` все `DeleteLabelValues` должны получать новый полный набор labels. То же относится к очистке supervisor metrics и health registry.

---

## 2. Критические проблемы спецификации

### BLOCKER 1: формула futures notional размерностно не доказана — ЗАКРЫТ ДОПУЩЕНИЕМ

Proposal фиксирует:

```text
|qty| × current_price / price_step
```

и затем делит результат на `equity`.

Но:

- `current_price / price_step` — количество ценовых шагов;
- умножение на `qty` даёт количество шагов для позиции;
- equity измеряется в денежных единицах;
- отношение «число шагов / рубли» не является утилизацией капитала.

Сам proposal признаёт проблему единиц, но одновременно объявляет формулу зафиксированной. Эти утверждения несовместимы.

Совпадение примера `51064` с ожидаемым порядком величины не доказывает корректность формулы. Для другого фьючерса стоимость шага может отличаться.

Для денежного номинала требуется что-то вроде:

```text
abs(qty) × current_price × contract_multiplier
```

либо:

```text
abs(qty) × current_price / price_step × step_price
```

Где:

- `price_step` — минимальный шаг цены в пунктах;
- `step_price` — денежная стоимость шага;
- `contract_multiplier` — денежный множитель контракта.

В `store.Security` сейчас есть `PriceStep`, но нет доказанного `step_price` или multiplier.

#### Рекомендация

До реализации выбрать одно из двух:

1. Найти в Finam Asset API денежную стоимость шага/contract multiplier и сохранить её в security metadata.
2. Переименовать метрику в `trading_position_price_steps` и не делить её на equity.

Название `notional` и вычисление `utilization_pos` допустимы только после приведения числителя к той же валюте, что и equity.

### BLOCKER 2: ГО для фьючерсного счёта не определено — РЕШЁН

Proposal берёт `AvailableCash`, `InitialMargin` и `MaintenanceMargin` только из `PortfolioMC`.

Текущая модель различает:

```go
PortfolioMC
PortfolioFORTS
```

Для FORTS нормализуются только:

- `AvailableCash`;
- `MoneyReserved`.

При этом основной робот торгует фьючерсами. Получается, что один из главных целевых графиков — `initial_margin / equity` — может отсутствовать именно на основном типе счёта.

AC-EDGE.1 фиксирует пропуск margins/cash для FORTS, но это не edge case, а вероятный основной production case.

#### Рекомендация

До планирования определить:

- какой portfolio branch реально приходит на боевом счёте;
- является ли `PortfolioFORTS.MoneyReserved` эквивалентом используемого ГО;
- можно ли использовать сумму `Position.MaintenanceMargin`;
- есть ли initial margin в другом поле брокерского API.

Принятое решение: в рамках текущего торгового подхода ГО означает фактически зарезервированные брокером
средства. Поэтому единый `trading_account_margin_used` получает `PortfolioFORTS.MoneyReserved` для FORTS и
`PortfolioMC.InitialMargin` для MC. `available_cash` берётся из активной ветки, maintenance margin остаётся MC-only.

### BLOCKER 3: open/closed positions нельзя честно маркировать account

Сейчас `Metrics.Collect()` читает агрегатные количества позиций из общей БД, а `finam_positions` не содержит `account_id`.

Proposal предлагает превратить глобальные счётчики в:

```text
trading_robots_open_positions{account="<FINAM_ACCOUNT_ID процесса>"}
```

Но это присваивает account процесса всем позициям, возвращённым общим store-запросом.

Если одна БД используется несколькими процессами, счетами или исторически сменёнными счетами, каждый процесс экспортирует глобальный DB count под собственным account ID. Значение становится семантически ложным.

#### Рекомендация

Выбрать один вариант:

1. Оставить метрики глобальными без `{account}`.
2. Добавить `account_id` в `finam_positions`.
3. Получать account через устойчивую связь position → robot/run → account.
4. Заменить DB-агрегат метрикой текущего process-owned `PositionBook`, явно назвав её runtime gauge.

Временный константный label использовать не следует: он создаёт убедительно выглядящие, но неверные данные.

### BLOCKER 4: нет единого автора `trading_position_size`

Proposal предлагает обновлять gauge:

- на `ApplyTrade`;
- на `ApplyOrderState`;
- в open/close result;
- в restore/reconcile;
- в recovery.

Это слишком много авторов одной метрики.

В текущей архитектуре:

- order stream изменяет state machine и held size;
- trade stream сохраняет факты исполнения и считает VWAP/PnL;
- `ApplyTrade` обычно не является автором состояния открытого остатка.

Если оба потока будут писать один gauge, возможны гонки последнего значения, временная регрессия размера и разная трактовка partial fill.

#### Рекомендация

Единственным автором `trading_position_size` должен быть канонический переход состояния позиции:

```text
изменили каноническую held-позицию → прочитали итоговое состояние → установили gauge
```

Практически:

- `ApplyOrderState` после успешного persistent transition;
- restore/reconcile после установки канона;
- rollback/close после изменения канона.

`ApplyTrade` не должен обновлять size, если он не меняет канонический held volume.

Лучше создать внутри `bookSegment` единый метод `syncPositionSizeMetric` и вызывать его после успешной мутации канона.

---

## 3. Значимые логические проблемы

### 3.1. `Delete` при закрытии не обеспечивает корректную ступеньку

Proposal разрешает `Set(0)` или `DeleteLabelValues`, но для ступенчатой диаграммы это неравнозначно.

При немедленном delete:

- Prometheus перестаёт получать серию;
- последнее значение остаётся до staleness marker;
- закрытие может выглядеть как обрыв или задержанное исчезновение;
- точного перехода к нулю в момент закрытия нет.

Для `trading_position_size` при закрытии требуется `Set(0)`. Удалять серию можно позднее, например при удалении робота. Для account-level notional также предпочтительно сначала установить `0`.

### 3.2. Смешиваются нормализованные и runtime symbol labels

Proposal требует `symbol="CRU6"` в новых метриках, но существующие robot metrics часто используют `CRU6@RTSX`.

На одном дашборде могут оказаться:

- `price_stream{symbol="CRU6@RTSX"}`;
- `position_size{symbol="CRU6"}`;
- `profit{symbol="CRU6@RTSX"}`.

Нужно зафиксировать общую label policy:

- все Prometheus symbol labels нормализованные;
- либо новый notional использует отдельный `instrument`/`trade_code`;
- либо сохраняются оба label: `symbol` и `trade_code`.

### 3.3. Preload securities определён не полностью

Проблемы:

- в proposal указан несуществующий файл `internal/store/securacies.go`, фактический файл — `internal/store/securities.go`;
- не определено поведение при дублирующемся `TradeCode`;
- не определено, какой security выбирать при нескольких площадках;
- lazy reload нуждается в bounded negative cache;
- при каждом новом неизвестном символе полный reload может быть дорогим.

Single-author reducer упрощает concurrency, но правила выбора security всё равно нужны.

### 3.4. Account labels — breaking migration с более широкой областью

Обновить потребуется как минимум:

- `overview.json`;
- `robots-overview.json`;
- `robots-health.json`;
- оба экземпляра `t-34-trade-stream-metrics.json`;
- recording/alert rules, если они существуют;
- внешние Grafana dashboards;
- тесты точного состава labels.

Constraints называют не все существующие dashboard-файлы. `robots-health.json` использует изменяемые метрики ready, panic и price stream.

T-34 dashboard существует в двух каталогах:

- `deploy/grafana/dashboards`;
- `deploy/observability/grafana/dashboards`.

Нужно определить единый источник либо синхронно менять оба.

### 3.5. Account ID как label требует отдельного решения

После смены `FINAM_ACCOUNT_ID` тот же Prometheus target начнёт экспортировать новые series, а старые останутся в истории. Dashboards должны фильтровать по `account`, а не полагаться на `instance`.

Также нужно решить, допустимо ли публиковать полный брокерский account ID как label. Если это чувствительный идентификатор, лучше использовать стабильный alias/hash.

---

## 4. Противоречия внутри спецификации

### 4.1. Формула notional различается

В начале proposal для всех позиций указано `qty × price / price_step`.

В requirements/constraints:

- futures: `qty × price / price_step`;
- stocks: `qty × price`.

Нужно оставить одну нормативную формулировку.

### 4.2. `unrealized` отсутствует в основной таблице proposal

Таблица новых метрик не содержит `trading_account_unrealized`, но requirements и Grafana-раздел её требуют.

### 4.3. Число gauges указано неверно

В proposal сказано «4 account-gauge», но с unrealized их пять:

1. equity;
2. unrealized;
3. available cash;
4. initial margin;
5. maintenance margin.

### 4.4. Reconcile errors одновременно глобальный и account-scoped

В proposal строка таблицы называет account label кандидатом, а раздел «не трогаем» оставляет `trading_reconcile_errors_total` глобальным. Requirements позднее делают его account-scoped.

### 4.5. SupervisorMetrics использует отдельный способ прокидки account

Для большинства helpers account зашивается в инстанс. Для `SupervisorMetrics` requirements предлагают прокидывать account в методы.

Так как supervisor process-scoped, лучше также хранить account внутри `SupervisorMetrics`. Это не меняет интерфейс `supervisorMetrics` и не затрагивает вызовы и фейки.

### 4.6. Периодический refresh против lazy reload

Proposal упоминает периодический refresh карты securities, requirements запрещает фоновый ticker и оставляет lazy reload. Нужно выбрать один вариант.

### 4.7. Статус proposal не соответствует комплекту документов

Файл помечен `PROPOSAL`, но рядом уже существуют requirements, acceptance criteria, constraints и stage changelog. При этом отсутствует `plan.yaml`.

Перед реализацией нужен consistency pass, после которого можно строить plan.

---

## 5. Анализ Grafana-части

### 5.1. Equity и 7d offset реализуемы

**Решение применено:** deployment retention увеличен с `30d` до `365d`; dashboard использует отдельную
переменную `$capital_offset`, default `7d`. Time range определяет отображаемый участок, offset — базовую точку
сравнения. Для rolling query нужна история `range + offset`; основной показатель изменения — instant Stat.

PromQL вида:

```promql
trading_account_equity - trading_account_equity offset 7d
```

и:

```promql
(trading_account_equity / trading_account_equity offset 7d - 1) * 100
```

реализуем.

Нужно учитывать:

- Prometheus retention должен быть больше 7 дней;
- у нового счёта может не быть точки `offset 7d`;
- scrape gaps дают пустой результат;
- account stream после рестарта должен seed gauges;
- denominator должен быть защищён от нуля;
- отрицательный капитал нельзя бездумно скрывать через `clamp_min`.

### 5.2. Cash + unrealized не доказаны как декомпозиция equity

Обычно:

```text
equity != available_cash + unrealized_profit
```

из-за стоимости позиций, reserved средств, margin, realized PnL, комиссий и других компонент портфеля.

Эти серии можно показать рядом как показатели счёта, но не как строгий stacked decomposition без доказанного бухгалтерского равенства.

### 5.3. Утилизации нужен freshness-индикатор

При остановке account stream последний Gauge остаётся в Prometheus и визуально выглядит актуальным.

Рекомендуется добавить:

```text
trading_account_state_timestamp_seconds{account}
```

и отображать:

```promql
time() - trading_account_state_timestamp_seconds
```

Это позволит отличать актуальное состояние от последнего известного.

---

## 6. Предлагаемая архитектура реализации

### 6.1. Account-level metrics

Выделить отдельный интерфейс, например:

```go
type AccountStateMetrics interface {
    SetState(accountID string, state *AccountState)
}
```

либо набор узких методов, но не смешивать его с transport counters.

В `AccountReducer`:

```text
hydrate:
    load snapshot
    restore lastState
    emitAccountMetrics(lastState)

process(frame):
    emitAccountMetrics(frame)
    if dedup:
        return
    persist
```

Для notional:

```text
normalize symbols
aggregate signed qty per normalized symbol
lookup instrument metadata
calculate value
Set current live symbols
Set(0) for disappeared symbols
```

### 6.2. Robot position size

Создать process-scoped helper с зашитым account:

```go
type PositionMetrics interface {
    SetPosition(robotID, symbol string, size decimal.Decimal)
    ClearRobot(robotID string)
}
```

Вызывать только после изменения канонического held-state:

```text
order event / restore / reconcile
    → persistent transition
    → update in-memory canon
    → derive signed held size
    → SetPosition
```

Trade lens не должна становиться вторым автором position size.

### 6.3. Existing metric labels

Для process-scoped helpers использовать единый шаблон:

```go
type SomeMetrics struct {
    accountID string
    // collectors
}
```

Не прокидывать account через supervisor/provider/facade call sites.

### 6.4. DB aggregate metrics

До появления account attribution оставить `trading_robots_open_positions` и `trading_robots_closed_positions` глобальными. Не приклеивать к ним фиктивный process account label.

---

## 7. Статус пунктов перед plan.yaml

- **Решено допущением:** `step_price=1`; metadata не добавляется в T-39.
- **Решено:** FORTS `margin_used=MoneyReserved`, cash=`AvailableCash`; maintenance остаётся MC-only.
- **Принятый временный долг:** open/closed counts маркируются account процесса до появления `account_id` в positions.
- **Решено:** один автор position size, `Set(0)`, unrealized, reconcile scope, bounded lazy reload, symbol policy,
  dashboard scope, freshness, account внутри SupervisorMetrics, политика дублей и публичный account label.
- **Решено:** поздний cleanup hook — `AccountReducer.Stop()` после дренирования. Retention — `365d`.

---

## Заключение

Архитектурное направление T-39 правильное:

- account stream — источник account-level фактов;
- `PositionBook` — источник per-robot held size;
- process-scoped account label соответствует модели «один процесс — один счёт»;
- гидрация, дедуп и очистка GaugeVec учтены хорошо.

После применения комментариев спецификация готова к формированию `plan.yaml`. Рекомендуемый статус:
**РЕШЕНИЯ СОГЛАСОВАНЫ**. `step_price=1`, single-account DB и single venue — явные ограничения; настоящая
DB-атрибуция account и универсальный step price оформляются последующими задачами.
