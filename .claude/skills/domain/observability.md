---

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [observability/r01](../../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
name: observability
description: Метрики, здоровье/readiness и Grafana-дашборды торгового робота. Использовать при добавлении/изменении метрик, хелсчеков, дашбордов или работы с deploy/observability.
---

# Observability — метрики, здоровье, Grafana

Наблюдаемость торгового робота: экспорт метрик Prometheus, liveness/readiness, дашборды Grafana.
Задачи: **t-26** (метрики торгового пути), **t-34** (метрики трейд-ленты), **t-38/t-39** (readiness на grace).

## Стек и запуск

- Приложение **на хосте**, отдаёт `/metrics` на `METRIC_PORT` (по умолчанию `:9090`).
- Наблюдаемость — compose: `deploy/observability/docker-compose.yml`:
  - **Prometheus** (контейнер) скрейпит `host.docker.internal:9090`, отдаётся на `:9091`.
  - **Grafana 11** — на `:9000`, логин `admin/admin` (`GF_SECURITY_ADMIN_USER/PASSWORD`).
- Makefile: `make observability-up|down|logs` (цели `observability-*`, т-26).
- Запуск приложения с метриками: `METRIC_PORT=:9090 go run ./cmd/trading_robot`.

## Конвенция метрик

- Все метрики — префикс **`trading_`**, экпорт через Prometheus-текстовый формат на `/metrics`.
- Живые счётчики/гистограммы (путь линтес) регистрируются в `internal/monitoring/`,
  единый реестр `Metrics` (`reg prometheus.Registry`), один раз при старте.
- Именование по назначению:
  - статус-лента заявок / стрим заявок — `trading_order_stream_*{account}`,
  - цены — `trading_price_stream_*{account,robot,symbol}`,
  - паники — `trading_robot_panic_total{account,robot}` / `trading_shared_panic_total{component}`,
  - **трейд-лента (t-34)** — `trading_trade_*`, quality — `trading_slippage_*`/`trading_profit`, сверка —
    `trading_positions_unconverged`/`trading_volume_mismatch_total`, восстановление —
    `trading_trade_recovery_*`, персист — `trading_trade_persist_fail_total`, задержка/очередь —
    `trading_trade_lag_seconds`/`trading_position_event_queue_depth`.
- **Лейблы-атрибуция**: `account` (счёт), `robot`/`symbol`, `robot,method` (атрибуция), `position_id`.

### Как добавить новую метрику
1. Найди подходящий файл в `internal/monitoring/` (примеры: `price_stream_metrics.go`,
   `order_stream_metrics.go`, `panic_metrics.go`) и повтори паттерн: `type XMetrics struct` + метод-фабрика
   `func (m *Metrics) NewXMetrics(accountID string) *XMetrics`, регистрирующий коллекторы в
   `m.reg.MustRegister(...)`. Для robot-scope Vec `account` — первый dynamic label; `ConstLabels` запрещён.
2. Проводка — **setter'ом через DI** (например, `provider.SetPriceStreamMetrics(m)`), no-op-реализация по умолчанию
   (`nopXMetrics`), чтобы тесты/внешние сборки не падали.
3. Гистограммы проскальзывания — **модуль `|fill − signal|`, всегда ≥ 0**; бакеты — аккуратные (для
   `trade_lag_seconds` — монотонный локальный источник времени, `transact_at` брокера шумит).
4. Метрики трейд-ленты — **в скоупе t-34**; состав — `spec/t-34. trade-stream-metrics/constraints.md` §7;
   правильное имя метрики обязан совпадать с дашбордом (иначе панель пустая).

## Хелсчеки

- **liveness `/healthz`** — живость процесса; потерю трейд-стрима сюда НЕ выносим (**нефатально**, fallback
  `GetTrades` → readiness, не liveness).
- **readiness `/readyz`** — готовность принимать торговлю:
  - `trade_stream_exhausted` (свежее окно),
  - «закрытые позиции, не сведённые дольше grace» (`unconverged`) → порог — **конфиг/константа**
    (сходимость и grace-политика — за t-38/t-39).
  - `trading_db_up` отделяет «БД упала» от «0 роботов» (Metrics/Collect).
- Сводка `/health/robots`: per-робот число неклассифицированных трейдов и `unconverged`.

## Графана — монтаж дашбордов (уже настроен, t-26)

- Mount в compose (см. `deploy/observability/docker-compose.yml`):
  - `./grafana/provisioning:/etc/grafana/provisioning:ro` — **авто-импорт** данных при старте Grafana,
  - `./grafana/dashboards:/var/lib/grafana/dashboards:ro` — **JSON-файлы дашбордов**.
- Чтобы добавить дашборд: положи JSON в **`deploy/observability/grafana/dashboards/`** и перезапусти
  `make observability-up` (или ре-конфиг provisioning).
- Датасорс — Prometheus. UID панелей и template-переменных должен разрешаться одинаково:
  фиксированный `finam-prom` либо реально объявленная `${DS_PROMETHEUS}`; не ссылаться на несуществующую variable.
- Дашборд трейд-ленты (t-34): `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json`.

## Дашборд трейд-ленты (t-34)

`t-34-trade-stream-metrics.json` покрывает: здоровье стрима {account}, slippage entry/exit (p50/p95),
средний profit, partial_entry/unconverged gauge, атрибуцию (order_id vs comment), rejected/unclassified/replayed,
volume_mismatch/partial_entry, recovery*, persist_fail, trade_lag_seconds, position_event_queue_depth.
Имена метрик 1-в-1 из constraints §7 — при реализации менять и вместе с дашбордом.

## Тестирование/проверка

- Метрики — unit-тесты пакета `monitoring` (регистрация, инкремент, nil-safe), гоняются под `-race` у конкурентных
  (трейд-лента per-position).
- Проверка живых метрик: `curl localhost:9090/metrics | grep trading_`.
- В этой сессии `Bash` может падать (E2BIG) — сборку/`go build` и `go test` проверять в рабочем шелле отдельно.

## Связанные документы

- `docs/robot/observability.md` — описание наблюдаемости робота (метрики, readiness, дашборд).
- `spec/t-34. trade-stream-metrics/` — требования/AC/constraints к метрикам трейд-ленты.
