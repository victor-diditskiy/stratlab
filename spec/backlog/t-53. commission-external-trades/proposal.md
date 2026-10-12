# Proposal: Внешние сделки и поздняя атрибуция (t-53)

Статус: BACKLOG / PROPOSAL / EARLY LOSSLESS SLICE; приоритет P1 предложен по инциденту, зафиксированному в T-65.

## Что нужно сделать

Дополнить реализованный в t-34 trade-контур полным account-level журналом брокерских сделок до
атрибуции, quarantine для внешних/неразрешённых сделок и повторяемой поздней атрибуцией. Фактические
комиссии и разделение gross/net PnL вынесены в отдельную задачу [t-77](../t-77.%20broker-commissions-net-pnl/proposal.md).

Диагностика T-65 зафиксировала порядок, при котором broker trade может прийти до сохранения локального
order и не иметь пригодного comment. Текущий обработчик основного checkout такой факт не сохраняет.
T-65 интегрирована и исправляет ordering/terminal cleanup, но не сохраняет raw account-level trade fact. Поэтому задача поставляется фазами с отдельно
принимаемым ранним срезом.

## Декомпозиция поставки

### Фаза A — lossless trade intake и late attribution

Фаза A включает требования R1–R3 и наблюдаемость R4:

- durable/idempotent raw inbox до любой попытки attribution;
- состояния `unresolved`, `external`, `conflict`, `attributed` с audit evidence;
- resolver по появившемуся order/comment evidence, catch-up и replay;
- атомарная сериализация конкурентной attribution по account/trade identity; уже зафиксированный
  T-34 apply остаётся идемпотентным при совместимом повторе; доступные partial/unknown outcomes
  между attribution и apply логируются, а crash-safe восстановление вынесено в T-79;
- метрики возраста inbox и количества unresolved/external/conflict/late-attributed facts.

Фаза A самостоятельно принимается и выкатывается поверх готовых account-scoped keys/evidence t-63.
Она не ждёт исследования источника комиссии, allocation rules или net PnL. Для инцидента t-65 обязателен
детерминированный тест: trade с пустым comment приходит до `CreateOrder`, сохраняется unresolved,
после появления order один resolver выигрывает атомарный арбитраж, а совместимый replay не запускает
второй concurrent apply; обнаружимые partial/unknown apply outcomes попадают в структурированные логи.
Crash-safe exactly-once recovery на всех границах проверяется отдельно в T-79.

Решение коррекции COR-001 от 2026-10-08: для resolver выбран простой атомарный арбитраж;
строгая crash-safe связь attribution/apply вынесена в отдельную T-79.

Фазы B–C (фактические комиссии и финансовый net PnL) выделены в t-77. Фаза A самостоятельно
устраняет подтверждённую потерю trade facts и не ждёт финансовой аналитики.

## Владельцы постоянных обязанностей и дельта T-53

T-53 может затрагивать несколько доменов, но не дублирует их постоянные обязанности:

- `trade-accounting` — новая дельта raw account intake, quarantine и late attribution; текущие
  trade apply, VWAP и gross PnL остаются у `trade-accounting` по [r01](../../contracts/trade-accounting/r01.md);
- `identity` — account scope, typed broker identity, trade replay и content conflict по
  [r01](../../contracts/identity/r01.md); T-53 использует эти правила и меняет их только через явно
  выделенную дельту;
- `order-management` — order evidence и placement outcomes по [r01](../../contracts/order-management/r01.md);
- `account-reconciliation` — catch-up completeness и process result по [r01](../../contracts/account-reconciliation/r01.md);
- `position-lifecycle` — PositionBook transitions и позиционные эффекты по [r01](../../contracts/position-lifecycle/r01.md);
- `observability` — общие правила метрик, labels и operator signals; T-53 добавляет только свои
  события диагностики partial/unknown attribution/apply.

Требование сохранять raw trade до attribution является новой дельтой и расходится с текущим
`TRADES-REQ-001`, где неразрешимый trade не создаёт trade row. Это фиксируется как `CODE_DIFF`/GAP
до реализации, а не объявляется уже действующим контрактом. T-53 task-local REQ/AC/CON описывают
только эту дельту и её handoff; действующие обязанности соседних доменов адресуются ссылками на r01.

Решение по F-002: `external` допускается только при наличии `source`, `actor`, `time` и `reason`;
минимальный контракт не вводит ролевой каталог. Решение по F-003: generation/provenance является
account-scoped и создаётся локальным coordinator для `live`, `catch-up` и `replay`; stale и legacy
события не получают silent success. Эти решения требуют независимой проверки SPEC-003.

## Связь с t-65 и граница ответственности

T-65 и t-53 адресуют разные дефекты одного эпизода. T-65 интегрирована; её результат
и проверки описаны в `spec/t-65. close-order-stream-race/final-verification.md`:

