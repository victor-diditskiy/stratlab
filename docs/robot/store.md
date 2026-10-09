# Store — слой хранения и сверка DB ↔ брокер

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [identity/r01](../../spec/contracts/identity/r01.md), [position-lifecycle/r01](../../spec/contracts/position-lifecycle/r01.md), [trade-accounting/r01](../../spec/contracts/trade-accounting/r01.md), [account-reconciliation/r01](../../spec/contracts/account-reconciliation/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

PostgreSQL-хранение состояния робота: роботы, run'ы, ордера, позиции. Конкретизирует полюс «факт» модели «желаемое ↔ факт». Задача t-35 (сверка DB↔broker).

**Статус t-63:** [независимая проверка r4](<../../spec/t-63. account-identity-scoping/final-verification.md>) —
«ТРЕБУЕТ ДОРАБОТКИ». Описанные ниже требования к identity/replay/completeness задают обязательный
контракт; их полное выполнение текущей реализацией ещё не подтверждено. Ход исправлений и проверок
отражён в [журнале corrections и текущем status](<../../spec/t-63. account-identity-scoping/fixes-and-updates.md>).

## 1. Таблицы

| Таблица | Сущность | Кто пишет | Кто читает |
|---|---|---|---|
| `robots` | роботы + обязательный `account_id` + локальное `name` + желаемый `status`; identity — `(account_id,name)` | [RobotService](robot-service.md) | Supervisor, bootstrap |
| `robot_runs` | scoped запуски + heartbeat + владелец (lease) | [RunManager](run-manager.md) | Supervisor, lease/take-over |
| `finam_orders` | размещённые заявки, canonical identity UUID, typed O/E aliases, source history, метки `robotID:positionID:side` и статус | [Executor](executor.md) | restore, [OrderManagement](order-management.md) |
| `finam_positions` | позиции (статусы `draft→…→closed/failed`) + агрегаты метрик (`size`, `signal_entry/exit_price`, `entry_fill_price`, `exit_fill_price`, `profit`, `slippage_entry/exit`) | [PositionBook](position-book.md) (статусы), Трейд-лента `ApplyTrade` (метрики) | restore, сверка, пересчёт |
| `finam_trades` | исполнения — append-only, единый автор агрегирующих метрик: `(account_id, trade_id)` UNIQUE (scoped idempotency-ключ; writer различает новый факт, совместимый replay и конфликт содержимого), `order_id` (атрибуция), `comment` (метка `robotID:positionID:side`), `price` (float, R4.1), `size` (`NUMERIC`, decimal, дробный, магнитуда; направление — `side`), `side` (только хранение), `symbol`, `transact_at`, атрибуция `position_id NOT NULL` (индекс), `robot_id/run_id`. **Без FK на позицию** для сохранения legacy orphan history; runtime delete guard запрещает удалять позицию с историей | Трейд-лента `ApplyTrade` (`position/trade_apply.go`) | пересчёт агрегатов (`recalcPosition`/`computeTradeLens`), восстановление `ReconcileFromTrades` |

## 2. Принципы персиста

- **RPC → persist**: Executor сначала получает broker response, затем сохраняет заявку и canonical
  `OrderRef`. Ошибка persistence после успешного RPC возвращается как `Critical` и останавливает только
  затронутого робота; она не маскируется обычным отказом размещения.
- **Идемпотентность restore — обязательный контракт**: совместимый повтор не создаёт второй факт или effect. Для task-9.1 plan r11 добавлены проверки реальной миграции, canonical repeat и новой книги после durable boundary. Итоговая приёмка corrections остаётся открытой до 06.
- **Статусы монотонны**, применяются без опоры на клиентскую дату.
- **Все runtime reads/writes scoped**: `account_id` передаётся явно и входит в predicates/FK/uniqueness.
  Списки и DB gauges считают все статусы своего account, а не только running.
- **Broker ID типизированы**: `OrderId` (O) и `ExecId` (E) не взаимозаменяемы, даже если строки равны.
  Source history хранит происхождение evidence; unknown legacy остаётся unresolved и запрещает effect.
- **Единый автор метрик — трейд-лента**: `profit`/цены исполнения/`slippage` в `finam_positions` пишет только
  `ApplyTrade` (`finam_trades`); статус-лента (`ClosePosition`) метрик не пишет; `close_price`/`pnl` сохраняются
  (не удаляются в t-34, обратная совместимость читателей).

### Порядок identity write-транзакций

Все writers идентификаторов сначала валидируют account/input и берут advisory locks для полного набора
предъявленных typed keys `(account, kind, value)`. Lock key — SHA-256 от JSON tuple `["t63", account,
kind, value]`; первые 8 байт big-endian трактуются как signed `bigint`. Полученные значения дедуплицируются
и берутся по возрастанию. Локальный mutex или общий lock на account не заменяет этот DB protocol.

После key locks writer читает кандидатов без row lock. Изменяющая операция затем берёт parent rows в порядке
`robot → run → position`, повторно читает и блокирует canonical identity, payload и trade, после чего делает
CAS/запись. Для нескольких parents одного уровня ID сортируются. `CreateOrderRef`, `RecordEvidence` и
`InsertOutcome` используют одну outer transaction; при входном `WithTx` store не делает отдельный commit.
Candidate, изменившийся до блокировки, даёт текущий refusal/error outcome; отдельный retry-loop не добавляется.
Broker RPC не выполняется внутри DB transaction.

Точный replay сохранённой orphan legacy-заявки или trade сверяется по account, исходным ссылкам
и существенному содержимому и завершается no-op до проверки отсутствующих parents. Он не создаёт
aliases, родителей или новый fact; изменённый replay и новый orphan получают отказ. Отдельный случай —
совместимый typed repeat с валидными parents после доказанного E/E→O/E: canonical identity и owners/content
сверяются отдельно от source O/E. `CreateOrderRef` допускает уже доказанные canonical aliases через
обычный путь parent/completeness guards; source UUID/O/E и содержимое не переписываются.
Source-exact replay возвращает UUID исходного payload, а не UUID identity; пустой historical
`position_id` сохраняется и читается как пустой. Canonical repeat без обязательных родителей
не получает source-exact исключение. Регрессия FVER-005 воспроизведена и исправлена в task-9.1
plan r11; независимый статус finding меняется только новым этапом 06.
Unknown unresolved identity остаётся под DEC-009 guard. Для нового trade агрегаты применяются только
после результата `TradeInserted`.

PositionBook обязан проверять source completeness на каждом пути снятия `reconciled` и до derived
пересчёта: account-wide snapshot и позднее событие закрытой позиции не доказывают полноту активной.
Независимые полные позиции должны продолжать работу. FVER-006 фиксирует оставшиеся обходы этой
проверки; store guards сами по себе их не закрывают. Сбой identity reader должен распространяться
до перехода состояния; raw O/E не становится fallback для canonical transition.

Run закрывающего order/trade может отличаться от run открытия позиции, если оба принадлежат одному
persisted robot/account. Fact сохраняет свой подтверждённый run, позиция — свой; неизвестный run нельзя
угадывать из текущего процесса или `position.run_id`. `resolveAttribution` передаёт nullable run
из `KnownOrder` в order evidence и trade writer, которые проверяют owner в обычной transaction.
Если known metadata не содержит run, broker snapshot/UUID-метка не заполняет его run позиции.
Task-9.2 plan r11 исправляет воспроизведённый FVER-015; independent verification остаётся отдельной.

`ListKnownOrders` возвращает canonical `OrderRef`, observed fill и nullable attribution из identity
(`RobotID`, `RunID`, `PositionID`, `Symbol`, `Side`) независимо от наличия `Payload`.
Раннее evidence не создаёт фиктивную заявку: неизвестные metadata остаются `nil`, а status и quantity
доступны только при materialized payload. Его читаемый fill равен максимуму payload fill и observed fill;
чтение не переписывает сохранённый payload. Recovery должен учитывать ранние facts по canonical UUID.

`LookupKnownOrder` выполняет typed lookup O/E и возвращает nullable attribution из identity даже
до materialization. Position bindings требуют этот метод, `ListKnownOrders`, `RecordEvidence` и
`CheckLegacyPosition` явно. Проверка legacy position включает unresolved open/close identity refs,
в том числе без source parent.

D3 устанавливает `finam_orders.legacy_identity_unresolved` для каждого source без доказанного
непустого E, независимо от соседних typed identities. Source UUID/raw/NULL/empty остаются историей.
Partial indexes `(account_id, source_order_id)` и `(account_id, position_id)` используют predicate
`legacy_identity_unresolved`. Runtime не может вставить true, изменить marker, переписать unknown
source или удалить его; `identity.unresolved_legacy` не заменяет эту проверку.

`CheckLegacyIdentity` ищет только непустой вход O/E среди unknown raw своего account и возвращает
refusal до candidate lookup/alias write. `CheckLegacyPosition` проверяет source marker и отдельно
open/close unresolved refs; historical TEXT position_id не приводится принудительно к UUID.
Evidence и новый trade повторяют completeness внутри transaction; fill-only evidence проверяет также
сохранённую позицию identity. Точный stored replay возвращает прежний outcome без нового apply до
проверки отсутствующих parents. Эти store guarantees не заменяют completeness gates в PositionBook.

## 3. Сверка DB ↔ брокер (t-35)

Периодическая сверка сводит `finam_orders`/`finam_positions` с фактом у брокера (GetOrders/позиции счёта):

- Расхождение → переходы позиции к `failed` (`restorePhantomOpen`), откат «зависших» draft, восстановление pending.
- Детали статус-переходов — в [position-book.md](position-book.md#2-статус-автомат-позиции).

## 4. Связанные

- [position-book.md](position-book.md), [order-management.md](order-management.md), [executor.md](executor.md), [run-manager.md](run-manager.md), [robot-service.md](robot-service.md).
- `finam_trades` и пересчёт агрегатов — трейд-лента (t-34), см. [order-management.md](order-management.md#6-трейд-лента-только-исполнения-t-34).
- Задачи: t-35, t-34 (трейд-лента), t-40.


### Канонический повтор сделки

Для обычного trade повтор `(account_id, trade_id)` сравнивает существенное содержимое и canonical UUID
заявки. Сохранённый UUID без raw OrderID совместим с последующим доказанным OrderID той же identity;
обратное представление также совместимо. Одновременно предъявленные UUID и typed OrderID обязаны
согласоваться в одном account. Отсутствующий alias/UUID не служит wildcard; unresolved history позиции
и raw alias сохраняет отказ. Decimal сравнивается численно, CreatedAt не входит в сравнение.

Раннее replay-чтение и повторное arbitration-чтение используют один outcome checker. Совместимый
повтор не меняет исходную строку, aliases, parents и агрегаты; конфликт содержимого не повторяет apply.
Только persisted legacy_source допускает source-exact исключение до parent checks: исходный raw alias
должен совпасть, история не обогащается. Порядок typed keys → parents → identity/payload/trade и
принадлежность внешней WithTx транзакции caller-у сохраняются.
