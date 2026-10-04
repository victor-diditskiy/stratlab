# Proposal: Комиссии, внешние сделки и поздняя атрибуция (t-53)

Статус: BACKLOG / PROPOSAL / EARLY LOSSLESS SLICE PRIORITIZED BY T-65.

## Что нужно сделать

Дополнить реализованный в t-34 trade-контур полным account-level журналом брокерских сделок до
атрибуции, quarantine для внешних/неразрешённых сделок, повторяемой поздней атрибуцией и доказуемым
учётом фактических комиссий. На этой основе разделить gross и net PnL.

Инцидент t-65 подтвердил, что lossless intake нельзя ждать до полной реализации комиссий: broker trade
может прийти до сохранения локального order, иметь пустой comment и быть необратимо отброшен текущим
handler как external. Поэтому задача поставляется фазами с отдельно принимаемым ранним срезом.

## Декомпозиция поставки

### Фаза A — lossless trade intake и late attribution

Первая фаза включает только R1–R3 и необходимую часть R6:

- durable/idempotent raw inbox до любой попытки attribution;
- состояния `unresolved`, `external`, `conflict`, `attributed` с audit evidence;
- resolver по появившемуся order/comment evidence, catch-up и replay;
- exactly-once effect для существующих `finam_trades`, VWAP/PnL и `PositionBook` apply;
- метрики возраста inbox и количества unresolved/external/conflict/late-attributed facts.

Фаза A самостоятельно принимается и выкатывается после необходимых account-scoped keys/evidence t-63.
Она не ждёт исследования источника комиссии, allocation rules или net PnL. Для инцидента t-65 обязателен
детерминированный тест: trade с пустым comment приходит до `CreateOrder`, сохраняется unresolved, после
появления order атрибутируется и применяется ровно один раз, включая replay после crash boundary.

### Фаза B — фактические комиссии

После стабилизации raw ledger реализуется R4 и commission-часть R6: подтверждается источник брокерских
комиссий, сохраняются transaction facts, выполняется replay-safe allocation и quarantine нерешённых
комиссий.

### Фаза C — net PnL

Последняя фаза реализует R5 и оставшуюся наблюдаемость: gross сохраняет прежний смысл, net публикуется
только при достаточной полноте commission/FX evidence.

Такой порядок не меняет конечный scope t-53, но снимает внутреннюю связность между lossless safety и
финансовой аналитикой: Фаза A устраняет подтверждённую потерю событий, Фазы B–C добавляют комиссии и net.

## Связь с t-65 и граница ответственности

T-65 и t-53 закрывают разные дефекты одного наблюдаемого эпизода:

- t-65 владеет ordering position status, terminal cleanup и защитой от false critical-stop;
- t-53 владеет сохранением broker trade до attribution и поздним resolver;
- t-53 не переводит position status в `closed` вместо существующего order stream/reconciliation;
- t-65 не добавляет raw inbox, миграции trade ledger или временный retry-cache.

Плюс разделения — t-65 можно выпустить без миграций и зависимости от t-63, а Фазу A t-53 проверить как
durable replayable контур. Минус — между двумя поставками позиция закрывается корректно, но trade lens
ещё может остаться неполной; этот residual risk должен быть виден оператору и не считаться исправленным.

## Что уже реализовано и не входит повторно

t-34 уже добавила:

- TradeStream и recovery;
- `finam_trades` с идемпотентным сохранением известных брокерских исполнений;
- attribution `order_id → finam_orders.comment → robot/position/side`;
- decimal quantities/prices, VWAP, gross profit и slippage;
- применение trades к `PositionBook` и восстановление после рестарта.

T-53 не переписывает этот путь и не ставит заново задачу «атрибутировать fills». Остаточная проблема —
сделки счёта, которые нельзя связать с уже известным локальным order, и комиссии, отсутствующие в trade
event либо ещё не подтверждённые брокером.

## Требования

### R1. Raw account trade inbox

- Каждый broker trade сначала идемпотентно сохраняется как account-level fact, затем проходит attribution.
- Уникальность определяется стабильным broker trade ID в scope account; если контракт API иной, ключ
  фиксируется по документации и тестируется.
- Этот контракт потребляет account-scoped finam_orders/finam_trades из
  [t-63, R7](../../t-63.%20account-identity-scoping/proposal.md): по принятому D3 миграция account/ключей,
  lookup/write/dedup и dual-ID корреляция известных заявок/исполнений принадлежат t-63.
  T-53 не дублирует этот этап, а расширяет хранение raw inbox и внешними/неразрешёнными фактами;
  приёмка изоляции нескольких счетов в общей БД не ждёт полного t-53.
- T-63 сохраняет раннее доказанное соответствие order IDs, даже если stream опередил persistOrder.
  Фаза A t-53 использует его для late attribution; оно не заменяет сохранение raw trade, пришедшего
  до order без пригодного evidence. T-65 по-прежнему владеет status ordering/terminal cleanup.
