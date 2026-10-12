# Proposal: Корреляция order-state с конкретной попыткой (t-75)

Статус: BACKLOG / P2 — безопасность атрибуции событий.
Основание: Review T74-R2, вынесенный из t-74.

## Проблема и цель

Watermark `robotID:positionID:side` определяет владельца позиции и направление, но не отличает последовательные попытки одного направления. После отказа заявки A и размещения заявки B поздний или повторный order-state A без `OrderId` может быть ошибочно применён к B и изменить состояние позиции.

T-75 задаёт безопасное применение live order-state без `OrderId`: событие должно быть связано с точной durable placement attempt по versioned comment token из контракта t-69, а затем с её canonical `OrderRef`. Старое событие другой попытки не должно менять текущую заявку/позицию.

## Объём

- Потреблять durable attempt identity, client ID, versioned comment и attempt-to-order mapping, предоставленные t-69; t-75 не создаёт параллельную identity попытки, comment token или журнал попыток.
- Для live OrderStream без `OrderId` сопоставлять versioned token и watermark с одной account-scoped попыткой и её сохранённым canonical `OrderRef` до применения статуса или fill.
- Применять событие через общий order-state path и сохранённый `OrderId`; не использовать incoming `ExecId` для поиска, связывания, evidence или write-through.
- При отсутствующем/legacy/malformed/неизвестном/устаревшем token, несовпадающих owner/position/side либо отсутствии однозначной связи с сохранённым `OrderRef` не менять order identity, fill или position state.
- Сохранить совместимость заявок с legacy comment для существующих путей; legacy watermark без attempt token сам по себе не разрешает применение live order-state без `OrderId`.

## Приёмка

- Две последовательные попытки одной позиции и направления, предоставленные t-69, различаются durable attempt/client ID; comment token однозначно выбирает ровно одну из них.
- Order-state без `OrderId` меняет состояние только при точном совпадении account, owner/position/side, attempt token и сохранённого canonical `OrderRef`.
- Позднее/повторное событие A после создания B не меняет состояние заявки B или позиции.
- Пустой, legacy, malformed, unknown или stale token, а также неоднозначная связь не создают alias и не меняют состояние/fill.
- `OrderId`-first path и source-scoped semantics `ExecId` остаются неизменны.
- Поведение проверяется offline на round-trip broker DTO; неизвестные ограничения API не обходятся live broker проверкой.

## Зависимости и координация

- T-69 — обязательный поставщик durable attempt/client identity, versioned comment и связи попытки с canonical order. T-75 не дублирует их создание и хранение.
- T-65 задаёт позиционное упорядочение и монотонность state transitions.
- T-74 использует контракт t-75 для watermark fallback и добавляет диагностику пропусков; прочие результаты t-74 независимы.
- `ExecId` остаётся ID операции конкретного источника и не используется как attempt identity.

## Открытые проверки

- Подтвердить на финальном контракте t-69 точную форму token и доступность attempt-to-OrderRef связи из live OrderStream consumer.
- Проверить реальные длины/round-trip comment в Finam DTO и поведение для старых заявок; при отсутствии доказанной корреляции сохранять fail-closed.
