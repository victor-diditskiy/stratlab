# T-82: Устойчивое восстановление истории брокерских сделок

Статус: PROPOSAL. Создание и выделение из T-41 приняты пользователем 2026-10-11.
Приоритет: предложен P1, окончательно не согласован. Потеря истории влияет на полноту account facts;
ограниченный fail-closed recovery T-41 позволяет поставлять задачи раздельно.

## Проблема и результат

Периодический GetTrades с обновляемым end, конечным lookback и limit не гарантирует восстановление
после длинного outage или рестарта. Успешный RPC и покрытие fills известных orders не доказывают
полноту всех сделок счёта. Нужны durable source progress и доказательство покрытия заданного интервала.
Результат: восстановление доступной брокерской истории после рестарта без пропусков на границах,
с явным incomplete при недоказуемом покрытии. Гарантии сверх retention/API брокера не заявляются.

## Полноценное решение

1. Проверить реальные свойства GetTrades: pagination, сортировка, включённость границ, одинаковые
   timestamps, limit, retention и изменения выдачи. До доказательства не считать пустой ответ полнотой.
2. Хранить account-scoped progress/coverage с версией алгоритма и provenance окна. Различать read,
   durable intake и complete coverage; cursor продвигается только после durable сохранения всех facts
   подтверждённой страницы/интервала. Ошибка или unknown outcome не продвигают coverage.
3. Читать bounded pages/windows с фиксированным upper bound на проход, overlap и дедупликацией по
   broker fact identity. При отсутствии cursor API использовать деление окон лишь если можно доказать
   полноту границ; переполненный неделимый timestamp остаётся incomplete, а не пропускается.
4. После crash повторять незавершённую страницу. Raw sink T-53 идемпотентен; сохранённый progress
   не означает attribution, robot apply или финансовую полноту. Replay не должен дублировать эффекты.
5. Один owner/coalescing поверх coordinator T-50; конечные deadline, page/record budget и backoff.
   Конкурирующие workers не регрессируют и не продвигают чужой progress; механизм arbitration
   определить при постановке. Не удерживать DB transaction во время broker RPC.
6. Диагностика различает limit, retention gap, source error, unknown persist, stale generation и
   недоказанную границу. Нужны правила продолжения/операторского восстановления без ложного success.

## Граница с T-41 и соседями

- T-41 поставляет periodic/event trigger и ограниченный recovery по принятым REQ-REC-012/014/015
  r16: Trades читаются в UTC-окне [фактический старт pass −168ч, старт pass], неизменном на retry;
  следующий pass пересчитывает окно, GetOrders остаётся без дат. Общие bounds T-41 — 30с/15 RPC,
  periodic 30м ±60с; возраст Account — 86400с от успешно применённого current frame.
  Это не durable progress и не гарантия календарной полноты истории. T-82 не блокирует T-41.
  Источник принятого разделения — [сверка session3 r16](../../t-41.%20price-stream-staleness-closing/scope-review-session3.md).
- T-41 потребляет существующий source verdict; проверка отсутствующих локальных незавершённых
  заявок и targeted GetOrder принадлежат T-51 R2/R3. T-82 не подменяет её проверкой глубины истории.
  Retention или исчезновение старой resolved заявки сами по себе не означают incomplete T-41;
  ошибки, усечение и неполнота оцениваются по действующему source contract, без обещания исправить
  domain gap T-51. Собственная приёмка полного source coverage T-82 остаётся строже и самостоятельна.
- T-50 (DONE) — coordinator/source contract; не создавать второй retry owner.
- T-53 — durable lossless raw intake и idempotent broker identity. Его поставка требуется для приёмки
  durable progress T-82; независимое исследование API можно начать раньше. Новый raw ledger не нужен.
- T-41 — контрактная координация generation/pass provenance и apply barrier, не полная блокирующая задача.
- T-73 владеет broker/local net reconciliation; source coverage T-82 не заменяет его watermark.
- T-79 владеет crash-safe robot apply; T-82 не обещает exactly-once PositionBook effects.
- T-77 владеет financial completeness/комиссиями; T-62 — instrument units. Их scope не переносится.
- Карта постоянных обязанностей: reconciliation, broker-transport, trades. По методике
  `spec/contracts/maintenance.md` непокрытые source-progress гарантии остаются task-local до
  отдельной проверенной передачи; создание proposal не изменяет постоянные контракты.

## Проверяемая приёмка будущей реализации

- Trade после запуска; outage длиннее lookback; рестарт на каждой границе read/intake/progress.
- Повтор/overlap и перестановка страниц; много trades с одинаковым timestamp на limit boundary.
- Частичная страница, source timeout, retention gap, неподдержанная pagination: incomplete, gate
  не получает свидетельство полного recovery. Отсутствие данных не подменяет отсутствие пропуска.
- Сбой после raw commit до progress commit: повтор не теряет факт и не дублирует raw запись.
- Конкурентные workers и accounts; generation N сменяется на N+1 во время RPC/persist.
  Старый проход не завершает новый pass и не снимает его gate; raw-only policy согласуется с DEC-41-013.
- Budget/shutdown ограничивают работу; продолжение после рестарта сходится к доказанному coverage.
- Только fake broker и изолированная test DB; рабочая БД и live broker не используются.

## Риски и открытые технические вопросы

Если брокер не даёт достаточной pagination/retention, универсальная полнота недостижима: остаётся
явный gap с ручным восстановлением из подтверждённого источника. Ошибка cursor способна навсегда
скрыть пропуск; retention progress и raw facts должны быть согласованы. Объём включает persistence,
reader protocol и fault-injection проверки, сверх минимального T-41. Схема/миграция, числовые budgets
и конкретный API алгоритм здесь не утверждены. Реализация и runtime проверки не выполнялись.
