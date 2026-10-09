# Контракт account и broker identity

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [identity/r01](../../spec/contracts/identity/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Эта страница фиксирует broker identity contract. T-63 задаёт исходную реализацию; T-74 уточняет order-state/recovery identity. Документ не расширяет гарантии внешнего Finam API.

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

## OrderId и operation ExecId

Broker возвращает идентификатор заявки и идентификатор конкретной операции:

- `OrderId` (`O`) — идентификатор заявки, устойчивый для order-level lookup;
- `ExecId` (`E`) — идентификатор операции в соответствующем источнике/стриме.

`ExecId` scoped к конкретному источнику и операции. Значения из live order stream, `GetOrders`, live trade stream и `GetTrades` не являются общей identity: для одной заявки/сделки они могут различаться. Пара `OrderId`/`ExecId` описывает только наблюдение в конкретной операции соответствующего источника и не доказывает постоянную связь 1:1 между заявкой и `ExecId`.

Для order identity и order-level fill update используется canonical `OrderId`. В текущей дельте T-74 live order-state без incoming `OrderId` диагностически игнорируется без мутаций. Целевая watermark-атрибуция после T-75: валидный comment watermark `robotID:positionID:side` разрешает позицию/направление, и событие применяется лишь через уже сохранённый canonical OrderRef этого направления; fill write-through адресуется его `OrderId`. Для `GetOrders`/recovery `OrderId` обязателен: строка без него не применяется и не позволяет снять reconciled-gate. Incoming `ExecId` сохраняется в контексте события и логах с указанием источника, но не участвует в lookup, evidence, canonical aliases или fill write-through. Для trade identity используются trade ID и связанный `OrderId`; operation `ExecId` из `GetTrades` не подменяет их.

T-74 уточняет этот контракт. O-only lookup и fail-closed для строк без OrderId внесены в рабочую дельту. Watermark fallback для live-событий без OrderId не активен до завершения T-75; требование ниже описывает целевую семантику.

## Provenance и legacy

Исторические записи T-63 с typed O/E сохраняются без переписывания. Их прежняя интерпретация E как
долговременного alias не переносится на operation ExecId из разных источников. DEC-008 не является
публичной API-гарантией семантики и стабильности ExecId между операциями.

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
