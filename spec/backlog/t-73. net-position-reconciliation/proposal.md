# Proposal: Net-position сверка и watermark broker/local состояния (t-73)

Статус: BACKLOG / PROPOSAL. Приоритет: P1 — согласованность счёта и fail-closed risk gate.

## Что нужно сделать

Реализовать периодическую сверку суммарных открытых книг роботов с агрегатной broker net-позицией
по `(account, instrument)`, state machine результата и read-only резолв расхождений. Результат предоставляет
`net_position_reconciled` для общего `TradingGate`: unknown, stale или mismatch блокируют новые открытия,
но не запускают автоматические корректирующие сделки и не мешают доказанно risk-reducing close.

T-73 владеет замечаниями 6 и 10 анализа t-36: строгая net-сверка и временный режим имеют совместимые
критерии, а watermark доказывает какие локальные исполнения уже отражены broker snapshot. Успешный
account catch-up сам по себе не означает готовности этого net gate.

## Зачем это нужно

Атрибуция по метке работает на уровне отдельных заявок/филлов, но брокер видит агрегатную позицию счёта.
Потерянный/недописанный fill, ручная сделка, fill без метки или встречные сделки разных роботов могут
создать тихий дрейф между локальными книгами и broker net. Без net-level сверки это расхождение
не обнаруживается, а локальный PnL и риск перестают описывать состояние счёта.

## Критерий приёмки

Каждое расхождение Σ открытых книг роботов ↔ broker net обнаруживается в заданный интервал и переводит
затронутый account/instrument в диагностируемый fail-closed state. `reconciled` выдаётся только для
свежих сопоставимых данных; unknown/stale не трактуется как совпадение. Gate открывается повторно только
после новой успешной сверки. Каждый результат содержит проверяемую границу покрытия broker snapshot
локальными фактами; fill не учитывается дважды и не исчезает при любом порядке событий. Невозможность
доказать сопоставимость не даёт `reconciled`.

## Что уже есть в коде (инвентаризация — НЕ переписывать)
Важно: **order/fill-level реконсиляция уже реализована** (t-30, t-31, t-32). Не путать уровни:
- **order/fill-level (есть):** OrderStreamHandler + `ApplyOrderState` применяют филлы/статусы в ядро
  `PositionBook` **по метке** `robotID:positionID:side` (write-through `filled_quantity`); гейт
  `reconciled[symbol]` блокирует open/close пока символ не сведён (`not_reconciled` режект); при потере
  стрима (onLost) гейт ре-армится и сделан catch-up через `GetOrders` с ограниченным retry. Это закрывает
  рассинхроны, порождённые событиями заявок/филлов с меткой.
- **net-position-level (НЕТ):** `t-35` уже даёт нормализованные broker positions в `AccountState`,
  но сверки агрегатной позиции счёта с суммой книг нет. Нет периодического сравнения, state machine
  результата, freshness/version контракта для сверки и политики резолва дрейфа.

## Что реализовать (дельты — ядро; протекции вынесены в t-51)

T-73 сконцентрирована на **ядре net-position-level контура**. Протекции сверки (recent order protection,
in-flight resolution, exception isolation, targeted query, консистентность partial-fill входа) вынесены в
отдельную задачу **t-51. reconciliation-protections**; lifecycle-based анализ — в **t-52**.

