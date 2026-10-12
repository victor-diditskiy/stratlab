# Proposal: Размер закрытия по фактам Trades (t-76)

Статус: BACKLOG / P0 — приоритет предложен по влиянию на корректность защитного закрытия.
Источник: SCR-58-008 из [ревью t-58](../t-58.%20decimal-filled-quantities/proposal_review.md).

## Проблема

`bookSegment.closeSizeOfLocked` получает остаток через `remainingOfLocked`, который выводит исполненный
объём из order fills. Но `ExecutedQuantity` — cumulative объём отдельной заявки, а исполненный объём
позиции определяется сохранёнными Trade facts. Order facts могут отставать от Trades, отсутствовать или
представлять другую картину при повторных/частичных исполнениях. Поэтому close request может получить
размер, не соответствующий подтверждённому объёму позиции.

## Результат

Размер close request рассчитывается из всех Trade facts, атрибутированных конкретным account/position:
сумма `Size` со стороной позиции минус сумма `Size` с противоположной стороной. Расчёт не ограничивается
`OpenOrderID` и одним текущим `CloseOrderID`: в остаток входят и исполнения предыдущих close attempts этой
позиции. Используется точная decimal арифметика. Cumulative order fill остаётся отдельным фактом заявки и
не является источником позиционного остатка.

Если Trade facts позиции нельзя надёжно прочитать или их полнота не подтверждена, система не отправляет
mutating close RPC и не подменяет результат order fills. Неположительный рассчитанный остаток также не
создаёт новую close заявку. Запрос размера и решение об отказе должны быть согласованы с применением
order/trade/recovery событий, чтобы stale read не породил лишний или неверно размеренный close.

## Требования к постановке

- Найти все entrypoints, создающие close request: live и deadline-triggered должны использовать один источник
  размера; recovery не должен синтезировать новую close заявку в обход этого пути.
- Читать Trade facts, принадлежащие конкретной позиции/счёту, с учётом account-scoped identity T-63.
- Классифицировать направленный объём по валидированной стороне каждого Trade fact; отсутствующая или
  противоречивая сторона и конфликт identity не считаются нулевым вкладом и приводят к отказу.
- Потреблять только срез, для которого catch-up T-50 и raw inbox/attribution T-53A дают достаточное
  evidence актуальности и полноты. Успешное чтение локального TradeStore само по себе не подтверждает, что
  отсутствующие сделки уже получены и атрибутированы.
- Не считать отсутствие локально атрибутированной сделки доказательством нулевого исполнения, если trade
  intake ещё не завершён или есть unresolved факт.
- При ошибке чтения, конфликте атрибуции или неподтверждённой полноте данных закрываться fail-closed:
  не отправлять close RPC; передавать диагностируемую причину вызывающему слою.
- Сохранять идемпотентность при replay и recovery: повторное применение Trade ID не меняет рассчитанный
  остаток повторно.
- Согласовать блокировку/ordering с T-65: close size формируется на согласованном срезе событий позиции;
  эта обязанность требует совместной приёмки, хотя размер close не входит в T-65.
- Передавать полученный точный размер по per-order decimal пути T-58 и сохранять его в durable attempt
  согласно T-69.
- Не вводить новые определения PnL, VWAP, комиссий, broker-net reconciliation, quantity units или retry.

## Приёмка

- При order fills, отличных от trade sums, close request содержит остаток, вычисленный только из Trades.
- Для long и short с частичными входными и выходными исполнениями итог соответствует разности направленных
  Trade sums; дробные количества не округляются и не усекаются.
- Сделки открытия и нескольких прежних close attempts одной позиции учитываются по Trade side и PositionID,
  даже если предыдущие close order refs не являются текущим `CloseOrderID`.
- Пустая или конфликтующая Trade side, незавершённый catch-up либо unresolved raw trade при недостаточном
  evidence полноты не трактуются как нулевое исполнение.
- Повторный trade/recovery replay не меняет остаток сверх одного применения каждого trade fact.
- Ошибка trade read, конфликт/неполнота attribution или unresolved trade, способный изменить остаток,
  предотвращает отправку close RPC и оставляет диагностируемое состояние для владельца reconciliation.
- Нулевой и отрицательный остаток не инициируют mutating close RPC.
- Одновременные close trigger и terminal order/trade events не обходят ordering-контракт T-65 и не порождают
  дополнительную заявку из stale размера.
- Deadline-triggered close T-48 использует тот же trade-derived путь размера; safe placement/retry остаётся
  ответственностью T-69.

## Зависимости и границы

- **Блокеры приёмки:** ранний catch-up/read coordinator T-50 нужен для применения текущего поколения
  order/trade facts; фаза A T-53 сохраняет trade до attribution и разрешает позднюю атрибуцию. Ни один из
  этих результатов по отдельности не является доказательством полноты: T-76 должен определить достаточное
  freshness/completeness evidence и отказ при unresolved facts. Per-order decimal путь T-58 сохраняет
  рассчитанное значение при передаче заявки; T-69 принимает его в durable placement attempt. Это блокирует
  интегрированную close-size приёмку T-69, но не его независимые open-placement/retry работы.
