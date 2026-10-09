# ST-ROBOT-LIFECYCLE — продолжающийся смысловой разбор B

Срез: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. MIG-013 / task-14.1.
105 исходных текстов сохранены в sources-B.zip; состав и SHA-256 — sources-B.json.
Пересекающиеся документы до правок — before.zip. Это SOURCES_FIXED, не завершённая validation.

## Проверенные цепочки

- Bootstrap: `cmd/trading_robot/main.go:prepareRobotProcess,runWithBootstrap` сначала загружает
  immutable config set, затем строит процесс, задаёт StopCancel, выполняет SeedRobots и Start.
  Ошибка применения запрещает Start; уже записанные registrations пакетно не откатываются.
  Метрики bind выполняется после process producers, но до Supervisor.Run; defer Close действует
  на возврате ошибки. Signal handler устанавливается после bind.
- `robot_config_set.go:Load`: flat glob, сортировка, проверка источника; чужой account отфильтровывается
  после readConfig, selected config полностью Validate; одинаковые semantic duplicates схлопываются,
  конфликт запрещает весь результат. Configs возвращает глубокие копии. Нет hot reload.
- `robot_service.go:EnsureRunning`: stopped/error/pending_stop возвращаются без upsert; terminated
  проходит upsert в running. ListRunning читает весь scoped registry, несмотря на имя метода.
- `Runner.Start`: account guard → SetRunID/SetExchange → LoadHeld → factory → engine build →
  facade.Start → engine.Run/observe → provider.Run/Subscribe → background converge.
  Ошибка возвращаемого шага вызывает cancel/facade.Stop. Stop только записывает reason и cancel;
  terminate выполняет Unsubscribe, cancel, facade.Stop, отправку одного Done и close канала.
  Поэтому два читателя Done при graceful не означают потерю самого факта завершения: close виден обоим.
- `Supervisor.reconcile`: registry failure возвращается до heartbeat/sweep; один control loop.
  STOP при отрицательном/ошибочном AmIOwner удаляет handle без Stop. Pending retry берёт свежую
  registry запись; active config не перечитывается. Ошибки acquire повторяются без бюджета.
- `startRobot`: acquire предшествует MarkRunning и созданию Runner. ErrLeaseLost запускает Finish
  без AmIOwner; другая MarkRunning error лишь логируется, запуск продолжается. Успех автостарта
  не сбрасывает бюджет; fresh сбрасывает. Lease conflict не меняет registry и не создаёт runner.
- `failStart/onTerm`: AmIOwner до Finish/robot status; это отдельные запросы, не транзакционный CAS.
  Lease-lost не расходует backoff. Ошибка проверки владения консервативно пропускает записи.
- `gracefulShutdown`: Stop всех handles, ожидание Done с общим deadline, затем для каждого Finish
  и MarkTerminated; timeout → Finish crashed/shutdown_timeout. Ни один путь не проверяет AmIOwner.
  Bus.Close вызывается после финализации с полным Graceful. WithoutCancel не задаёт deadline SQL.
- `RobotProcess.Close`: идемпотентный флаг closed, Stop account stream/reducer/trade/order, Bus.Close.
  Account catch-up/generation — MIG-010; самостоятельный Runner не владеет process streams.
- `scheduleRestart`: stable TTL сравнивается с lastCrash, включая простой/backoff; ResetConsecutive
  сохраняет задержку. Точный N+1, N=0, fresh/stop reset соответствуют T-37; budget неперсистентен.
- `Runner.converge`: nil callback исключает цикл; default 1 minute; fnv32a modulo uint32(interval),
  затем timer.Reset после завершения вызова. Gate MSK hour>=7, пропуск не меняет reconciled.
  Это не календарь биржи и не гарантия сверки раньше первого сигнала сессии.

## Расхождения для оформления GAP после полного сопоставления

1. T-30 requirements 4/5: только владелец пишет завершение. Graceful и стартовый ErrLeaseLost
   обходят owner guard; FinishRun имеет только id/account predicate и перезаписывает terminal status.
2. T-24 requirement 16: Bus.Close до Finish и общий graceful budget. Код задаёт обратный порядок;
   SQL без deadline и дополнительный полный budget bus. Связать с GAP-EVENTS-003, не потерять handoff.