**T1 — типизированный источник broker net.** Переиспользовать `AccountState.Positions` из t-35 через
узкий read API с `account_id`, state version, временем последнего валидного broker frame и connection
generation. Гидратированный snapshot после рестарта не считается live-подтверждением до нового кадра.
`AccountReducer` предоставляет snapshot через typed read API t-50 ([контракт](../../t-50.%20net-position-reconciliation/proposal.md#account-state-read)). Отдельный параллельный
`GetPositions`/`GetPortfolio` источник без доказанной необходимости не создавать.

**T2 — периодическая сверка Σ книг == broker-net.** Планировщик: для каждого активного (account, symbol)
signed Σ фактически исполненных остатков книг роботов (`RobotID`-сегрегация из `finam_positions` и
канонический filled quantity) vs signed broker-net; расхождение → состояние mismatch. `opening`,
`closing`, partial fill и незавершённые заявки не должны создавать ложное совпадение или двойной учёт.
Gross exposure сверкой net не доказывается и остаётся ответственностью t-36.

**T3 — state machine и freshness.** Минимальные состояния: `unknown`, `checking`, `reconciled`,
`mismatch`, `stale`. Результат содержит account/symbol, local signed quantity, broker signed quantity,
delta, account-state version/generation и время проверки. Потеря/смена поколения account stream,
истечение freshness или ошибка чтения переводят результат в fail-closed состояние; последний успешный
результат не остаётся зелёным бессрочно.

**T4 — интеграция с TradingGate.** T-73 публикует `net_position_reconciled` по `(account, symbol)`.
T-36 и другие open-path потребители читают gate синхронно перед side effect. Mismatch/stale/unknown
блокируют open. Close не блокируется только этим gate, но сохраняет собственные order/placement guards.
Gate возвращается в reconciled исключительно после свежей успешной проверки.

**T5 — наблюдаемость и read-only резолв.** Метрики discrepancy/check duration/last success/state age,
структурированный лог-аудит с account/symbol/local/broker/delta/version. Первая версия только блокирует
open и сигнализирует; не переписывает книги и не создаёт компенсирующие сделки автоматически.

## Семантика сравнения

- Сравнивается signed quantity в единицах broker instrument; BUY/long положителен, SELL/short отрицателен.
- Перед сравнением должны быть согласованы symbol/instrument identity, quantity units и дробная точность;
  `IntPart()` и неявное округление запрещены.
- Broker net способен скрыть встречный gross разных роботов. Совпадение net является необходимым, но не
  достаточным условием соблюдения risk-limit; t-36 отдельно считает gross.
- Внешняя/ручная позиция проявляется как delta и блокирует open до операторского решения или
  формализованной атрибуции; молча распределять её между роботами запрещено.
- Одновременные broker frame и локальные fill-события могут приходить в любом порядке. Протокол t-51
  использует границу согласованности t-73: in-flight окно не даёт ложного mismatch, но его истечение
  само по себе не превращает длительный drift в reconciled.

<a id="broker-local-watermark"></a>

## Watermark: согласование broker snapshot и локального provisional-state

### Проблема и инвариант

Штатный порядок событий может быть таким:

```text
reservation = 100
broker AccountState уже включает fill = 40
локальный order/trade consumer ещё не применил fill
```

Сумма `broker_exposure + local_reservations` даст 140 вместо 40 подтверждённого исполнения и 60
неисполненного резерва. При обратном порядке локальный fill уже известен, но broker snapshot ещё
старый. Выбор `max(local, broker)` не решает случай нескольких заявок, внешних сделок и встречных
позиций. Этот пример описывает объём при одинаковой valuation; broker net не становится gross.

Watermark — проверяемая граница покрытия: какие конкретные исполнения/cumulative filled quantities
учтены в данном broker snapshot, какие локальные факты ещё не покрыты, а какие пока невозможно
сопоставить. Каждый факт учитывается один раз. До установления границы состояние остаётся
`unknown/checking`, а при доказанном расхождении сопоставимых данных — `mismatch`.

### Контракт согласованности

- Результат связывает `account_id`, instrument identity, broker snapshot version, connection
  generation, время приёма валидного кадра и версию локальных применённых фактов.
- Корреляция включает intent/attempt/order/trade IDs и канонические cumulative filled quantities.
  Представление покрытия (sequence, набор IDs или эквивалентная модель) выбирается в requirements;
  один timestamp без доказанной связи событий не является watermark.
- Локальный `account_events.seq` из t-35 нумерует сохранённые изменённые состояния. Он не является
  общей последовательностью broker account/order/trade streams и не доказывает включение fill.
- Проверить реальные гарантии API: предоставляет ли брокер sequence/cursor или иной признак покрытия.
  Если общей последовательности нет, определить способ подтверждения согласованного среза через
  доступные факты/адресную сверку. Отсутствующие гарантии не заменяются сравнением времени получения
  или ожиданием фиксированного grace-периода.
- Одно равенство net без корреляции незавершённых действий не доказывает покрытие: встречные исполнения
  могут взаимно обнулиться. Внешние/ручные сделки не приписываются локальным intent для достижения
  формального совпадения.
- Order cumulative и отдельные trade events могут описывать один fill. Они сверяются по каноническим
  идентификаторам/объёмам, а не суммируются как независимые исполнения.

### Применение и восстановление

- Если broker frame пришёл раньше локального fill, сохраняется неподтверждённая корреляция; полный
  резерв не складывается с тем же исполнением как с независимой экспозицией. До получения достаточных
  фактов gate не открывается, capacity не освобождается по одному движению broker net.
- Если локальный fill пришёл раньше broker frame, локальное исполнение сохраняется как ещё не
  покрытое broker snapshot; старый snapshot не отменяет этот факт и не освобождает занятый риск.
- T-73 публикует неизменяемый согласованный результат с идентификатором/версией среза и доказательством
  покрытия. T-59 связывает с ним версии confirmed/unfilled accounting. При чтении t-36 нельзя смешивать
  broker frame одной версии, локальные факты другой и произвольный текущий остаток reservation.
- Перед reserve t-36 проверяет актуальность связанных версий в своём протоколе атомарности. Изменение
  фактов после сверки требует повторной проверки; старый boolean `reconciled=true` недостаточен.
- Повторы и запоздавшие события не регрессируют покрытие внутри поколения. После reconnect/generation
  change или рестарта старый watermark не используется для допуска open без нового подтверждения.
- Доказательства покрытия должны восстанавливаться из постоянных фактов либо сверка строится заново
  при закрытом open-gate. Process-local watermark не является основанием освобождения capacity.
- Если покрытие установить нельзя, open остаётся fail-closed. Возможная консервативная оценка требует
  отдельного доказательства верхней границы и не подменяет строгую приёмку t-36.

### Границы ответственности

- T-73 владеет корреляцией broker/local, watermark, сопоставимостью срезов и `net_position_reconciled`.
- [T-59](../t-59.%20partial-fill-reservation-accounting/proposal.md) владеет постоянной бухгалтерией
  confirmed/unfilled/released и её транзакционными переходами. T-73 не изменяет reservation capacity.
- [T-36](../../t-36.%20aggregate-risk-limits/proposal.md) владеет gross valuation, лимитами и первичным
  `check + reserve`; согласованный broker net не заменяет gross встречных позиций.
- [T-51](../t-51.%20reconciliation-protections/proposal.md) предоставляет протекции и механизмы сверки,
  но не вводит альтернативный watermark или собственное условие доказанного покрытия.
- [T-69](../t-69.%20durable-placement-attempts/proposal.md) разрешает неопределённый исход конкретной попытки;
  совпадение net или продвижение watermark само по себе не разрешает retry/release unknown-заявки.

## Проверки

- Равные signed local sum и свежий broker net дают `reconciled` для точной account-state version.
- Long и short разных роботов взаимно netting-уются для сверки, но не уменьшают gross t-36.
- Ручная broker-сделка создаёт mismatch и блокирует новое открытие.
- Потерянный локальный fill создаёт mismatch; повторное применение/recovery возвращает reconciled.
- Stale snapshot, рестарт до первого live frame и смена connection generation блокируют open.
- Partial fill и cancel в обоих порядках не создают устойчивого ложного совпадения.
- Mismatch не блокирует доказанно risk-reducing close и не запускает автоматическую сделку.
- После mismatch один старый успешный результат не открывает gate; нужна новая свежая сверка.
- Reserve 100, broker snapshot с fill 40 раньше локального fill: до доказанной корреляции open закрыт;
  после согласования учитываются confirmed 40 и unfilled 60, без суммы 140 и ложного свободного остатка.
- Локальный fill 40 раньше broker snapshot: старый broker net не отменяет fill; после догонки результат
  совпадает с предыдущим сценарием.
- Несколько заявок и встречные fills сохраняют gross в t-36 даже при нулевом broker net;
  `max(local, broker)` и равенство net не принимаются за доказательство покрытия.
- Live order cumulative, trade events и recovery приходят с дублями и в любом порядке: один fill
  попадает в покрытие ровно один раз.
- Внешняя сделка и локальный fill в одном account frame не дают ложной атрибуции и `reconciled`.
- Дедуп account frames и локальный `seq` не имитируют broker watermark. Если API не позволяет доказать
  покрытие, истечение grace/TTL не открывает gate.
- Crash/restart, смена поколения и поздний кадр старого поколения не возвращают старый зелёный gate.
- Изменение версии локального accounting между чтением сверки и reserve обнаруживается t-36;
  несогласованный набор версий не используется для допуска открытия.

## Сложность
Средняя–высокая. Источник broker positions уже появился в t-35, но корректность требует freshness,
version/generation, согласования единиц, защиты in-flight окон и безопасной интеграции с TradingGate.

## Зависимости

- **t-50** предоставляет process-level catch-up, canonical typed account-state read API и freshness
  evidence; его ранний результат нужен для построения net-среза, но не выполняет сравнение.
- **t-35** предоставляет canonical `AccountState` и broker positions.
- **t-63** предоставляет account-scoped локальные позиции и identity.
- **t-58** предоставляет точные canonical filled quantities для сопоставления.
- **t-62** фиксирует canonical instrument identity и broker quantity units.
- **t-41** предоставляет transport/auth lifecycle и generation; net результат привязан к актуальной
  generation, но t-73 не владеет transport retry.
- **t-51** предоставляет causal/grace, targeted protection и isolation mechanisms поверх net-контура.
- **t-69** разрешает конкретный `placement_unknown`; совпадение net само по себе не разрешает retry/release.
- **t-78** может предоставлять сохранённые order inventory/state observations как дополнительный coverage evidence.
  Они не заменяют Trade facts и не доказывают fill, broker net или watermark; T-73 координируется с этим ledger,
  но не зависит от завершения поздней robot/position attribution T-78.
- **t-52** потребляет net результат для lifecycle analysis.
- **t-59** связывает reservation accounting с watermark coverage; t-73 не изменяет risk capacity.
- **t-36** потребляет `net_position_reconciled` как обязательный open gate и проверяет согласованность
  версий перед atomic reserve.

Проектируется после инвентаризации существующего order-level потока синхронизации, не дублируя его.

## Вне t-73

Transport/auth lifecycle — t-41; account catch-up и typed reader/freshness — t-50; order/fill protections — t-51;
placement outcome — t-69; account position lifecycle — t-52; reservation accounting — t-59; gross valuation,
лимиты и admission — t-36.

## Границы

Не переписывать существующий order/fill-level контур и reconciled gate. Не вводить новые таблицы без
необходимости. Первая версия сигнализирует и закрывает open gate при дрейфе; автоматические срочные
закрытия и иные корректирующие сделки не выполняются.
