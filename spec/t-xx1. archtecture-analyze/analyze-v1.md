Сложность архитектуры
- Supervisor — это грамотный control-plane (одна горутина, состояние без гонок, инъекция часов/логгера через SupervisorDeps). Но метод reconcile — джамбо из 4 фаз и 4 map'ов (active/backoffs/pending/errored) с встроенными AC-правилами; самое хрупкое место кода.
- Вокруг одного потока сделки слишком много слоёв: Strategy → AsyncBus/воркер → RobotPositionFacade → сегмент книги → Executor, плюс отдельные Runner и PositionBook. Кандидат на схлопывание за один порт ExecutionPath.
- Терминологическая подмена: стратегии внедряется интерфейс bus.Publish(Event), но AsyncBus — это функционально per-robot очередь с одним воркером, а не pub/sub. Общий тип Event тащит лишний контракт.
- Критично: strategyFactory регистрирует единственный конструктор как заглушку, возвращающую ошибку («deferred to Задача 5»). Прод-проводка (runner_wiring.go) в текущем виде не может фактически поднять ни одного живого робота — «управление готово, торговля нет». Стоит перепроверить трассировкой Runner.Start → Factory.Create. **[✅ ВЫПОЛНЕНО]** — `runner_wiring.go` теперь содержит `wireStrategyFactory`, который регистрирует РЕАЛЬНЫЙ конструктор `universal_classic.NewFuturesUniversalClassic(...)` через `Factory.Register(StrategyFuturesUniversalClassic, ...)`. Заглушка устранена, роботы фактически поднимаются.

Избыточность
- Две полные параллельные реализации (A и B) — главный источник дублирования и уже реальное дрейфа (rotating_logger: Info vs Debug).
- Две шины событий (InMemoryBus синхронный pub/sub и AsyncBus очередь+воркер), смешанные одной абстракцией bus.
- Run-сага (StartRun→MarkRunning→Finish+MarkStopped/MarkError) размазана в 4+ местах супервизора — просится единая машина run'а.
- RobotRun тащит backtest-поля (InitialBalance/Pnl — всегда NULL на реальном пути).

Отказоустойчивость
- Сильно: per-robot изоляция, backoff авто-рестарт с лимитом, close-stuck, graceful shutdown с budget и drain.
- Дыры: потерянное in-flight состояние при критической ошибке воркера (рассинхрон БД↔память); errored — тупик без алерта; stuck-run'ы чистятся только при повторном StartRun; падение supervisor валит весь процесс; e2e не прогонялся.
- **[✅ ВЫПОЛНЕНО — «падение supervisor валит весь процесс»]** (T-5, panic barrier): добавлен recover на трёх границах —
  `engine.run` (engine.go:141-148, паника → `escalate` в errChan → ReasonCrash/backoff), async-воркер `robotQueue.run` через `safeSignal(r.handler)` (async_bus.go:286, паника chain → критическая эскалация per-робот), и supervisor per-step `runSafe` вокруг reconcile/onTerm (supervisor.go:192-194). Паника одного робота больше не роняет флот.
- **[❌ НЕ ВЫПОЛНЕНО — потерянное in-flight на закрытии]** (рассинхрон БД↔память): для закрытия — только proposal `spec/t-27. persistent-closing/proposal.md`, в код не внедрено.
- **[❌ / не подтверждено]** — алерт на `errored`, чистка stuck-run'ов вне StartRun, сквозной e2e торгового пути.

Тестируемость
- Сильно: образцовые интерфейсы под фейки, хорошие юнит-тесты (runner_test, supervisor_test, facade_test, executor_test, bus_test) + DB-интеграция.
- Пробелы: нет сквозного e2e (а баги прячутся в стыках bus/фасад/книга/executor); BuildRobotProcess без юнит-тестов; интерфейсы positionWriter/orderWriter неэкспортируемые.

Наблюдаемость
- Сильно: единый zap-логгер с robot_id/run_id, метрики торгового пути (async_robot_*, execution_*, position_restore_duration).
- Пробелы: нет метрик самого supervisor (active/restart/errored); нет сквозного correlation-id свеча→сигнал→заявка; нет health/readiness; риск дублирования legacy-метрик при консолидации.

Верхнеуровневые варианты (не реализуем — только анализ)

1. Консолидация — довести e2e стратегию, перевести всё на B, удалить A. Фундамент, снимает главную избыточность.
2. Упрощение пути сделки — сузить интерфейс стратегии до PostStrategySignal, упаковать book/facade/воркер за ExecutionPath, вынести run-сагу в runStateMachine, инварианты — в ADR.
3. Отказоустойчивость — надёжный персист in-flight, алерт на errored, чистка stuck-run'ов, recover supervisor.
4. Наблюдаемость — supervisor-метрики, сквозной correlation-id, health/readiness, дедупликация метрик.

---

## Статус выполнения (обновлено по текущему коду)

Сверка пунктов анализа с фактическим состоянием кода (основной чек-аут).

| Пункт | Статус | Доказательство |
|---|---|---|
| Слож.: strategyFactory-заглушка | ✅ ВЫПОЛНЕНО | `wireStrategyFactory` в runner_wiring.go регистрирует реальный ctor |
| Слож.: `reconcile` джамбо (4 фазы/4 map) | ❌ НЕ ВЫПОЛНЕНО | supervisor.go: тот же `reconcile`, `runSafe` лишь оборачивает его в recover |
| Слож.: ExecutionPath / схлопывание слоёв | ❌ НЕ ВЫПОЛНЕНО | Runner+PositionBook+Facade+AsyncBus остаются отдельными слоями |
| Слож.: bus терминология (Publish(Event)) | ❌ НЕ ВЫПОЛНЕНО | стратегия всё ещё получает узкий `bus.Publish`; InMemoryBus и AsyncBus сосуществуют |
| Изб.: удаление пути A | ❌ НЕ ВЫПОЛНЕНО | `internal/trading_system` и `cmd/app/trading_system/*` живы |
| Изб.: Run-сага → машина run'а | ❌ НЕ ВЫПОЛНЕНО | `finishRun`+`MarkStopped`/`MarkError` всё ещё дублируются в supervisor |
| Изб.: RobotRun backtest-поля | ❌ НЕ ВЫПОЛНЕНО | `robot_run.go:29-31` — InitialBalance/FinalBalance/Pnl на месте |
| Отк.: падение supervisor валит процесс | ✅ ВЫПОЛНЕНО (T-5) | engine recover + async `safeSignal` + supervisor `runSafe` |
| Отк.: персистентное закрытие / in-flight close | 🟡 Только spec | `spec/t-27. persistent-closing/proposal.md` (не реализовано) |
| Отк.: алерт на errored / stuck-run / e2e | ❌ не подтверждено | нет следов в проверенном коде |
| Тест.: e2e, тесты BuildRobotProcess | ❌ не подтверждено | юнит-покрытие по-прежнему покомпонентное |
| Набл.: supervisor-метрики / health / correlation-id | ❌ не подтверждено | не обнаружено в проверенных файлах |

**Вывод:** из разбора на текущий момент реализовано два ощутимых пункта — реальная проводка стратегии (`wireStrategyFactory`) и
panic-barrier на трёх границах (T-5). Остальное (консолидация пути A, упрощение пути сделки, машина run'а, метрики supervisor,
персистентное закрытие) — открыто; закрытие оформлено как proposal в T-27.