3. T-37 R4/AC-HAPPY.4: непрерывная работа T. lastCrash interval включает downtime — при backoff>=T
   хронический сбой может дозаправлять бюджет без стабильной работы. Исторический oracle сохранить.
4. T-30 R7: STOP ownership-query error может удалить ещё работающий local runner из active;
   последующие heartbeat его не проверяют. При успешном heartbeat loss Stop уже вызван до удаления,
   поэтому нельзя объявлять дефект для каждого обычного takeover.
5. T-28 requirement9: empty InstanceID выключает heartbeat, но Acquire получает исходный TTL.
   TTL>0 сохраняет пустую строку owner с lease; TTL0 сохраняет NULL, который не совпадает с owner=''
   в MarkRunning. Production генерирует InstanceID и валидирует TTL: предел finding — lease-off API.

## Остаток

Дочитать полный REQ/AC/CON и findings T-24/28/30/37, T-63 bootstrap/config, будущие T-56/57/61/64;
сопоставить tests как исторические оракулы, stores/DDL и callers. Затем кандидат, двунаправленная
карта, адресные GAP, validation и checkpoint. PASS/COMPLETE пока не заявлены. Runtime/БД не запускались.

## Итоговый смысловой проход

Источники расширены до 120: добавлены T-42 и доступные docs broker-id/store/rollout.
Тексты T-63 REQ/AC/CON на B отсутствуют (проверено Git tree); источник bootstrap — фактический
код и docs/robot/broker-id-contract.md, как уже установлено MIG-002. По ID из будущих proposals
исторические тексты не реконструируются.

Разобраны REQ/AC/CON T-24/28/30/37 и lifecycle часть T-42. Таблица в MIG-013 сохраняет split
соседей, замены и исторические противоречия. T-28 global NULL sweep согласован в final-verification
Шаг7; его не объявляем новой регрессией. T-24 graceful REQ и AC расходятся по порядку Bus.Close:
GAP-002 фиксирует оба. R5.24 прямо уточняет recover per-step, поэтому общий fail-fast R5.23
не переносится как безусловная гарантия. T-37 меняет immediate MarkError прежних T-24/T-30.
T-32 заменяет startup Restore на LoadHeld; полный recovery уже MIG-008/011.

Production caller search подтвердил main→DI→supervisor как путь StartRun; LoadRobotConfig имеет
определение без production callsite. Он не подменяет Loader/immutable bootstrap. Stores/DDL
прочитаны без запуска; unique live индекс присутствует, финализация не защищена owner CAS.
SQL CreateOrGetByName имеет CASE, сохраняющий stop-status даже при гонке с предварительным lookup.
Гипотеза о неизбежном затирании manual stop этим upsert не подтверждается и не записана как GAP.

Найдены дополнительные отличия реальной проводки: ConvergeInterval=30s в DI переопределяет
fallback 1m (GAP-007); uint32 jitter имеет API-предел делителя (GAP-008); main не вызывает
ApplyProcessConfig при пустом PROCESS_CONFIG, поэтому env overrides игнорируются (GAP-009).
T-42 AC-HAPPY.7 обещает minute cadence, не только имя константы. Jitter panic ограничена
нестандартным injected interval, обычные 30s/1m этого условия не дают.

Исторические TestSupervisor_TRefill_BudgetAfterStable и LeaseOff_NoHeartbeatNoSweep прочитаны:
первый только позитивный stable-run case; второй fakeRuns и отсутствие вызовов heartbeat/sweep.
Они не доказывают отсутствие refill на downtime или корректную NULL-owner SQL-композицию.
Глобальные history PASS сохранены как история, новые runtime результаты не приписаны.

Отбор: 8 существенных REQ/AC, 2 CON и 10 ограничений; 9 GAP RECORDED. Private helpers/maps,
конкретные logger поля и списки файлов — механизм. Точность health/session cache и metrics
явно оставлена ST-OBSERVABILITY; factory decisions/last-day — ST-LIVE-STRATEGIES. Future
T-56/57/61/64 не обещаны как существующее поведение. Полная актуальность на T — ST-FINAL.