- t-65 владеет ordering position status, terminal cleanup и защитой от false critical-stop;
- t-53 владеет сохранением broker trade до attribution и поздним resolver;
- t-53 не переводит position status в `closed` вместо существующего order stream/reconciliation;
- t-65 не добавляет raw inbox, миграции trade ledger или временный retry-cache.

Разделение позволяет независимо принять исправление ordering в T-65 и durable replayable контур Фазы A
T-53. До реализации соответствующей поставки raw trade facts могут оставаться неполными; успешное
завершение одной задачи не считается устранением обязанности другой.

## Что уже реализовано и не входит повторно

t-34 уже добавила:

- TradeStream и recovery;
- `finam_trades` с идемпотентным сохранением известных брокерских исполнений;
- attribution `order_id → finam_orders.comment → robot/position/side`;
- decimal quantities/prices, VWAP, gross profit и slippage;
- применение trades к `PositionBook` и восстановление после рестарта.

T-53 не переписывает известный-trade apply и не ставит заново задачу «атрибутировать fills». Остаточная
проблема — сохранение факта счёта до атрибуции и его последующее разрешение, включая сделки, которые
нельзя связать с уже известным локальным order. Комиссии, отсутствующие в trade event либо ещё не
подтверждённые брокером, принадлежат t-77.

### Проверенное исходное состояние кода и зависимостей (2026-10-08)

- [T-34](../../archive/t-34.%20trade-stream-metrics/final-verification.md) завершена: существуют
  TradeStream/recovery и идемпотентный apply известных исполнений, VWAP, gross PnL и PositionBook effects.
- [T-63](../t-63.%20account-identity-scoping/final-verification.md) завершена. Account-scoped ключи,
  typed order identity, evidence и content-aware отказ при конфликтующем повторе уже принадлежат
  хранилищу; T-53 использует этот контракт и не повторяет его миграцию.
- [T-78](../t-78.%20account-order-ledger/proposal.md) предлагается как отдельный account-order ledger. Он
  может дать позднему trade resolver сохранённое order/comment/attempt evidence, но raw trade intake и
  сохранение самих сделок остаются независимыми обязанностями T-53 и не ждут T-78.
- В текущем [ApplyTrade](../../../internal/trading_robot/position/trade_apply.go) атрибуция
  выполняется до сохранения нового исполнения. Если resolver не даёт пригодной canonical identity и
  позиции, код увеличивает метрику rejected-external и возвращает outcome unattributed, не сохраняя
  account-level trade fact. Узкий orphan-replay путь допускает уже доказанную identity, но не сохраняет
  произвольные неизвестные события. Raw inbox, состояния quarantine и late resolver остаются реальной
  незакрытой дельтой.
- Разрешённые известные исполнения записываются в finam_trades через account-scoped
  [TradeStore.InsertOutcome](../../../internal/store/finam_trade.go), с проверкой canonical content и
  replay/conflict outcomes. Это сохраняет текущий exactly-once базовый путь, но не является raw ledger
  для неатрибутированных facts.
- [T-69](../t-69.%20durable-placement-attempts/verification.md) пока BLOCKED, а её resolver/evidence
  ещё не готовы к потреблению. Raw intake не блокируется T-69; для placement_unknown T-53 должна
  сохранять unresolved состояние до доступности доказательного attempt-контракта.
- [T-65](../../t-65.%20close-order-stream-race/status.md) исполняется в отдельном code worktree.
  В основном checkout соответствующий runtime diff пока отсутствует. T-65 не заменяет raw inbox и не
  является предпосылкой начала Фазы A.

## Требования

### R1. Raw account trade inbox

- Каждый broker trade сначала идемпотентно сохраняется как account-level fact, затем проходит attribution.
- Уникальность определяется стабильным broker trade ID в scope account; если контракт API иной, ключ
  фиксируется по документации и тестируется.
- Этот контракт потребляет account-scoped finam_orders/finam_trades из
  [t-63, R7](../t-63.%20account-identity-scoping/proposal.md): по принятому D3 миграция account/ключей,
  lookup/write/dedup и dual-ID корреляция известных заявок/исполнений принадлежат t-63.
  T-53 не дублирует этот этап, а расширяет хранение raw inbox и внешними/неразрешёнными фактами;
  приёмка изоляции нескольких счетов в общей БД не ждёт полного t-53.
- Завершённая T-63 сохраняет раннее доказанное соответствие order IDs, даже если stream опередил persistOrder.
  Фаза A t-53 использует его для late attribution; оно не заменяет сохранение raw trade, пришедшего
  до order без пригодного evidence. T-65 по-прежнему владеет status ordering/terminal cleanup.
- Raw fact содержит account, instrument, order ID, side, quantity, price, broker time, receive time,
  connection generation и исходный нормализованный payload/версию схемы.
- Ошибка attribution не приводит к потере события и не останавливает обработку следующих trades.
- Live stream, catch-up и replay используют один upsert/apply contract.

### R2. External/unattributed quarantine

