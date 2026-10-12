# Proposal: Account order ledger и поздняя атрибуция (t-78)

Статус: BACKLOG / PROPOSAL / P1. Приоритет определён по влиянию на целостность account facts и восстановление.

## Проблема и цель

Счётный OrderStream и `GetOrders` содержат broker orders, среди которых могут быть ручные, внешние, неизвестные локальному процессу или пока не сопоставленные с robot attempt. Текущая account-scoped persistence T-63 сохраняет известные canonical orders, но не является lossless журналом всех наблюдений счёта до атрибуции. Событие, которое нельзя сразу связать с известной заявкой робота, не должно теряться до появления подходящего evidence.

Создать долговечный account-scoped ledger нормализованных наблюдений broker orders, а затем повторно атрибутировать сохранённые заявки при появлении identity evidence. Неопределённость должна оставаться видимой и восстанавливаемой после рестарта.

## Предложение по поставке

### Фаза A — durable account-order intake

- Принимать наблюдения из account OrderStream и account catch-up `GetOrders` до попытки отнести их к роботу/позиции.
- Сохранять их по проверенной account scope и broker `OrderId`; одинаковая повторная доставка идемпотентна, а новое состояние заявки не затирает происхождение и ранее сохранённую историю наблюдений.
- Неизвестная заявка, неполная запись или конфликт остаются долговечными фактами/наблюдениями с source, временем и причиной; ошибка записи не превращается в успешную обработку и не должна молча терять событие.
- Не использовать `ExecId` как order key, alias или межисточниковую корреляцию. Наблюдение без `OrderId` не становится canonical order; отдельная корреляция live order-state без `OrderId` остаётся контрактом T-75.

### Фаза B — attribution и replay

- Разрешать заявку по account-scoped canonical `OrderId`, затем по согласованному/валидированному comment и другим явно доказанным identity evidence.
- Различать как минимум `attributed`, `external`, `unresolved` и `conflict`; сохранять основание и историю изменения attribution.
- Отсутствие локального match само по себе не доказывает `external`: без положительного source evidence или аудированного operator disposition запись остаётся `unresolved`.
- Повторно обрабатывать unresolved facts при новом snapshot или появлении durable attempt/order evidence; повтор не создаёт дублей и не переносит заявку между владельцами без аудированного разрешения конфликта.
- Выдавать account-scoped выборку/диагностику quarantine и возраст unresolved facts, чтобы downstream resolver и оператор видели неполноту.

## Границы ответственности

- **T-63** владеет account identity, canonical `OrderRef` и scoped persistence известных заявок/сделок, включая совместимые lookup/write/dedup. T-78 расширяет это до durable intake неизвестных и неатрибутированных account orders; не повторяет миграцию identity T-63.
- **T-50** координирует catch-up и выдаёт typed snapshot/freshness. Он остаётся источником наблюдений, но не владельцем долговременного account-order ledger.
- **T-69** владеет robot intent/placement attempt, outcome `accepted|rejected|placement_unknown`, targeted resolver и правом безопасного retry. T-78 не создаёт второй журнал попыток или resolver размещения; attempt evidence может быть входом attribution.
- **T-74/T-75** задают безопасное применение order-state: `OrderId`-first, source-scoped `ExecId`, fail-closed обработку события без `OrderId` и attempt-correlation. T-78 сохраняет order facts, но не применяет их напрямую к `PositionBook`, не трактует статус как исполненный объём и не заменяет эти контракты.
- **T-53** владеет raw account trade inbox и trade attribution/apply; T-78 хранит заявки, а не сделки. T-53 может использовать сохранённую order attribution как evidence для поздней атрибуции trade. Intake raw trades не должен ждать готовности T-78.
- **T-73** владеет account net-position reconciliation и watermark. Наличие order ledger может давать inventory/coverage evidence, но само по себе не доказывает fill, net position или watermark.
- **T-65** владеет ordering position transitions и terminal cleanup; T-78 не меняет эти переходы.

## Приоритет и зависимости

P1 выбран по поручению пользователя: потеря неизвестной broker order скрывает account fact и мешает последующей атрибуции/операторской диагностике, однако T-78 сам не разрешает placement_unknown, не меняет торговый gate и не инициирует заявки. Это ставит её рядом с account consistency задачами и ниже срочного P0 safe-placement контура.

- Блокирующие входы: завершённые **T-63** (account identity и canonical order scope) и **T-50** (единый catch-up/read contract для восполнения order observations).
- Контрактная координация: **T-41** (generation/source lifecycle), **T-69** (attempt evidence), **T-74/T-75** (identity и OrderId-less semantics), **T-53** (использование order evidence для trade attribution), **T-73** (не смешивать inventory заявок с fill/net coverage).
- T-69/T-41 и остальные контрактные задачи не блокируют начало durable intake; конкретные интеграционные критерии и моменты потребления evidence уточняются на этапах 00–03.

## Критерий результата на уровне proposal

Постановка должна обеспечить: durable capture до attribution; account isolation; идемпотентную повторную доставку без утраты истории; видимые `external/unresolved/conflict` состояния; replay позднего evidence; отсутствие order/Exec ID подмены; отсутствие прямого `PositionBook`/trade-fill эффекта от raw order status.

## Открытые вопросы для полного flow

- Какой контракт broker snapshot даёт полноту и как фиксировать пропуски между snapshot и live stream.
- Как хранить изменения order state и точные повторные observations без бесконтрольного роста истории.
- Какие canonical fields сравнивать при конфликте и какая retention/access policy нужна операторской quarantine.
- Можно ли доказательно дедуплицировать отдельные source observations; `ExecId` сам по себе для этого не считается глобальным ключом.
- Какая часть attribution использует versioned token T-69/T-75 и какая допускает только OrderId/comment evidence.
