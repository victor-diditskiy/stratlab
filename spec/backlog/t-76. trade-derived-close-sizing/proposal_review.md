# Ревью постановки: размер закрытия по Trade facts (T-76)

Статус: NOT READY FOR REQUIREMENTS — уточнить полноту Trade facts и линейную точку close-size snapshot.
Дата: 2026-10-06.

## Итог

Выделение close sizing из T-58 логично: `ExecutedQuantity` описывает одну заявку, а Trade ledger хранит
позиционные исполнения. Текущий `closeSizeOfLocked` действительно вычисляет остаток по `finam_orders`.
При этом имеющаяся trade store сама по себе не доказывает полноту сделок, а текущая trade aggregation
классифицирует вход/выход через open order и один текущий close order. Предложенная T-76 формула требует
точнее определить coverage и конкурентный snapshot до перехода к requirements.

Проверка статическая; код, тесты и БД не запускались. Учтены постановки T-34, T-48, T-50, T-53A, T-58,
T-63, T-65 и T-69, а также trade store, PositionBook close path, trade apply и broker identity contract.

## Карта требований и кода

| Гарантия | Текущий путь | Наблюдаемый пробел | Что должна задать T-76 |
|---|---|---|---|
| Правильный остаток позиции | `onCloseSignal → closeSizeOfLocked → remainingOfLocked → fillBreakdown` | Источник — order fills, не trades | Расчёт по направленным Trade sizes, без fallback к order cumulative |
| Полный набор Trade facts | `TradeStore.FindByPositionID(accountID, positionID)` | Успешный query возвращает только уже сохранённые строки; пустой/неполный список не имеет completeness evidence | Связать текущий catch-up T-50, raw inbox/late attribution T-53A и unresolved/conflict состояния с условием допуска close |
| Учёт прошлых закрытий | `computeTradeLens` сравнивает order identity с `OpenOrderID` и одним `CloseOrderID` | Предыдущие close-order executions могут не классифицироваться, если у позиции появился другой текущий close ref | Определить все position-attributed Trade facts по стороне/направлению, включая несколько close attempts; неизвестные стороны/identity fail closed |
| Согласованный срез | close size читается после отпускания `segMu`; `ApplyTrade` коммитит trade перед `lockPosition` и затем делает apply | Между локальным чтением, поздним Trade insert/apply и dispatch может измениться наблюдаемый остаток | Назначить линейную точку/coverage evidence для размера и проверить взаимодействие с T-65 ordering и T-69 durable dispatch |

## Замечания

### SCR-76-001 — локальный TradeStore read не доказывает полноту

- Тип: пробел постановки и непокрытое допущение.
- Доказательства: `TradeStore.FindByPositionID` читает только строки `finam_trades`; успех или пустой результат
  не содержит времени/поколения catch-up. T-53A сохраняет raw trade и предусматривает late attribution,
  но unresolved fact ещё не входит в позиционную выборку. T-50 координирует GetTrades/catch-up и применение,
  не объявляя net reconciliation.
- Контрпример: broker trade уже исполнен, но ещё не доставлен/атрибутирован; PositionBook видит прежнюю
  сумму TradeStore и готовит close с завышенным остатком.
- Риск: HIGH для размера заявки; уверенность HIGH для недостаточности локального SELECT, условия гонки
  зависят от полноты брокерского catch-up протокола.
- Рекомендация: T-76 принимает только позиционный набор с явным результатом успешного current-generation
  catch-up и проверкой unresolved/conflict raw facts. Requirements должны определить источник freshness/
  completeness evidence и область блокировки. Не объявлять один успешный SQL query полным снимком.
- Статус: OPEN — evidence contract уточнить совместно с ранним T-50 и фазой A T-53.

### SCR-76-002 — классификация по одному текущему close OrderRef теряет предыдущие close executions

- Тип: пробел постановки; риск существующего кода для расширенного trade-derived расчёта.
- Доказательства: `computeTradeLens` в `internal/trading_robot/position/trade_apply.go` относит Trade к
  entry/exit через `p.OpenOrderID` и `p.CloseOrderID`. `TradeStore.FinamTrade` уже хранит `PositionID`, `Side`
  и decimal `Size`; `FindByPositionID` возвращает все сохранённые строки позиции.
- Контрпример: первая close attempt получает partial fill, terminal rejection возвращает позицию в open,
  позднее создаётся новый close order и его ref заменяет текущий. Если остаток продолжит использовать
  order-ref classification, Trade первой попытки может перестать учитываться.
- Риск: HIGH при нескольких закрывающих попытках; уверенность MEDIUM — сценарий зависит от допустимых
  переходов/персиста close ref, которые нужно проверить в требованиях T-65/T-69.
- Рекомендация: явно определить агрегат по всем Trades конкретного `account_id + position_id`, классифицируя
  по валидированной стороне, и отказ при неизвестной стороне/конфликтующей identity. Проверка обязана
  включать несколько close refs и replay.
- Статус: SPEC UPDATED; поведение нескольких attempts требует подтверждения в requirements.

### SCR-76-003 — нет определённой линейной точки для close-size snapshot

- Тип: пробел постановки / риск конкурентного изменения.
- Доказательства: `onCloseSignal` записывает pending под `segMu`, отпускает mutex и затем читает close size.
  `ApplyTrade` сохраняет новый Trade до захвата `lockPosition`; per-position lock используется позже для
  apply/recalc. Следовательно, текущая последовательность не задаёт атомарный срез Trade facts для close.
- Контрпример: размер прочитан, затем в store коммитится Trade исполнения прежней заявки, а close request
  отправляется со старым размером; дополнительная сериализация только post-insert apply этот commit не
  устраняет.
- Риск: HIGH для заявок, когда есть незавершённые/задержанные исполнения; уверенность HIGH по наблюдаемому
  порядку текущих вызовов.
- Рекомендация: определить допускающий dispatch snapshot через catch-up generation/watermark либо иной
  доказуемый протокол; согласовать локальную critical section с T-65, но не выполнять broker RPC под
  position lock. T-69 должен durable-save именно тот размер, к которому относится snapshot evidence.
- Статус: OPEN — совместный контракт T-50/T-65/T-69; не решать простой сменой источника на SQL query.

## Зависимости и остаточные решения

- T-53A необходим для durable intake/late attribution; T-50 необходим для текущего account catch-up/read
  поколения. Ни одна задача по текущему proposal не объявляет достаточный per-position completeness oracle;
  это надо нормативно согласовать, не смешивая с net watermark T-73.
- T-58 нужен для передачи вычисленного close quantity без потери decimal точности.
- T-65 задаёт position/order/trade/recovery ordering, но в своём proposal исключает изменение close size;
  линейную точку sizing надо определить как интеграционную обязанность, не менять его scope молча.
- T-69 сохраняет рассчитанный размер в durable attempt и dispatches его безопасно; до T-76 блокируется
  только integrated close-size acceptance, не общая реализация safe retry.
- T-48 использует общий close path. T-34 уже предоставляет TradeStore/apply основу; повторно их не создавать.

Открыто: какое broker/API evidence доказывает полный набор сделок на момент расчёта; блокирует ли
неразрешённый account-level raw trade все позиции или только доказанно затронутый scope; как передать
snapshot generation в durable attempt; какие направленные Trade side значения допустимы.