- Raw fact содержит account, instrument, order ID, side, quantity, price, broker time, receive time,
  connection generation и исходный нормализованный payload/версию схемы.
- Ошибка attribution не приводит к потере события и не останавливает обработку следующих trades.
- Live stream, catch-up и replay используют один upsert/apply contract.

### R2. External/unattributed quarantine

- Состояния attribution различают минимум `attributed`, `external`, `unresolved`, `conflict`.
- Отсутствие локального order/comment не является поводом молча отбросить trade или назначить его роботу.
- Внешняя/ручная сделка остаётся account-level fact, участвует в t-50/t-52 и блокирует опасное открытие
  через reconciliation, но не меняет произвольный robot `PositionBook`.
- Конфликт нескольких кандидатов не разрешается эвристикой без аудита.
- Конфликт содержимого известной сделки из t-63 (тот же ключ, но иные существенные поля) не считается
  успешным replay и не перезаписывает finam_trades. Используется состояние conflict с evidence;
  автоматическое принятие брокерских исправлений и пересчёт под видом дубля не вводятся.

### R3. Поздняя атрибуция

- После появления order/catch-up выполняется повторный resolver: сначала точный broker order ID, затем
  валидированная comment-корреляция `robotID:positionID:side`.
- Переход attribution монотонен и аудируем: хранится прежнее/новое состояние, evidence и версия resolver.
- Повторный replay не дублирует trade apply, VWAP или PnL. Конфликт с уже применённой атрибуцией требует
  fail-closed диагностики, а не тихого переноса между роботами.
- Для `placement_unknown` используется attempt identity/evidence t-58.
- Назначение legacy-сироте account=1993176 в t-63 не означает её атрибуцию роботу. Чтение/точный no-op
  повтор существующей строки — контракт t-63; изменение связей требует evidence и аудита resolver
  этой задачи, не обхода проверок родителей через входной флаг legacy.

### R4. Фактические комиссии

- До реализации проверить, какой Finam API предоставляет окончательные комиссии: transaction history
  (`GetTransactions`) либо другой документированный источник. Наличие комиссии нельзя предполагать по
  trade event и нельзя заменять расчётным тарифом без отдельного явно названного estimate.
- Комиссия сохраняется как broker fact с currency, временем, transaction ID и связью с trade/order, когда
  она доказана.
- Если одна transaction-комиссия относится к нескольким fills, правило распределения детерминировано,
  сохраняет исходную сумму и устойчиво к replay/округлению.
- Непривязанная комиссия остаётся unresolved на account level; нулевая комиссия не подставляется.

### R5. Gross и net PnL

- Существующий результат t-34 явно называется gross PnL.
- Net PnL вычисляется только из gross PnL и подтверждённых комиссий/сборов в согласованной валюте.
- Неизвестная комиссия или FX делает net PnL unknown/partial, а не равным gross.
- Миграция существующих полей и dashboards должна исключить ретроспективную смену смысла `profit` без
  версии/пояснения.

### R6. Наблюдаемость

- Метрики: возраст raw inbox, unresolved/external/conflict trades, поздние успешные attribution,
  unresolved commissions и gross/net completeness.
- Логи связывают account/trade/order/robot/position, но broker IDs и transaction IDs не являются labels.
- Доступен операторский отчёт по quarantine и причине, почему факт не применён к книге робота.

## Проверки и критерий приёмки

- Trade приходит раньше order: сохраняется raw, затем атрибутируется один раз после catch-up.
- Trade без локальной метки не теряется, не меняет чужую позицию и виден как external/unresolved.
- Повтор live/recovery не дублирует trade, VWAP, gross PnL или комиссию.
- Конфликтующие order/comment evidence переводят запись в conflict.
- Подтверждённая комиссия связывается с fill; сумма allocations равна broker transaction amount.
- Комиссия появляется позже закрытия позиции: net PnL обновляется идемпотентно, gross не меняется.
- Нет источника комиссии: net PnL остаётся unknown/partial.
- External trade участвует в account lifecycle t-52 и вызывает mismatch t-50.

## Зависимости и границы

- t-63 — account-scoped persistence известных orders/trades, включая миграцию и dual-ID корреляцию.
- t-34 — готовая основа trade apply/VWAP/gross PnL; её функциональность не дублируется.
- t-50 — net-position reconciliation; t-52 — account lifecycle из полного raw ledger.
- t-58 предоставляет устойчивую identity попытки для ambiguous placement.
- t-59 потребляет канонические fills для risk-reservation accounting, но не зависит от расчёта PnL.
- Не входят тарифный калькулятор, автоматическое распределение внешних сделок, корректирующие заявки и
  универсальный accounting ledger за пределами этого микросервиса.

## Сложность

Высокая: требуется сохранить необработанные broker facts, обеспечить replay-safe позднюю атрибуцию и
подтвердить реальный источник комиссий до обещания net PnL.
