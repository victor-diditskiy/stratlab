# Контракт account и broker identity

Эта страница фиксирует реализованный контракт t-63 для runtime, store и восстановления. Она описывает
поведение текущего сервиса и не расширяет гарантии внешнего Finam API.

## Account и identity робота

- `account_id` — обязательная непрозрачная строка process assembly. Его нельзя численно преобразовывать,
  обрезать или получать из credentials.
- Локальное имя робота уникально в паре `(account_id, name)`. UUID робота остаётся каноническим
  внутренним идентификатором.
- Display label можно строить для UI и логов, но нельзя разбирать обратно или использовать вместо
  двух компонентов ключа.
- Все runtime/store boundaries получают account явно и проверяют owner до RPC, mutation или создания
  in-memory state. Один процесс обслуживает один account; несколько account запускаются отдельными
  assemblies и могут использовать общую БД.

## Typed O/E и canonical order

Broker возвращает два разных вида идентификаторов:

- `OrderId` (`O`) — идентификатор заявки;
- `ExecId` (`E`) — идентификатор исполнения/операции в соответствующем broker payload.

Одинаковая строка O и E не доказывает одну identity. Store хранит typed aliases в разных namespaces и
связывает их с canonical UUID только по наблюдаемому evidence. Runtime передаёт:

- `OrderRef` — scoped ссылка с account, canonical UUID и известными typed aliases;
- `KnownOrder` — подтверждённая canonical identity с доступным сохранённым payload.

E-only response допустим: `ExecID` сохраняется, а `OrderID` остаётся пустым. Подстановка E в O запрещена.
Lookup остаётся read-only; materialization новой доказанной пары выполняется атомарно и не может сообщить
успех, если concurrent winner сохранил противоречащую связь.

## Provenance и legacy

Source history хранит, какой источник доказал O, E или их пару. DEC-008 опирается на отдельно принятое
подтверждение поведения текущего Finam API, но **не является публичной API-гарантией** непересечения,
стабильности или семантики строк O/E.

Старый raw ID без доказанного типа остаётся `unresolved legacy`. Runtime не угадывает тип по форме,
равенству строк, comment или числу кандидатов и отказывает до нового торгового effect. Маркер unresolved
не снимается обычным runtime writer.

DEC-009/RISK-008 принимают отказ как безопасный исход. Автоматического repair API в t-63 нет. Исправление
требует отдельной внешней процедуры с проверяемым provenance; migration и runtime не переписывают историю
задним числом.

## Порядок размещения и replay

Executor проверяет account/robot/position и unresolved guard до broker RPC. После успешного RPC он
сохраняет payload и canonical `OrderRef`. Если broker effect состоялся, а persist завершился ошибкой,
результат `Critical`: останавливается затронутый робот, ошибка не превращается в обычный retry.

Trade store различает новую запись, совместимый replay и legacy-compatible replay. Агрегаты позиции
применяются только для новой записи. Существенно отличающийся повтор возвращает content conflict и не
перезаписывает первый факт. Единственный production owner `size`, fill prices, profit и slippage — trade
apply path; order status path эти агрегаты не пишет.

## Bootstrap, диагностика и метрики

Bootstrap выполняет `validate → apply → start` по одному immutable snapshot. Source/validation/apply
error запрещает запуск producers. Scoped DB collectors сначала собирают полный snapshot, затем публикуют
gauges; ошибка оставляет последний успешный state, переводит `trading_db_up` в 0 и увеличивает
`trading_collect_errors_total`. Следующий успешный, в том числе пустой, snapshot очищает stale series.

В logs/errors account, локальное name и UUID передаются отдельными полями. Credentials, auth context и
полный payload не логируются. Broker order/trade/position/request IDs допустимы для диагностики, но не
добавляются в Prometheus labels.

## Границы t-63

- t-53 владеет raw inbox, late attribution, комиссиями и external trades;
- t-58 владеет placement-unknown resolver, client attempts и полным decimal repair;
- t-61 владеет missing-config terminal transition;
- t-65 владеет arbitration гонок статуса позиции и terminal cleanup.

T-63 не обещает raw-lossless pipeline, автоматический перенос/repair, исправление status race или полную
decimal-цепочку. Runbook миграции и rollback проверяется отдельно в offline rollout phase.
