# Критерии приёмки: instance-lease — защита от двух рантаймов (t-28)

Источник: requirements.md (12 требований, 3 уточнения). Формат КОГДА/ТОГДА/ДОЛЖЕН.

## Happy path

### AC-HAPPY.1 Захват свободного run'а
КОГДА `AcquireRun(robotID, ownerInstance, TTL)` вызывается и у робота нет живого run'а
ТОГДА в одной транзакции создаётся run
ДОЛЖЕН run в статусе `started`; `owner_instance = ownerInstance`; `lease_until = now_БД + TTL`
(часы БД, не хоста); id возвращён
Тест: integration (store, реальная БД)

### AC-HAPPY.2 Heartbeat продлевает lease активных run'ов
КОГДА тик реконсиляции при активных run'ах [r1, r2] рантайма-владельца
ТОГДА один UPDATE `RenewLeases` продлевает lease обоих
ДОЛЖЕН возвращён список id [r1, r2] (RETURNING id); `lease_until` обоих отодвинут на TTL от
текущего `now()` БД; статус robot_runs не менялся
Тест: integration (store) + unit (supervisor вызывает каждый тик)

### AC-HAPPY.3 Штатная финализация отпускает аренду, владелец сохраняется
КОГДА run финализируется через `FinishRun` (любой финальный статус)
ТОГДА `lease_until` обнуляется
ДОЛЖЕН `owner_instance` СОХРАНЁН в истории (G4); run не входит в предикат «живой»
Тест: integration (store)

### AC-HAPPY.4 MarkRunning при валидном владельце
КОГДА `MarkRunningGuarded(runID, ownerInstance)` для своего живого run'а в статусе `started`
ТОГДА статус переводится в `running`
ДОЛЖЕН возвращён true
Тест: integration (store)

### AC-HAPPY.5 Глобальный sweep не трогает живые lease
КОГДА `SweepExpiredLeases` выполняется, а живой run имеет неистёкший lease
ТОГДА run не изменён
ДОЛЖЕН зачищены только run'ы с `lease_until IS NULL OR < now()` (status → crashed,
exit_reason=lease_expired, finished_at, lease_until=NULL)
Тест: integration (store)

### AC-HAPPY.6 Per-robot гранулярность: разные seed-глобы
КОГДА второй рантайм стартует с роботами, НЕ пересекающимися с роботами живого первого
ТОГДА оба рантайма торгуют своими подмножествами
ДОЛЖЕН ни один робот не получил ErrLeaseHeld; ни один run не зачищен соседом
Тест: unit (supervisor на фейках)

### AC-HAPPY.7 Take-over после смерти владельца
КОГДА процесс-владелец умер (run с неистёкшим lease остался) и lease истёк, второй рантайм
выполняет реконсиляцию
ТОГДА `AcquireRun` зачищает мёртвый run (crashed, exit_reason=lease_expired) и захватывает свой
ДОЛЖЕН робот стартован вторым рантаймом штатным путём (fresh-старт, Restore книги из БД);
простой робота ≤ LeaseTTL + 1 тик
Тест: integration (store) + unit (supervisor, два Supervisor с разными InstanceID)

### AC-HAPPY.8 Конфигурация TTL
КОГДА конфиг не задаёт lease_ttl / задаёт через YAML `supervisor.lease_ttl` / env `ROBOT_LEASE_TTL`
ТОГДА применяется дефолт 120s / YAML-значение / env-значение соответственно
ДОЛЖЕН LeaseTTL доходит до SupervisorDeps и используется в AcquireRun/RenewLeases
Тест: unit (config/di)

### AC-HAPPY.9 Lease-off режим (тесты/бэктесты)
КОГДА `InstanceID = ""` (lease выключен)
ТОГДА AcquireRun вставляет run с `(owner_instance=NULL, lease_until=NULL)`;
heartbeat и глобальный sweep не вызываются
ДОЛЖЕН поведение ЖЦ идентично текущему (run не «умирает» по TTL)
Тест: unit (supervisor) + integration (store)