- Состояния attribution различают минимум `attributed`, `external`, `unresolved`, `conflict`.
- Отсутствие локального order/comment не является поводом молча отбросить trade или назначить его роботу.
- Внешняя/ручная сделка остаётся account-level fact, участвует в t-73/t-52 и блокирует опасное открытие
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
- Для `placement_unknown` используется attempt identity/evidence по контракту t-69, когда он будет
  реализован. До этого исход остаётся unresolved; отсутствие evidence не разрешает угадывать атрибуцию.
- Назначение legacy-сироте account=1993176 в t-63 не означает её атрибуцию роботу. Чтение/точный no-op
  повтор существующей строки — контракт t-63; изменение связей требует evidence и аудита resolver
  этой задачи, не обхода проверок родителей через входной флаг legacy.

### R4. Наблюдаемость

- Метрики: возраст raw inbox, unresolved/external/conflict trades и поздние успешные attribution.
- Логи связывают account/trade/order/robot/position, но broker IDs и transaction IDs не являются labels.
- Доступен операторский отчёт по quarantine и причине, почему факт не применён к книге робота.

## Проверки и критерий приёмки

- Trade приходит раньше order: сохраняется raw, затем атрибутируется один раз после catch-up.
- Trade без локальной метки не теряется, не меняет чужую позицию и виден как external/unresolved.
- Повтор live/recovery не дублирует trade, VWAP или gross PnL.
- Конфликтующие order/comment evidence переводят запись в conflict.
- External trade участвует в account lifecycle t-52 и вызывает mismatch t-73.

## Зависимости и границы

- t-63 — завершённая предпосылка: account-scoped persistence известных orders/trades и dual-ID корреляция.
- t-34 — готовая основа trade apply/VWAP/gross PnL; её функциональность не дублируется.
- t-73 — net-position reconciliation; t-52 — account lifecycle из полного raw ledger.
- t-69 — контрактная зависимость только для поздней атрибуции случаев placement_unknown; задача сейчас
  BLOCKED, поэтому этот частный путь остаётся unresolved до готовности attempt evidence и не блокирует
  остальную Фазу A.
- t-59 потребляет канонические fills для risk-reservation accounting, но не зависит от расчёта PnL.
- t-77 владеет фактическими комиссиями и финансовым net PnL; t-52 не зависит от этого финансового слоя.
- Не входят автоматическое распределение внешних сделок, корректирующие заявки и универсальный
  accounting ledger за пределами этого микросервиса.

## Сложность

Высокая: требуется сохранить необработанные broker facts и обеспечить replay-safe позднюю атрибуцию.

## Уточнение raw-контракта — 2026-10-11

По решению пользователя T-53 сохраняет исходные price/quantity, presence и ошибки разбора до
legacy conversion для обоих источников live/GetTrades. Точный raw decimal не восстанавливается
из float64. Прежняя финансовая арифметика T-34 сохраняется; комиссии/net PnL — T-77.
Нормативные владельцы: requirements REQ-021/022, AC-DATA-001/002, CON-012.
Дельта требует независимой проверки; текущий перенесённый код её ещё не реализует.

## Граница transport migration T-41 — синхронизация 2026-10-12

Этот раздел описывает совместимость поставленного raw-контракта; актуальные статус и evidence T-53
находятся в [status.md](status.md) и [final-verification.md](final-verification.md).
Прежние формулировки baseline «ещё не реализовано» выше относятся к истории постановки.
Основание передачи — [принятые границы T-41 r16](../../t-41.%20price-stream-staleness-closing/scope-review-session3.md),
REQ-COMP-011/013 и DEC-41-013. Новой реализации T-53 этот перенос не поручает.

- T-53 владеет durable raw intake, идемпотентностью, persistence/DB timeout, своей очередью и attribution.
  T-41 сохраняет исходные strings/presence/parse outcome и captured source-pass provenance до очередей;
  новая raw queue или raw store в T-41 не создаются.
- Поздний Trade старого handle при доказанном account допускается только в существующий raw-only port
  Gateway.IntakeLive. Весь TradeStreamHandler.SendTrade не подходит, поскольку продолжает ApplyStored.
  Business orders/positions/финансы/freshness/gates не меняются от старого callback; актуальный resolver
  получает новый apply permit T-41, не использует старый generation ID как разрешение.
- T-41 связывает lifecycle с исходным handle/pass: late End N завершает PassScope.Finish для N,
  а не FinishCurrent нового N+1. Порядок fencing и bounded transport handoff/shutdown принадлежит T-41;
  правила durable записи и её неизвестного исхода остаются у T-53.
- Valid-account malformed/missing numeric сохраняется как raw evidence при запрете business apply.
  Неопределённый/чужой account не разрешает запись в чужой ledger. Противоречие zero-persistence
  в AC-SEC-003 T-41 исправляется в её критериях (T41-R21), а не удалением raw guarantee T-53.
- Durable source progress — T-82; crash-safe business apply — T-79; финансовая полнота — T-77.
  Raw success не доказывает source coverage, fill coverage или net consistency.
