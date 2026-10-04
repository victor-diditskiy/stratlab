# Статус реализации t-39

Текущая задача: `t-39` завершена (`COMPLETE`)

Итоговая приёмка: `PASS` (2026-09-30). Оба MAJOR финальной верификации
закрыты; targeted `go test -race`, `go build ./cmd/trading_robot`, JSON, compose и
`git diff --check` прошли. Checkpoint фазы 7 и обновления skills одобрены.

## Закрытие и архивирование — 2026-09-30

По запросу пользователя задача закрыта и перенесена в
`spec/archive/t-39. position-capital-dashboards/`. Все 18 задач семи фаз завершены.
Актуальный итог — этот статус и `checkpoint_phase-7.yaml`: замечания MAJOR из
`final-verification.md` и статусы `NOT_STARTED` в `fixes-and-updates.md` описывают
состояние до фазы 7 и больше не являются открытыми задачами.

Повторная проверка перед архивированием:

- PASS: `go test -race` для `internal/monitoring`, `internal/trading_robot/position`,
  `internal/di`, `cmd/trading_robot`, `internal/trading_robot/supervisor`.
- PASS: `go test -race ./internal/account_stream/... -run TestReducer`.
- PASS: `go build -o /tmp/finam-t39-trading-robot ./cmd/trading_robot`.
- PASS: синтаксис семи dashboard JSON, переменная `$account`, datasource `finam-prom`
  в robots-overview/robots-health, идентичность двух копий T-34 (AC-HAPPY.21).
- PASS: review ступенчатого position_size, раздельных утилизаций с защитой equity=0,
  freshness и instant capital offset (AC-HAPPY.15–19, AC-ERR.4).
- PASS: compose config, retention `365d` и persistent volume (AC-HAPPY.17),
  `git diff --check`.
- Ограничение: полный `go test -race ./internal/account_stream/...` воспроизводит
  ранее записанную в checkpoint фазы 2 гонку `onLostCalled` в
  `account_stream_provider_test.go:178/188`; тест provider не входит в артефакты t-39.
  Дефект зарегистрирован в `spec/upcoming_backlog.md`.
- Интеграционные тесты БД пропущены: `TEST_DATABASE_URL` явно отключён.
  Общий `go build ./...` повторно не запускался; прежние несвязанные ошибки
  сборки перечислены в `final-verification.md` и не считаются устранёнными.

Обновления `robot-metrics` и `observability` уже содержат правила account-first
dynamic labels, descriptor-проверок и datasource переменных; повторных изменений
skills не требуется. Допущения D0/D2/D5 зарегистрированы в `spec/upcoming_backlog.md`.

| Задача | Статус | Примечание |
|---|---|---|
| task-1.1 | COMPLETE | AccountStateMetrics и unit-тесты; targeted test PASS |
| task-1.2 | COMPLETE | Self-heal использует AccountEvent.OccurredAt; integration test обновлён, локально SKIP без TEST_DATABASE_URL |
| task-2.1 | COMPLETE | Reducer metrics/preload/notional/hydration/Stop реализованы; существующие reducer tests PASS |
| task-2.2 | COMPLETE | Все TestReducer проходят с -race; полный package test PASS |
| task-3.1 | COMPLETE | PositionMetrics helper, normalization, zero и ClearRobot tests PASS |
| task-3.2 | COMPLETE | Единственный syncPositionSizeMetric; все position tests PASS с -race |
| task-4.1 | COMPLETE | TradingRecorder и DB position gauges получили account; exact label-set tests PASS |
| task-4.2 | COMPLETE | TradeLens robot-scope series получили process account; replayed осталась глобальной |
| task-4.3 | COMPLETE | PriceStream, Health и robot Panic account-aware; shared panic осталась глобальной |
| task-4.4 | COMPLETE | Supervisor/reconcile series account-aware; start attempts/restart остались глобальными; cleanup tests PASS |
| task-5.1 | COMPLETE | Process account провязан в Metrics; PositionMetrics → PositionBook; AccountStateMetrics/SecuritiesStore → AccountReducer; wiring test PASS |
| task-5.2 | COMPLETE | Shutdown изменён на AccountStream.Stop → AccountReducer.Stop; reducer дренирует очередь после остановки producer |
| task-6.1 | COMPLETE | Overview/robots/T-34 dashboards получили `$account`; обе T-34 копии идентичны |
| task-6.2 | COMPLETE | Создан dashboard «Позиции и утилизация»: step position_size и две раздельные zero-safe utilization |
| task-6.3 | COMPLETE | Создан dashboard «Капитал»: equity/cash/unrealized/freshness и instant offset 1d/7d/30d, default 7d, N/A |
| task-6.4 | COMPLETE | Compose валиден: Prometheus retention 365d, prometheus_data persistent volume |
| task-7.1 | COMPLETE | `account` — первый dynamic label без ConstLabels; фабрики получают accountID явно; descriptor tests и targeted `-race` PASS |
| task-7.2 | COMPLETE | `$account` использует существующий `finam-prom`; JSON/jq/account matcher review PASS |