### AC-HAPPY.10 Rate-limited лог конфликта
КОГДА ErrLeaseHeld возникает на каждом тике при живом соседе
ТОГДА Warn-лог «robot held by another instance» пишется не чаще одного раза в 30s на robotID
ДОЛЖЕН общий Error-лог (`reconcile: start run failed`) НЕ записан; робот не в active;
MarkError и scheduleRestart НЕ вызывались
Тест: unit (supervisor, fake logger/RunLifecycle)

### AC-HAPPY.11 Lease-lost: честный отказ от чужой аренды
КОГДА RenewLeases не продлил наш активный run (возврат не содержит его id)
ТОГДА супервизор останавливает runner с ReasonLeaseLost
ДОЛЖЕН onTerm: `Finish(crashed, exit_reason='lease_lost')`; MarkError НЕ вызван
(robots.status не менялся — новый владелец не затронут); scheduleRestart НЕ вызван
(backoff-бюджет не расходуется); следующий тик повторяет AcquireRun
Тест: unit (supervisor)

## Edge cases

### AC-EDGE.1 Миграция на грязных данных (дубли живых run'ов)
КОГДА миграция выполняется на БД, где у робота два живых run'а (мусор старого бага)
ТОГДА pre-clean закрывает все живые run'ы (crashed, exit_reason=pre_lease_cleanup) до создания индекса
ДОЛЖЕН `CREATE UNIQUE INDEX robot_runs_one_live_per_robot` проходит успешно; повторное
применение миграции невозможно (goose-версия), откат удаляет индекс и колонки
Тест: integration (миграция на грязной БД)

### AC-EDGE.2 Legacy-строка с NULL lease
КОГДА живой run имеет `lease_until IS NULL` (legacy/сломанный)
ТОГДА он трактуется как мёртвый: зачищается при Acquire (шаг 1) и глобальным sweep
ДОЛЖЕН exit_reason=lease_expired; первый же тик/старт вычищает
Тест: integration (store)

### AC-EDGE.3 Гонка двух рантаймов за одного робота
КОГДА два рантайма одновременно вызывают AcquireRun одного робота (конкурентные горутины/транзакции)
ТОГДА ровно один INSERT успешен
ДОЛЖЕН второй получил ErrLeaseHeld (unique_violation 23505 → sentinel); два живых run'а
одного робота невозможны (частичный unique index)
Тест: integration (store, конкурентный)

### AC-EDGE.4 Оживший просроченный владелец не мешает новому (7.17)
КОГДА рантайм A замерз > TTL, B take-over'нул робота, A ожил
ТОГДА A: heartbeat-промах → Stop(ReasonLeaseLost) → Finish(crashed, lease_lost) →
повтор Acquire каждый тик
ДОЛЖЕН B продолжает торговать (robots.status=running не менялся); A получает ErrLeaseHeld
с rate-limited Warn; после смерти B — A подхватывает робота
Тест: unit (supervisor, два экземпляра на фейках)

### AC-EDGE.5 Зомби run'а без стартующего рантайма (7.15)
КОГДА живой run с истёкшим lease существует, а его робота никто не стартует (desired=stopped,
процесс умер)
ТОГДА глобальный sweep зачищает его в течение одного тика любого живого рантайма
ДОЛЖЕН CountByStatus('running'/'started') не содержит зомби; робот без живого run'а не стартует
Тест: integration (store) + unit (supervisor вызывает sweep каждый тик при lease-on)

### AC-EDGE.6 Владелец невидим для своих часов (единые часы БД)
КОГДА lease-решения принимаются при расхождении часов хоста и БД
ТОГДА решение о «живости» run'а зависит ТОЛЬКО от `lease_until` по часам БД
ДОЛЖЕН симуляция расхождения через экстремальные значения lease_until (часы БД): run с
lease_until в далёком прошлом БД (например, 2000-01-01) зачищается sweep/Acquire; run с
lease_until в далёком будущем БД (например, 2099-01-01) НЕ зачищается; в обоих случаях
host time.Now() не участвует в предикате — все предикаты `lease_until < now()` и установки
`make_interval` выполняются на стороне SQL
Тест: integration (store, автоматизированный: вставка run'ов с экстремальными lease_until
и проверка поведения sweep/Acquire; сравнения с host-временем в тестовых утверждениях нет)

