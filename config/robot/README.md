# Seed-конфиги роботов (`config/robot/*.yaml`)

При старте процесса Bootstrap читает **все** файлы по glob `config/robot/*.yaml` (не hardcode),
проверяет единый snapshot и затем вызывает `RobotService.EnsureRunning` для каждой его записи → новый
робот попадает в таблицу `robots` со `Status=running` (желаемое состояние). Далее управление — через
БД/backoffice и реконсиляцию супервизора.

## Формат (RobotConfig, R1.6)

```yaml
account_id: "1993176"                    # обязательная строка; непрозрачный ID счёта процесса
name: "<уникальное имя робота>"          # уникальность пары (account_id,name)
strategy_type: "FuturesUniversalClassic" # тип стратегии (фабрика StrategyType → constructor)
symbol: "CRU6@RTSX"                      # единый формат тикер@борд (TICKER@MIC)
exchange: "finam"                        # исполнительная площадка (default "finam")

config:                                   # FuturesUniversalClassicConfig (round-trip через robots.config JSONB)
  idempotencyKey: [ ... ]                 # набор полей для ключа идемпотентности
  label: cny-classic-robot
  version: 1
  instrument_type: "CNY"
  start_capital: 100000
  absolute_commission: 0.45
  allocation_per_position: 1
  date_from: "2025-11-01T00:00:00Z"
  date_to: "2026-08-01T00:00:00Z"
  start_window_time: 605
  end_window_time: 810
  open_deal_time: 811
  close_deal_time: 630
  long_threshold: 0.004
  short_threshold: -0.002
  close_before_weekend: true
  take_profit:
  stop_loss:
```

## Контракт snapshot loader (t-63)

- **`account_id` обязателен** — только строковый scalar без Unicode-пробелов; числовой YAML scalar,
  пустое значение и старый YAML без поля отклоняются без fallback или нормализации.
- **`name` локален счёту** — непустой, без краевых Unicode-пробелов, не длиннее 255 символов.
- Loader сначала строит и проверяет полный неизменяемый snapshot выбранного счёта. Одинаковые по effective
  fields дубли пары `(account_id,name)` сворачиваются, конфликтующие блокируют весь snapshot.

Production bootstrap использует порядок `validate → apply → start`: один раз загружает и полностью
проверяет snapshot, применяет весь выбранный набор через `EnsureRunning` и только после успешного apply
запускает producers. Ошибка source/validation или первого apply останавливает bootstrap; частично
применённый набор не разрешает запуск runtime.

## Lifecycle seed

- **Новый робот** — создаётся со `Status=running` (AC-HAPPY.2).
- **Невалидный/нечитаемый YAML** — ошибка всего snapshot до apply; runtime не запускается.
- **Дубль `name`** — идентичный effective config пары `(account_id,name)` сворачивается; конфликтующий
  дубликат отклоняет весь snapshot. В БД find-or-create также выполняется по составному ключу.
- **Ручной стоп уважается**: если существующий робот со `Status` в `{stopped, error, pending_stop}` —
  seed НЕ перезаписывает его обратно в `running` (AC-HAPPY.17); управление остаётся за backoffice.
- **Дубль `(account,symbol)` между разными конфигами — ДОПУСКАЕТСЯ**: оба робота стартуют и делят ОДИН
  ценовой поток символа (shared-stream, refcount владельцев; AC-HAPPY.6/AC-EDGE.14). Каждый получает
  собственный движок/фасад/сегмент.

## Примеры

- `futures_universal_classic_605-810-811-630.yaml` — робот CN¥ (CRU6@RTSX), окно 605–810.
- `futures_universal_classic_630-870-871-605.yaml` — робот CN¥ (CRU6@RTSX) с другим окном.

Оба примера используют ОДИН символ `CRU6@RTSX` — это наглядный демо-случай общего ценового потока
(shared-stream, AC-EDGE.14).

## Конфиг процесса (supervisor:)

Параметры реконсиляции/авто-рестарта задаются блоком `supervisor:` (интервал тика, шаг/потолок/лимит
экспоненциального backoff) — см. `internal/config/supervisor.go`. Применяются из опционального файла
(env `PROCESS_CONFIG`) с дефолтами и валидацией (AC-HAPPY.18). Пороги хелсчеков (`health:`) — вне scope,
t-26.
