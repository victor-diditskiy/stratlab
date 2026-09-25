# Seed-конфиги роботов (`config/robot/*.yaml`)

При старте процесса (фаза 5, R4.18) Bootstrap читает **все** файлы по glob `config/robot/*.yaml`
(не hardcode) и для каждого валидного вызывает `RobotService.EnsureRunning` → робот попадает в таблицу
`robots` со `Status=running` (желаемое состояние). Далее управление — через БД/backoffice и
реконсиляцию супервизора.

## Формат (RobotConfig, R1.6)

```yaml
name: "<уникальное имя робота>"          # ключ find-or-create (дубли не создаются)
strategy_type: "FuturesUniversalClassic" # тип стратегии (фабрика StrategyType → constructor)
symbol: "CRU6@RTSX"                      # единый формат тикер@борд (TICKER@MIC)
exchange: "finam"                        # исполнительная площадка (default "finam")

config:                                   # FuturesSimpleConfig (round-trip через robots.config JSONB)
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

## Семантика seed (AC)

- **Новый робот** — создаётся со `Status=running` (AC-HAPPY.2).
- **Невалидный/нечитаемый YAML** — пропускается с логом (`warn`), процесс и остальные seed'ы живы,
  не fail-fast (AC-EDGE.2).
- **Дубль `name`** — не создаёт второй робот (`find-or-create` по name, AC-HAPPY.2).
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