### AC-EDGE.7 MarkRunning после зачистки соседом (ресуррекция, 7.13)
КОГДА lease истёк между Acquire и MarkRunning (runner.Start долгий), сосед зачистил run
ТОГДА `MarkRunningGuarded` возвращает 0 строк
ДОЛЖЕН sentinel ErrLeaseLost → Stop(ReasonLeaseLost); run НЕ воскресает; робот НЕ регистрируется
в active; при живом run'е соседа UPDATE не словил unique_violation наружу
Тест: integration (store) + unit (supervisor)

### AC-EDGE.8 Смена владельца при смерти B
КОГДА B (текущий владелец) умер, а A — живой «запасной владелец» (ретраит Acquire после lease-lost)
ТОГДА после истечения lease B, A зачищает мёртвый run и стартует робота
ДОЛЖЕН переход без ручного вмешательства; A не был запаркован в errored (backoff-бюджет
не расходовался, AC-HAPPY.11)
Тест: unit (supervisor)

### AC-EDGE.9 Миграция: чистая БД без живых run'ов
КОГДА миграция применяется на БД без живых run'ов
ТОГДА pre-clean — no-op (0 строк)
ДОЛЖЕН индекс создан; финализированные run'ы получают NULL в новых колонках
Тест: integration (миграция)

### AC-EDGE.10 Откат миграции
КОГДА goose down выполняется
ТОГДА индекс и колонки удалены
ДОЛЖЕН повторное применение миграции (goose up) проходит успешно после down
Тест: integration (миграция down/up на тестовой БД, автоматизированный)

## Ошибки

### AC-ERR.1 Транзиентная ошибка heartbeat
КОГДА `RenewLeases` вернул ошибку (БД недоступна/таймаут)
ТОГДА тик НЕ прерывается
ДОЛЖЕН Warn-лог; lease ещё жив (TTL ≫ тик); роботы продолжают торговать; серия ошибок
длиннее TTL → зачистка run'а соседом/при Acquire → AC-HAPPY.11
Тест: unit (supervisor)

### AC-ERR.2 Ошибка AcquireRun при старте робота
КОГДА AcquireRun упал (БД недоступна) в startRobot
ТОГДА робот не стартует, БЕЗ failStart
ДОЛЖЕН Error-лог (общий путь сбоя StartRun); retry следующим тиком; MarkError/backoff НЕ вызывались
Тест: unit (supervisor)

### AC-ERR.3 ErrLeaseHeld — не ошибка робота
КОГДА AcquireRun получил unique_violation от живого run'а соседа
ТОГДА sentinel `ErrLeaseHeld` распознан по коду 23505 (errors.As по pq.Error сквозь pkg/errors)
ДОЛЖЕН AC-HAPPY.10 (rate-limited Warn, без failStart); ErrLeaseHeld пробрасывается без
оборачивания, ломающего errors.As
Тест: integration (store) + unit (supervisor)

### AC-ERR.4 Ошибка глобального sweep
КОГДА SweepExpiredLeases упал (БД недоступна)
ТОГДА тик продолжается
ДОЛЖЕН Warn-лог; повтор на следующем тике; зомби зачищаются, когда БД восстановится
Тест: unit (supervisor)

### AC-ERR.5 Невалидная конфигурация TTL
КОГДА LeaseTTL < 3*IntervalReconcile (или не парсится из env/YAML)
ТОГДА валидация конфига падает на старте процесса
ДОЛЖЕН внятная ошибка валидации; процесс не стартует с некорректной арендой
Тест: unit (config)

### AC-ERR.6 Ошибка MarkRunning (транзиентная БД)
КОГДА MarkRunningGuarded упал с ошибкой БД (не 0 строк)
ТОГДА Warn как сегодня (supervisor.go:320-322), робот продолжает старт
ДОЛЖЕН следующий тик heartbeat проверит владение; ложные живые run'ы исключены sweep
Тест: unit (supervisor)

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда (интеграционные тесты store — только реальная БД, TEST_DATABASE_URL)
- core/logger — при правках логирования супервизора (порядок полей zap)
- domain/store — схема robot_runs, миграции, паттерны store
