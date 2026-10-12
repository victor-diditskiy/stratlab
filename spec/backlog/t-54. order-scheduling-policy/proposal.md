# Proposal: Политика планирования заявок нескольких роботов (t-54)

Статус: BACKLOG / DECISION FIRST.

## Что нужно сделать

Сначала зафиксировать ADR: какая гарантия действительно нужна при конкурирующих намерениях нескольких
роботов одного счёта/символа. Только если доменные инварианты требуют scheduler, реализовать устойчивую
очередь intents с определённой политикой приоритета, восстановления и взаимодействия с t-69/t-59.

Сериализация вызовов `PlaceOrder` не гарантирует порядок принятия, исполнения или появления broker
events. Поэтому задача не должна обещать «порядок fills» на основании одного mutex/per-symbol FIFO.

## Актуальное состояние кода

- В процессе используется общий `Executor`, но сигналы обрабатываются per-robot FIFO workers; между
  роботами порядок не определён.
- `Executor.seen` дедуплицирует `RequestID` только в памяти процесса; `PlaceRetry` допускает новый вызов.
- t-34 идемпотентно применяет order/trade facts, но не упорядочивает внешние исполнения.
- t-69 проектирует durable intent/attempt identity и блокировку unresolved placement.
- t-36/t-59 проектируют account-wide reserve и accounting capacity.

## Этап 1. ADR и критерий решения

ADR должен рассмотреть минимум три варианта:

1. scheduler не нужен: независимые заявки допустимы, безопасность дают reservations, attempt identity и
   reconciliation;
2. сериализуются только критические секции admission/placement, без обещания порядка fills;
3. вводится durable account-symbol scheduler с явной бизнес-политикой.

Для каждого варианта описать инварианты: одновременные opens, close против open, два closes, opposite
sides, partial fill, unknown placement, crash/takeover и starvation. Решение должно опираться на риск- и
позиционные требования, а не на удобство детерминированных тестов.

## Требования, если scheduler необходим

### R1. Durable intent, а не process-local lock

- Очередь хранит `account_id`, symbol, robot/position, intent ID, отдельный attempt ID, action, quantity,
  priority, created sequence и состояние обработки.
- Intent записывается до внешнего side effect; повторная доставка не создаёт второй элемент.
- Межпроцессное владение использует транзакционный claim/lease с fencing. Потеря lease не означает, что
  broker side effect отсутствовал.

### R2. Политика порядка

- Базовый scope ключа — `(account, symbol)`; независимые symbols не блокируют друг друга.
- Risk-reducing close имеет приоритет над новым open, но политика задаёт защиту от starvation и порядок
  уже начатых операций.
- FIFO определяется стабильной серверной sequence, а не временем разных процессов.
- Scheduler гарантирует только порядок допуска/начала попыток. Фактический порядок fills считается
  внешним и подтверждается order/trade/reconciliation facts.

### R3. Unknown, retry и partial fill

- Элемент с `placement_unknown` не освобождает конфликтующий слот и не отправляется повторно до resolver
  t-69.
- Разрешённый retry создаёт новую attempt того же intent и сохраняет историю предыдущей.
- Partial fill меняет reservation/capacity через t-59; следующий action использует подтверждённый остаток.
- Close не обходит durable duplicate guard даже при приоритете risk reduction.

### R4. Recovery и наблюдаемость

- После crash/takeover незавершённый item сначала сверяется, а не безусловно переотправляется.
- Метрики показывают depth, wait time, oldest item, claims, unknown и starvation по account/symbol/action;
  intent/order IDs не используются как labels.
- Оператор видит причину блокировки и может инициировать reconciliation, но ручной skip не стирает audit.

## Проверки и критерий приёмки

- ADR явно говорит, нужен ли scheduler и какую гарантию он предоставляет.
- Два робота одновременно открывают один symbol: admission соответствует выбранной policy и t-36 reserve.
- Close конкурирует с open: применяется документированный priority без дубля и starvation.
- Первый placement стал unknown: второй конфликтующий intent не обходит t-69.
- Crash после claim и после broker call не приводит к слепой повторной отправке.
- Partial fill меняет доступную capacity ровно один раз через t-59.
- Независимые symbols выполняются параллельно.
- Тесты не утверждают порядок broker fills только по порядку вызовов RPC.

## Зависимости и границы

- Решение принимается после согласования инвариантов t-36, t-69 и t-59.
- t-50/t-51 обнаруживают drift и защищают сверку, но не задают порядок торговых намерений.
- Не входят попытки эмулировать broker matching engine, глобальная очередь всех сервисов и изменение
  стратегии.
- Если ADR выбирает вариант без scheduler, результатом задачи являются ADR, проверки инвариантов и
  удаление ложного требования per-symbol fill ordering; пустая очередь «на будущее» не создаётся.

## Сложность

От средней до высокой: зависит от ADR. Durable scheduler существенно шире process-local mutex и требует
согласования с placement uncertainty и risk accounting.
