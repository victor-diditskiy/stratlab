# Статус t-75

Статус: PAUSED ПО ЗАПРОСУ ПОЛЬЗОВАТЕЛЯ
Текущий этап: 03 — независимая верификация не завершена
Baseline: основной checkout `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader`, HEAD `292e7de`. До правок сохранены исходные пересекающиеся файлы в `/tmp/t75-baseline/`: proposal, T-74 task и upcoming backlog. T-75 task metadata создана после baseline; изменения T-74/backlog до начала полного flow являются входным WIP и включены в baseline snapshots.

## Прогресс

- Flow выбран: `task-flow`.
- Proposal уточнён: t-69 поставляет и сохраняет attempt/client identity и comment token; t-75 потребляет их для корреляции live order-state с `OrderRef`.
- Stage 00: requirements revision 1 — ГОТОВО К ФОРМИРОВАНИЮ AC.
- Stage 01: acceptance criteria revision 1 — ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ.
- Stage 02: constraints revision 1 — ГОТОВО К ВЕРИФИКАЦИИ.

## Проверено и осталось

- Статическая трассировка: `Executor` формирует comment; `PositionBook.ApplyOrderState` проходит attribution и затем общий state apply; T-69 уже задаёт per-attempt/client identity, versioned comment и attempt evidence. Тесты не запускались.
- Пауза установлена по запросу пользователя до независимого review 03; reviewer остановлен, verdict не получен.
- При возобновлении: восстановить независимый этап 03, затем соблюдать approval gates планирования и полного плана. В реализации и финальной проверке явно доказать live fallback T-74: watermark + attempt token/discriminator связывают событие без `OrderId` с сохранённым canonical `OrderRef`; запись/применение адресуются его `OrderId`, а неуспешная/неоднозначная корреляция не мутирует состояние. До этого доказательства T-74 оставляет fallback fail-closed.