- **Контрактная координация:** T-65 задаёт ordering position/order/trade/recovery и исключает размер close
  из своего scope. Совместная интеграция должна подтвердить согласованный срез Trade facts.
- **Транзитивно:** T-48 использует обычный close путь через T-69 и потому получает единый sizing. T-63
  предоставляет account-scoped trade identity для T-53 и T-69; отдельное ребро к T-76 не требуется,
  так как оно транзитивно через T-53.
- **Уже поставленная основа:** T-34 реализовала trade stream/store/apply и trade-derived агрегаты; T-76
  использует этот ledger и не дублирует его. T-53 дополняет его lossless raw intake до attribution.
- **Не входит:** per-order cumulative fill semantics (T-58), raw inbox schema и attribution resolver (T-53),
  event ordering и terminal state transitions (T-65), durable attempt/outcome/retry (T-69), deadline policy
  (T-48), net-position reconciliation (T-73), комиссии и PnL.

### Распределение ответственности и межзадачные связи

| Задача | Что предоставляет или проверяет для T-76 | Что остаётся вне её ответственности |
|---|---|---|
| [T-50](../t-50.%20net-position-reconciliation/proposal.md) | Catch-up/read текущего поколения и coverage evidence для полученных order/trade facts | Решение, достаточно ли evidence для close конкретной позиции; coverage объёма само по себе не доказывает точный состав Trades |
| [T-53](../t-53.%20commission-external-trades/proposal.md) | Lossless raw Trade intake, состояния `unresolved`/`external`, arbitration и поздняя атрибуция; handoff доказанных фактов и статуса атрибуции | Правило допуска close и размер блокируемого close scope |
| [T-58](../t-58.%20decimal-filled-quantities/proposal.md) | Точная decimal-передача количества одной заявки | Источник позиционного остатка: cumulative fill заявки не заменяет сумму Trade facts |
| [T-63](../t-63.%20account-identity-scoping/proposal.md) | Account-scoped identity для различения фактов разных счетов | Вычисление close size и полнота Trade snapshot |
| [T-65](../../t-65.%20close-order-stream-race/proposal.md) | Порядок применения position/order/trade/recovery событий и общий keyed position lock | Расчёт остатка из Trades; интеграция должна отдельно подтвердить атомарность snapshot и close decision |
| [T-69](../t-69.%20durable-placement-attempts/proposal.md) | Сохранение рассчитанного количества в durable placement attempt и безопасная отправка | Выбор источника количества и его полнота; close-size интеграция блокирует только соответствующую приёмку T-69 |
| [T-48](../t-48.%20independent-close-deadline-guard/proposal.md) | Deadline trigger, проходящий через общий close path | Отдельный алгоритм sizing |
| [T-73](../t-73.%20net-position-reconciliation/proposal.md) | Сверка локальной книги с broker net и watermark в своей области | Доказательство полноты position-attributed Trade facts для close; net watermark не подменяет Trade attribution |
| T-34 | Уже поставленные Trade store/apply и Trade-derived агрегаты как основа | Повторное создание ledger или его intake в T-76 |

T-53 различает `unresolved`, `external` и доказанную атрибуцию. `external` подтверждает внешнее
происхождение и отсутствие эффекта на robot book, но само по себе не доказывает, что Trade не меняет
остаток уже открытой локальной позиции. Поэтому T-76 должен получать эти состояния как явные факты и
определять consumer policy, не угадывая PositionID или связь по ордеру. T-50 coverage с допуском
расхождения `0.01%` относится к объёму catch-up и само по себе не подтверждает точный состав Trade facts.

Кандидат на безопасное поведение при unresolved Trade — блокировать close для позиций того же account и
instrument, которые факт способен затронуть; если затрагиваемый scope нельзя надёжно ограничить, расширить
блокировку. Это пока рекомендация для обсуждения, а не утверждённое требование. Требуется решить, какие
evidence позволяют сузить блокировку, как освобождать её после разрешения атрибуции и как передавать
диагностируемую причину. Решение принадлежит T-76; T-53 предоставляет факты и evidence, а общий порядок
событий и lock согласуются с T-65.

## Открытые вопросы для requirements

- Как определить полноту trade snapshot для позиции до close: какие cursor/watermark и account freshness
  evidence достаточны, и кто владеет блокировкой close при catch-up?
- Какой close scope блокировать при unresolved/external trade, если точная attribution невозможна: только
  доказанно затронутую позицию, все позиции account+instrument или более широкий scope при недостатке
  evidence? Также определить условие снятия блокировки после late attribution. Рекомендация выше не
  утверждена; решение ожидается на этапе requirements.
- Какое поведение требуется для ручного/внешнего закрытия, которое отражено в account Trades, но не имеет
  локальной позиции?

См. [ревью постановки](proposal_review.md): полнота Trade facts, классификация нескольких close attempts
и линейная точка close-size snapshot должны быть уточнены до готовности требований.
