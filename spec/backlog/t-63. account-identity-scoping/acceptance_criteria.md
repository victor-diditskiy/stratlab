# Критерии приёмки: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ
Ревизия: 3
Основано на requirements revision: 3
Дата: 2026-10-01
Изменения ревизии: DEC-009; typed legacy recovery отделён от unknown raw history. Два прежних AC сохранены как tombstones; добавлены refusal/restart/pre-RPC/concurrency/runbook проверки.

## 1. Стратегия приёмки

Единственный нормативный источник поведения — [requirements.md](requirements.md), ревизия 3.
Это проект проверок, а не отчёт об их прохождении. ASM-001 закрыт DEC-008; AC-DATA-015 проверяет
соблюдение подтверждённого пользователем контракта и корректное указание источника.

- Unit/contract проверяют валидацию, lifecycle и границы DTO; component — передачу scope и конечные эффекты ошибок.
- Store-integration доказывает сохранность данных, ограничения и конкуренцию независимых соединений.
- Один e2e-offline сценарий проверяет совместную работу двух одноаккаунтных сборок; живой брокер не используется.
- Static evidence предназначен для контрактов API, конфигов, документации и границ поставки; он не заменяет проверку runtime/БД.
- Случаи с одинаковым триггером и исходом объединены в таблицы параметров внутри одного AC. Разные исходы разделены.
- Полное декартово произведение статусов/счетов/транспортов не требуется; критичные порядки событий и все перечисленные варианты обязательны.

Общие обозначения и оракулы:

- A и B — разные непустые account, R1/R2 — разные robot UUID. Для migration baseline account отсутствует;
  после backfill A=`1993176`, а новые записи B создаются отдельно. Все IDs/секретные маркеры синтетические.
- «Снимок не изменён» означает сравнение относящихся к сценарию строк/полей, связей, audit и гейтов до/после;
  изменения диагностических counters/logs допустимы. Технические поля времени исключаются только там, где это разрешено контрактом.
- «Нет эффекта» проверяется по сохранённым данным и наблюдаемым runner/lease/RPC/apply действиям,
  а не только по возвращённому error. В негативном тесте обязательна валидная контрольная операция,
  чтобы отказ не объяснялся отсутствием setup.
- Для component/unit используются фейки брокера/хранилища, fake clock и управляемые barriers.
  Для store-integration — реальная тестовая БД, независимые соединения и чтение после завершения транзакций.
- При restart создаётся новый экземпляр компонентов без старых maps/caches, остаются только durable данные.
  Crash boundary задаётся остановкой fixture на подтверждённом шаге, без ожидания случайной гонки.
- Если иной evidence не указан, оракул — точные значения из «ДОЛЖЕН» и отсутствие эффектов из «НЕ ДОЛЖЕН»;
  исполнение синхронное либо управляется завершением операций, без sleep как доказательства.

Практическая основа уровней: [testing skill](../../../.claude/skills/core/testing.md),
[store identity tests](../../../internal/store/robot_infra_store_test.go),
[dual-ID tests](../../../internal/store/order_store_exec_id_test.go),
[trade tests](../../../internal/store/finam_trade_store_test.go),
[early events](../../../internal/trading_robot/position/order_apply_test.go),
[executor failures](../../../internal/trading_robot/executor/executor_test.go),
[metrics contracts](../../../internal/monitoring/metrics_test.go).
Текущие тесты не являются доказательством новых AC; в частности пустая строка exec_id не заменяет настоящий SQL NULL.

## 2. Матрица покрытия требований

| Requirement | Acceptance criteria | Роли сценариев | Уровень | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-HAPPY-002, AC-HAPPY-005, AC-EDGE-008, AC-REC-003, AC-OBS-001, AC-COMP-005, AC-SEC-004 | positive, isolation, boundary, negative, recovery, observability, compatibility, security | component, store-integration, e2e-offline | покрыто |
| REQ-INV-002 | AC-HAPPY-001, AC-STATE-005, AC-EDGE-006, AC-CONC-001, AC-CONC-002, AC-CONF-002 | positive, idempotency, state, compatibility, boundary, identity, concurrency, uniqueness, isolation | store-integration, contract | покрыто |
| REQ-INV-003 | AC-HAPPY-003, AC-STATE-005, AC-DATA-016 | positive, contract, state, compatibility, negative, identity | component, store-integration | покрыто |
| REQ-INV-004 | AC-HAPPY-004, AC-DATA-006, AC-DATA-009, AC-ERR-006, AC-ERR-015, AC-SEC-001, AC-SEC-003, AC-SEC-005, AC-SEC-006 | positive, boundary, negative, atomicity, identity, security | component, store-integration, contract | покрыто |
| REQ-INV-005 | AC-STATE-005, AC-DATA-010, AC-DATA-016, AC-CONC-009, AC-COMP-003 | state, compatibility, negative, identity, concurrency, atomicity | store-integration, static | покрыто |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-002, AC-ERR-001 | positive, isolation, boundary, negative | component | покрыто |
| REQ-FUNC-002 | AC-EDGE-001, AC-ERR-001 | boundary, observability, negative | component | покрыто |
| REQ-FUNC-003 | AC-HAPPY-002, AC-ERR-002 | positive, isolation, negative, validation | component | покрыто |
| REQ-FUNC-004 | AC-HAPPY-002, AC-ERR-004, AC-ERR-013 | positive, isolation, error, partial-state, recovery, validation | component | покрыто |
| REQ-FUNC-005 | AC-HAPPY-002, AC-ERR-003 | positive, isolation, negative, determinism | component | покрыто |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-EDGE-008, AC-CONC-001 | positive, idempotency, state, negative, boundary, concurrency, uniqueness | store-integration, component | покрыто |
| REQ-FUNC-007 | AC-HAPPY-005, AC-STATE-004 | positive, boundary, isolation, state, stale-result | store-integration, unit | покрыто |
| REQ-FUNC-008 | AC-STATE-004, AC-COMP-005, AC-SEC-003, AC-SEC-004 | state, stale-result, compatibility, isolation, recovery, security, negative | unit, e2e-offline, component, store-integration | покрыто |
| REQ-FUNC-009 | AC-HAPPY-003, AC-SEC-005 | positive, contract, security, negative | component | покрыто |
| REQ-FUNC-010 | AC-HAPPY-005, AC-STATE-006, AC-DATA-011, AC-EDGE-003, AC-CONC-004 | positive, boundary, isolation, state, idempotency, concurrency, snapshot | store-integration | покрыто |
| REQ-FUNC-011 | AC-HAPPY-004, AC-SEC-006, AC-NFR-002 | positive, boundary, security, negative, resources | component, unit | покрыто |
| REQ-FUNC-012 | AC-HAPPY-004, AC-EDGE-005, AC-ERR-006, AC-ERR-008 | positive, boundary, negative, identity, error | component, unit | покрыто |
| REQ-STATE-001 | AC-STATE-001, AC-STATE-002, AC-CONC-003 | state, negative, compatibility, concurrency | component, store-integration | покрыто |
| REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005 | state, stale-result, error | unit | покрыто |
| REQ-STATE-003 | AC-STATE-006, AC-DATA-011, AC-CONC-004 | state, idempotency, positive, boundary, concurrency, snapshot | store-integration | покрыто |
| REQ-STATE-004 | AC-STATE-005, AC-DOC-002 | state, compatibility, documentation, residual-risk | store-integration, static | покрыто |
| REQ-STATE-005 | AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-DOC-002 | boundary, observability, isolation, negative, documentation, residual-risk | component, static | покрыто |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002, AC-CONC-003 | concurrency, uniqueness, isolation, state | store-integration | покрыто |
| REQ-CONC-002 | AC-DATA-006, AC-DATA-009, AC-DATA-012, AC-CONC-009, AC-SEC-003 | negative, atomicity, concurrency, security | store-integration, component | покрыто |
| REQ-CONC-003 | AC-CONC-005, AC-CONC-006, AC-CONC-010 | concurrency, idempotency, negative, isolation | store-integration | покрыто |
| REQ-CONC-004 | AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-ERR-007 | concurrency, idempotency, negative, isolation, identity | store-integration, component | покрыто |
| REQ-CONC-005 | AC-CONC-004 | concurrency, snapshot | store-integration | покрыто |
| REQ-CONC-006 | AC-CONC-007, AC-CONC-008 | concurrency, idempotency, negative | store-integration | покрыто |
| REQ-DATA-001 | AC-HAPPY-001, AC-DATA-001, AC-DATA-016, AC-DATA-017, AC-CONF-004 | positive, idempotency, migration, compatibility, negative, identity, uniqueness, boundary | store-integration, static, contract | покрыто |
| REQ-DATA-002 | AC-HAPPY-003, AC-DATA-005, AC-DATA-008, AC-REC-003, AC-CONF-001 | positive, contract, boundary, negative, recovery, isolation | component, store-integration, contract | покрыто |
| REQ-DATA-003 | AC-DATA-006, AC-DATA-007, AC-DATA-016 | negative, atomicity, positive, boundary, identity | store-integration | покрыто |
| REQ-DATA-004 | AC-DATA-007, AC-DATA-009, AC-REC-006 | positive, boundary, negative, atomicity | store-integration | покрыто |
| REQ-DATA-005 | AC-DATA-001, AC-DATA-002 | migration, compatibility, boundary | store-integration | покрыто |
| REQ-DATA-006 | AC-DATA-001, AC-DATA-002, AC-EDGE-009, AC-REC-004 | migration, compatibility, boundary, negative, recovery, idempotency | store-integration, component | покрыто |
| REQ-DATA-007 | AC-DATA-003, AC-COMP-002 | migration, negative, compatibility | store-integration, component | покрыто |
| REQ-DATA-008 | AC-DATA-004, AC-DATA-017 | migration, idempotency, uniqueness | store-integration, static | покрыто |
| REQ-DATA-009 | AC-DATA-008, AC-EDGE-007, AC-COMP-005, AC-SEC-004 | positive, contract, boundary, negative, compatibility, isolation, recovery, security | store-integration, e2e-offline | покрыто |
| REQ-DATA-016 | AC-DATA-015, AC-EDGE-009, AC-EDGE-007, AC-CONC-005, AC-REC-007, AC-REC-002, AC-ERR-007, AC-ERR-014 | evidence, compatibility, boundary, negative, concurrency, idempotency, recovery, crash, identity, isolation | static, contract, store-integration, component | покрыто |
| REQ-DATA-011 | AC-CONC-005, AC-REC-002 | concurrency, idempotency, recovery, crash | store-integration, component | покрыто |
| REQ-DATA-012 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008 | idempotency, boundary, negative, concurrency | component, store-integration | покрыто |
| REQ-DATA-013 | AC-DATA-015 | evidence, compatibility | static, contract | покрыто |
| REQ-DATA-014 | AC-DATA-010, AC-DATA-011, AC-CONC-009 | negative, compatibility, positive, boundary, concurrency, atomicity | store-integration | покрыто |
| REQ-DATA-015 | AC-DATA-012 | atomicity, negative | store-integration | покрыто |
| REQ-REC-001 | AC-REC-003, AC-COMP-005, AC-SEC-001, AC-SEC-002 | recovery, isolation, compatibility, security, negative, positive | component, e2e-offline, contract | покрыто |
| REQ-REC-007 | AC-REC-007, AC-REC-002 | recovery, idempotency, crash | component, store-integration | покрыто |
| REQ-REC-008 | AC-EDGE-009, AC-EDGE-005, AC-REC-008, AC-ERR-014, AC-DOC-004 | boundary, compatibility, negative, recovery, isolation, identity, documentation, residual-risk | store-integration, unit, component, static | покрыто |
| REQ-REC-004 | AC-REC-004, AC-REC-005 | recovery, boundary, idempotency, negative | component, store-integration | покрыто |
| REQ-REC-005 | AC-REC-005, AC-REC-006 | negative, recovery, boundary | store-integration | покрыто |
| REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-REC-007, AC-REC-004, AC-REC-008, AC-COMP-004 | idempotency, boundary, negative, concurrency, recovery, isolation, compatibility | component, store-integration | покрыто |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | negative, boundary, validation, determinism, error, partial-state, recovery | component | покрыто |
| REQ-ERR-002 | AC-DATA-014, AC-EDGE-007, AC-CONC-006, AC-CONC-008, AC-REC-005, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-SEC-006 | negative, idempotency, boundary, concurrency, recovery, identity, error, isolation, security | component, store-integration | покрыто |
| REQ-ERR-003 | AC-DATA-013, AC-ERR-008, AC-SEC-004 | idempotency, boundary, error, negative, security | component, store-integration | покрыто |
| REQ-ERR-004 | AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012 | error, external-effect, recovery, terminal, cancellation, lifecycle | component | покрыто |
| REQ-ERR-005 | AC-ERR-005, AC-ERR-012, AC-ERR-013 | error, state, cancellation, lifecycle, recovery, validation | unit, component | покрыто |
| REQ-ERR-006 | AC-CONC-010, AC-REC-008, AC-ERR-014, AC-ERR-015, AC-DOC-004 | concurrency, negative, isolation, recovery, identity, security, documentation, residual-risk | store-integration, component, static | покрыто |
| REQ-CONF-001 | AC-DATA-005, AC-ERR-002, AC-CONF-001, AC-CONF-006 | boundary, negative, validation, compatibility, configuration | store-integration, component, contract, static | покрыто |
| REQ-CONF-002 | AC-DATA-005, AC-CONF-002, AC-CONF-003 | boundary, negative, positive | store-integration, contract | покрыто |
| REQ-CONF-003 | AC-EDGE-006, AC-CONF-004, AC-CONF-005 | boundary, identity, compatibility, negative | store-integration, contract | покрыто |
| REQ-CONF-004 | AC-HAPPY-002, AC-EDGE-002, AC-CONF-001, AC-SEC-003, AC-SEC-005 | positive, isolation, boundary, negative, security | component, contract, store-integration | покрыто |
| REQ-CONF-005 | AC-CONF-006 | compatibility, configuration | static, contract | покрыто |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-002 | observability, isolation, lifecycle | store-integration, component | покрыто |
| REQ-OBS-002 | AC-OBS-003, AC-OBS-005 | observability, error, recovery, compatibility | component, contract | покрыто |
| REQ-OBS-003 | AC-EDGE-001, AC-OBS-004, AC-SEC-007 | boundary, observability, negative, security | component, contract | покрыто |
| REQ-OBS-004 | AC-OBS-001, AC-OBS-002, AC-OBS-005, AC-SEC-007, AC-DOC-003 | observability, isolation, lifecycle, compatibility, security, documentation | store-integration, component, contract, static | покрыто |
| REQ-SEC-001 | AC-SEC-001, AC-SEC-002 | security, negative, positive | contract | покрыто |
| REQ-SEC-002 | AC-OBS-004, AC-SEC-003, AC-SEC-004, AC-SEC-005, AC-SEC-007 | observability, negative, security | contract, component, store-integration | покрыто |
| REQ-NFR-001 | AC-HAPPY-005, AC-SEC-006, AC-NFR-001, AC-NFR-002 | positive, boundary, isolation, security, negative, concurrency, resources | store-integration, component, unit | покрыто |
| REQ-COMP-001 | AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-002, AC-DOC-001 | migration, compatibility, negative, documentation | store-integration, e2e-offline, component, static | покрыто |
| REQ-COMP-002 | AC-COMP-003, AC-DOC-001 | compatibility, negative, documentation | store-integration, static | покрыто |
| REQ-COMP-003 | AC-HAPPY-003, AC-STATE-002, AC-ERR-009, AC-OBS-005, AC-COMP-004 | positive, contract, state, compatibility, error, external-effect, observability, idempotency | component, contract, store-integration | покрыто |
| REQ-COMP-004 | AC-COMP-005, AC-DOC-003 | compatibility, isolation, recovery, documentation | e2e-offline, static | покрыто |
| REQ-DOC-001 | AC-COMP-001, AC-COMP-002, AC-DOC-001 | compatibility, migration, negative, documentation | e2e-offline, component, static | покрыто |
| REQ-DOC-002 | AC-DOC-002 | documentation, residual-risk | static | покрыто |
| REQ-DOC-003 | AC-CONF-006, AC-DOC-003 | compatibility, configuration, documentation | static, contract | покрыто |
| REQ-DOC-004 | AC-DOC-004 | documentation, residual-risk | static | покрыто |

Неактивные REQ-DATA-010, REQ-REC-002/003/006 и AC-REC-001/AC-EDGE-004 сохранены как tombstones;
в active coverage не участвуют.

## 3. Основные сценарии

### AC-HAPPY-001 — Повторная регистрация пары
Требования: REQ-INV-002, REQ-FUNC-006, REQ-DATA-001.
Уровень: store-integration. Роли: positive, idempotency.

ДАНО существующая running-строка `(A,name)` и отдельная `(B,name)`.
КОГДА выполняется повторная регистрация `(A,name)`.
ТОГДА возвращается робот A.
ДОЛЖЕН сохраниться его UUID, локальное name и одна строка пары; lookup по account/name и UUID возвращает ту же identity.
НЕ ДОЛЖЕН измениться робот B или появиться account-префикс в name.

### AC-HAPPY-002 — Bootstrap применяет выбранный проверенный набор
Требования: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001.
Уровень: component. Роли: positive, isolation.

ДАНО общий источник с двумя валидными конфигами A, идентичным дублем одного из них и конфигом B; процесс A.
КОГДА выполняется bootstrap, а после полной валидации источник предлагает другую версию файла.
ТОГДА применяется исходный проверенный набор A.
ДОЛЖНЫ регистрироваться ровно две пары A с проверенными параметрами; дубль и пропуск B диагностируются.
НЕ ДОЛЖНЫ применяться поздняя подмена, B или вызовы стратегии/RPC ради валидации.
Evidence: барьер между окончанием валидации и применением; журнал регистраций и запуска; перестановки порядка файлов.

### AC-HAPPY-003 — Явный account команды открытия и закрытия
Требования: REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003.
Уровень: component. Роли: positive, contract.

ДАНО робот A; для close существует позиция A; fake broker принимает заявки.
КОГДА обрабатывается согласованная команда своего счёта (отдельные строки параметров: open, close).
ТОГДА до брокерской границы доходит account A.
ДОЛЖНЫ account draft/позиции, risk boundary и request совпадать с A; close сохраняет account позиции; comment содержит исходные UUID.
НЕ ДОЛЖЕН account выбираться из стратегии или заменяться глобальным default.
Evidence: перехват границ DTO и фактического fake RPC; один вызов для одной команды.

### AC-HAPPY-004 — Ранний известный факт до runner
Требования: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004.
Уровень: component. Роли: positive, boundary.

ДАНО книга A без сегмента, сохранённая позиция своего робота, корректная метка и отсутствие локального order.
КОГДА приходит согласованное раннее order-событие A.
ТОГДА событие применяется по подтверждённой позиции.
ДОЛЖЕН существовать один сегмент; последующий фасад использует его, а применение имеет ожидаемый эффект события.
НЕ ДОЛЖЕН создаваться второй сегмент или теряться факт только из-за отсутствия runner/order.

### AC-HAPPY-005 — Scoped реестр и число роботов
Требования: REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001.
Уровень: store-integration. Роли: positive, boundary, isolation.

ДАНО по два робота A в каждом из пяти статусов running/stopped/error/pending_stop/terminated и три робота B.
КОГДА читаются реестр, отдельный count и снимок состава A.
ТОГДА доступны все десять роботов A.
ДОЛЖНЫ count и размер снимка равняться 10; статусы для START/STOP/restart не пропущены.
НЕ ДОЛЖНЫ строки B выходить за границу хранилища или count превращаться в число runners/configs.

## 4. Состояния и переходы

### AC-STATE-001 — Seed сохраняет запрет запуска
Требования: REQ-STATE-001, REQ-FUNC-006.
Уровень: component. Роли: state, negative.

ДАНО существующая пара A в stopped, error или pending_stop; каждый статус — отдельная строка параметров.
КОГДА выполняется seed с валидным конфигом этой пары.
ТОГДА возвращается тот же робот с запретом запуска.
ДОЛЖНЫ сохраниться UUID и статус; число стартов runner равно 0.
НЕ ДОЛЖНЫ seed/upsert переводить его в running или сбрасывать запрет через новую identity.

### AC-STATE-002 — Восстановление terminated сохраняется
Требования: REQ-STATE-001, REQ-COMP-003.
Уровень: component. Роли: state, compatibility.

ДАНО валидная пара A в terminated, запуск разрешён действующей lease policy.
КОГДА происходит bootstrap этой пары.
ТОГДА применяется прежняя семантика восстановления.
ДОЛЖНЫ сохраниться UUID и история, целевой статус — running с обычным запуском своего runner.
НЕ ДОЛЖЕН terminated трактоваться как config_missing или новый ручной stop.

### AC-STATE-003 — Исчезнувший UUID не стартует из intent
Требования: REQ-STATE-002.
Уровень: unit. Роли: state, stale-result.

ДАНО pending restart с кешированным robot A; актуальное успешное чтение не содержит его UUID.
КОГДА наступает срок restart и выполняется reconcile.
ТОГДА intent удаляется.
ДОЛЖНЫ число новых run/lease/runner быть 0 и повторный тик не пытаться запустить кешированного робота.
НЕ ДОЛЖЕН intent.robot заменять актуальный реестр.
Evidence: fake clock, два управляемых тика, журнал side effects.

### AC-STATE-004 — Актуальный запрет отменяет отложенный запуск
Требования: REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008.
Уровень: unit. Роли: state, stale-result.

ДАНО pending restart running-робота A; актуальная строка содержит запрещающий запуск статус.
КОГДА выполняется просроченный restart.
ТОГДА используется актуальное право запуска.
ДОЛЖЕН старт быть отклонён до acquire/runner.
НЕ ДОЛЖЕН старый статус из intent обходить остановку; error чтения здесь не подменяется запрещающим статусом.

### AC-STATE-005 — Смена account/name создаёт отдельную identity
Требования: REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005.
Уровень: store-integration. Роли: state, compatibility.

ДАНО `(A,name)` с позицией, order/trade, run и сохранённой историей; целевая пара отсутствует.
КОГДА регистрируется новая пара (параметры: `(B,name)`, `(A,new_name)`).
ТОГДА создаётся отдельный робот.
ДОЛЖЕН новый UUID отличаться; прежние ссылки, account и статусы истории сохраняются.
НЕ ДОЛЖНЫ регистрация B останавливать A, переносить историю или требовать автоматического handover.

### AC-STATE-006 — Статус не меняет членство
Требования: REQ-STATE-003, REQ-FUNC-010.
Уровень: store-integration. Роли: state, idempotency.

ДАНО счёт A с известным набором UUID.
КОГДА выполняется status-only изменение, lifecycle restart либо повтор seed (отдельные варианты).
ТОГДА состав остаётся прежним.
ДОЛЖНЫ список UUID и count совпасть с исходными; если версия состава существует, она также неизменна.
НЕ ДОЛЖНЫ running/stop/restart считаться INSERT/DELETE членства.

## 5. Данные и persistence

### AC-DATA-001 — Backfill четырёх таблиц
Требования: REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001.
Уровень: store-integration. Роли: migration, compatibility.

ДАНО старая схема с robots/positions во всех допустимых статусах и orders/trades; сохранён снимок полей и связей.
КОГДА выполняется штатная миграция t-63 в остановленном окружении.
ТОГДА все существовавшие строки четырёх таблиц принадлежат `1993176`.
ДОЛЖНЫ совпасть количество строк, UUID/name, статусы, конфигурации, broker IDs и ссылки; account непустой и не NULL.
НЕ ДОЛЖНЫ появиться новые роботы, префиксы, удалённые строки или зависимость от account процесса.
Evidence: независимые fixtures с отсутствующим и отличающимся process account; полное сравнение сохранённых колонок.

### AC-DATA-002 — Миграция сохраняет сирот
Требования: REQ-DATA-005, REQ-DATA-006.
Уровень: store-integration. Роли: migration, boundary.

ДАНО допустимая legacy-схемой order/trade история с пустыми/оборванными ссылками и отсутствующими родителями.
КОГДА выполняется миграция.
ТОГДА сироты сохраняются с account `1993176`.
ДОЛЖНЫ исходные IDs/ссылки и содержимое остаться теми же; миграция завершается без отказа по одному отсутствию родителей.
НЕ ДОЛЖНЫ создаваться фиктивные robot/position/run или происходить автоматическая атрибуция.
Evidence: fixtures воспроизводят реально допускаемые старой схемой строки, а не отключают новые ограничения для runtime-вставки.

### AC-DATA-003 — Противоречащие существующие связи блокируют миграцию
Требования: REQ-DATA-007, REQ-COMP-001.
Уровень: store-integration. Роли: migration, negative.

ДАНО legacy order/trade с существующими position/run/robot, чьи владельцы противоречат друг другу.
КОГДА выполняется структурная проверка миграции.
ТОГДА успешное завершение поставки блокируется.
ДОЛЖНЫ быть различимый отказ и идентифицируемая противоречащая связь.
НЕ ДОЛЖНЫ исправляться account/владелец переносом истории, удаляться факты или выдаваться готовность запуска.
Evidence: разные роботы одного счёта обязательны; отсутствующий родитель сам по себе проверяется отдельно AC-DATA-002.

### AC-DATA-004 — Повтор мигратора не переназначает новые данные
Требования: REQ-DATA-008.
Уровень: store-integration. Роли: migration, idempotency.

ДАНО выполненная миграция и новые строки B, включая name/broker IDs, совпадающие со строками A.
КОГДА повторно запускается мигратор.
ТОГДА уже применённое назначение не выполняется над новыми строками.
ДОЛЖЕН весь снимок данных A/B сохраниться без дублей.
НЕ ДОЛЖНЫ строки B получить `1993176` или потерять свой ключ.

### AC-DATA-005 — Обязательный account без default
Требования: REQ-DATA-002, REQ-CONF-002, REQ-CONF-001.
Уровень: store-integration. Роли: boundary, negative.

ДАНО новая схема и валидные родители каждого типа факта.
КОГДА прямо записывается robot/position/order/trade с отсутствующим, NULL или пустым account (параметризованные случаи).
ТОГДА запись отвергается.
ДОЛЖНЫ остаться прежнее число строк и непустой account всех сохранённых фактов; схема не имеет постоянного account default.
НЕ ДОЛЖЕН runtime/env/БД автоматически назначать A; контрольная запись с явным согласованным account принимается.

### AC-DATA-006 — Прямая запись позиции с неверным владельцем
Требования: REQ-DATA-003, REQ-CONC-002, REQ-INV-004.
Уровень: store-integration. Роли: negative, atomicity.

ДАНО R1/R2 на A и R3 на B; известны их runs.
КОГДА в БД прямо создаётся позиция с несовместимой парой robot/account или run другого robot, в том числе на A.
ТОГДА несогласованная позиция не сохраняется.
ДОЛЖЕН быть отказ целостности без позиции и связанных audit-фактов.
НЕ ДОЛЖНА проверка только в Go быть единственной защитой; контрольная согласованная запись принимается.

### AC-DATA-007 — Свой старый run допустим
Требования: REQ-DATA-003, REQ-DATA-004.
Уровень: store-integration. Роли: positive, boundary.

ДАНО robot A с прежним и новым run и позицией прежнего run.
КОГДА сохраняется согласованный факт (позиция со своим старым run; close order/trade с новым run — отдельные варианты).
ТОГДА принадлежность принимается.
ДОЛЖНЫ account, robot и предоставленный собственный run сохраниться; position.run_id остаётся исходным.
НЕ ДОЛЖНО требоваться равенство run закрывающего факта и run открытия позиции.

### AC-DATA-008 — Account сохраняется при записи и чтении фактов
Требования: REQ-DATA-002, REQ-DATA-009.
Уровень: store-integration. Роли: positive, contract.

ДАНО согласованные robots/positions/orders/trades A и B, включая одинаковые строки broker IDs между счетами.
КОГДА создаются и затем читаются факты через поддержанные scoped lookup/read-model операции.
ТОГДА account и атрибуция восстанавливаются из сохранённых данных.
ДОЛЖНЫ быть независимые факты A/B, каждый lookup возвращает только свой account.
НЕ ДОЛЖНЫ key conflict другого счёта подавлять INSERT или связывать факты разных счетов.

### AC-DATA-009 — Прямой order/trade write не обходит владельцев
Требования: REQ-DATA-004, REQ-INV-004, REQ-CONC-002.
Уровень: store-integration. Роли: negative, atomicity.

ДАНО валидные родители; в запросе известного order/trade ровно одна ссылка принадлежит другому robot/account.
КОГДА вызывается прямой store create/change/link-position (каждая операция — отдельный параметризованный вариант).
ТОГДА несогласованная операция отвергается.
ДОЛЖНЫ исходные строки, aliases и связи остаться прежними; ошибка различает конфликт владельцев.
НЕ ДОЛЖНЫ одинаковый account разных роботов или обход live-handler делать запись допустимой.

### AC-DATA-010 — Удаление робота с историей запрещено
Требования: REQ-INV-005, REQ-DATA-014.
Уровень: store-integration. Роли: negative, compatibility.

ДАНО robot в одном из существующих статусов; есть хотя бы один связанный run/position/order/trade/event/audit.
КОГДА выполняется scoped Delete; отдельно проверяется прямая попытка каскадного удаления родителя для FK-связей.
ТОГДА история сохраняется.
ДОЛЖЕН Delete отказать, а количество и содержимое связанных строк остаться прежними.
НЕ ДОЛЖНЫ stop/error или отсутствие активного runner разрешать удаление; факты вне FK также учитываются store-контрактом.
Evidence: по одному виду истории в fixture, чтобы наличие run не скрывало пропуск проверки trades/events/audit.

### AC-DATA-011 — Удаление пустого своего робота
Требования: REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003.
Уровень: store-integration. Роли: positive, boundary.

ДАНО robot A без истории и отдельный robot B.
КОГДА выполняется допустимый scoped Delete A.
ТОГДА удаляется только пустая строка A.
ДОЛЖНЫ count A уменьшиться на 1 и снимок состава отразить отсутствие UUID; если есть версия, она меняется согласованно.
НЕ ДОЛЖНЫ измениться B или несвязанные исторические данные.

### AC-DATA-012 — Rollback принятой внешней транзакции
Требования: REQ-DATA-015, REQ-CONC-002.
Уровень: store-integration. Роли: atomicity, negative.

ДАНО изменяемая операция t-63, которая по своему контракту принимает внешнюю транзакцию, и согласованная запись.
КОГДА после вызова этой операции внешняя транзакция откатывается.
ТОГДА её изменения не видны независимому читателю.
ДОЛЖНЫ сохраниться исходные строки и отсутствие частично зафиксированных связей/audit.
НЕ ДОЛЖЕН внутренний commit переживать rollback владельца транзакции.
Evidence: инвентаризация таких операций в constraints; reserve/admission repair позиции t-59/t-36 этим AC не принимается.

### AC-DATA-013 — Совместимый повтор сделки
Требования: REQ-DATA-012, REQ-REC-009, REQ-ERR-003.
Уровень: component. Роли: idempotency, boundary.

ДАНО сохранённый trade A с доказанной канонической заявкой.
КОГДА приходит повтор того же ключа с тем же содержимым; варианты — другой доказанный alias, size `1.0`/`1.00`, другое время получения/created_at.
ТОГДА повтор распознаётся как no-op.
ДОЛЖНЫ остаться один факт и прежние aggregates/apply-count.
НЕ ДОЛЖЕН возникнуть ложный conflict из-за представления числа, alias или времени получения.

### AC-DATA-014 — Противоречащий повтор сделки
Требования: REQ-DATA-012, REQ-ERR-002, REQ-REC-009.
Уровень: component. Роли: negative, idempotency.

ДАНО сохранённый trade A; в повторе того же ключа изменено одно поле robot/position/canonical order/symbol/side/size/price.
КОГДА такой повтор проходит live или recovery путь (один изменённый фактор на случай).
ТОГДА он отклоняется как content/identity conflict.
ДОЛЖНЫ прежний факт и агрегаты остаться без изменений, а conflict отличаться от replay и DB unavailable.
НЕ ДОЛЖНЫ произойти overwrite, дополнительный apply, финансовая correction или обход отказа fallback-ом.

### AC-DATA-015 — Принятый контракт broker IDs
Требования: REQ-DATA-013, REQ-DATA-016.
Уровень: static, contract. Роли: evidence, compatibility.

ДАНО DEC-008 и схема D3; одна заявка/сделка наблюдаются на Д1 и Д2 с теми же соответствующими IDs.
КОГДА проверяются ключи и повторная обработка фактов.
ТОГДА дата не создаёт новую identity; OrderId и trade_id не переиспользуются для других объектов.
ДОЛЖНЫ keys учитывать account; OrderId и ExecId сохраняться как разные типы со связью 1:1;
источник этих свойств — явное подтверждение пользователя, а не вымышленная гарантия публичной документации.
НЕ ДОЛЖНЫ ExecId подставляться в OrderId или равные строки разных типов автоматически объединяться.
Для нового ответа только с ExecId проверяются неизвестный OrderId и отдельно сохранённый ExecId,
включая execution result и позиционные ссылки; последующее O/E доказывает связь без второго факта.
Evidence: DEC-008, contract fixtures Д1/Д2, O=E для доказанной пары и равные строки у разных заявок
(AC-EDGE-007), конфликт второго ExecId для уже доказанного OrderId. Fixture проверяет принятый
контракт, а ручное наблюдение Д1/Д2 не выдается за самостоятельное доказательство всех его свойств.

### AC-DATA-016 — Сохранённый account неизменен
Требования: REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003.
Уровень: store-integration. Роли: negative, identity.

ДАНО robot UUID A и его историческая позиция с сохранёнными связями.
КОГДА через доступный контракт изменения предпринимается попытка сменить account существующего robot UUID или позиции на B.
ТОГДА переназначение не выполняется.
ДОЛЖЕН контракт явно исключать такое изменение либо давать отказ; свежий reader видит исходный account и историю.
НЕ ДОЛЖНЫ cascade, запись полной модели или изменение JSON обходить неизменность; регистрация новой пары проверяется AC-STATE-005.
Evidence: инвентаризация всех доступных writers identity и прямые storage-проверки заявленных гарантий; новые полномочия DB-администратора не моделируются как API сервиса.

### AC-DATA-017 — Уникальность пары сохраняется при смене схемы
Требования: REQ-DATA-008, REQ-DATA-001.
Уровень: store-integration, static. Роли: migration, uniqueness.

ДАНО старая глобальная уникальность name и переход к паре account/name в окне D1.
КОГДА проверяются этапы миграционного перехода и итоговая схема.
ТОГДА запрет дубля одной пары сохраняется на всём переходе.
ДОЛЖЕН повтор той же пары отвергаться ограничениями хранения; после завершения одинаковое name другого account допустимо.
НЕ ДОЛЖЕН существовать доступный writers промежуток схемы без гарантии уникальности пары.
Evidence: static разбор видимых состояний миграции вместе с D1; store-integration проверяет фактические ограничения, а не только имена индексов.

## 6. Граничные случаи

### AC-EDGE-001 — Достоверно пустой источник
Требования: REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003.
Уровень: component. Роли: boundary, observability.

ДАНО доступный корректно перечисляемый источник без совпадений, в БД есть свои ранее зарегистрированные роботы.
КОГДА выполняется seed A.
ТОГДА он сообщает достоверно пустой выбранный набор.
ДОЛЖЕН лог содержать account A и отсутствие конфигов; seed не добавляет строки.
НЕ ДОЛЖНЫ пустота объявляться ошибкой доступа, доказательством нулевого DB count или основанием config_missing/delete.
Evidence: результат supervisor для своих DB-строк не фиксируется как «обязательно нет runners»: это граница t-61.

### AC-EDGE-002 — Источник содержит только чужие конфиги
Требования: REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004.
Уровень: component. Роли: boundary, isolation.

ДАНО валидный источник только B и процесс A.
КОГДА выполняется bootstrap A.
ТОГДА чужие конфиги штатно пропускаются.
ДОЛЖНЫ число регистраций и запусков B равняться 0, а отсутствие выбранных конфигов A диагностироваться.
НЕ ДОЛЖНЫ статусы, runs, leases B измениться; собственные DB-строки A не объявляются удалёнными.

### AC-EDGE-003 — Пустой счёт
Требования: REQ-FUNC-010.
Уровень: store-integration. Роли: boundary.

ДАНО в БД есть только роботы B.
КОГДА читаются count и снимок A.
ТОГДА возвращается пустой состав A.
ДОЛЖНЫ count=0 и список=[] относиться к одному состоянию.
НЕ ДОЛЖНЫ возвращаться число B, nil-ошибка как отсутствие БД или отрицательный count.

### AC-EDGE-004 — SUPERSEDED BY AC-EDGE-009

Неактивный сценарий revision 2; заменён по DEC-009. Прежний текст:

Настоящий legacy NULL alias
Требования: REQ-REC-003.
Уровень: store-integration. Роли: boundary, compatibility.

ДАНО две старые заявки с разными order IDs; exec_id одной — SQL NULL после исторического добавления колонки, другой — пустая строка.
КОГДА выполняется миграция account и scoped чтение/поиск обеих заявок.
ТОГДА обе читаются независимо.
ДОЛЖНЫ сохраниться их identity и семантика отсутствующего alias.
НЕ ДОЛЖНЫ быть Scan error, ложное объединение по NULL/пустоте или потеря строки.

### AC-EDGE-009 — Legacy NULL/empty сохраняется без присвоения типа
Требования: REQ-REC-008, REQ-DATA-006, REQ-DATA-016.
Уровень: store-integration. Роли: boundary, compatibility, negative.

ДАНО строка старого writer до появления exec_id: raw=X; историческая migration оставляет SQL NULL.
Отдельные fixtures: writer вернул только E=X либо O=X/E=Z; вариант exec_id=empty также обязателен.
КОГДА выполняется D3 migration и scoped чтение исходной истории.
ТОГДА строка читается с прежними UUID/raw/refs, но не с выдуманным typed O или E.
ДОЛЖНЫ сохраняться SQL NULL/empty source, account=1993176 и оба неизвестных typed aliases.
НЕ ДОЛЖНЫ возникать scan error, grouping по raw, потеря строки или ложное доказательство типа.
Evidence: fixture сначала воспроизводит старый writer, затем nullable-column migration; DB assertions
сравнивают исходные поля и новые typed поля отдельно. Контроль — строка с доказанным exec_id читается typed.

### AC-EDGE-005 — Событие без обоих ID
Требования: REQ-REC-008, REQ-FUNC-012.
Уровень: unit. Роли: boundary, negative.

ДАНО событие A без OrderId/ExecId и без подтверждённой метки.
КОГДА выполняется атрибуция.
ТОГДА заявка по отсутствующим идентификаторам не определяется.
ДОЛЖНЫ отсутствовать новые связи, изменения fill и открытие reconciled-гейта.
НЕ ДОЛЖНА выбираться первая заявка с пустым alias или выдумываться ID.

### AC-EDGE-006 — Совпадающее отображение не объединяет пары
Требования: REQ-INV-002, REQ-CONF-003.
Уровень: store-integration. Роли: boundary, identity.

ДАНО пары `(a:b,c)` и `(a,b:c)`, допустимые локальным контрактом строк, с одинаковой отображаемой подписью.
КОГДА они регистрируются и читаются раздельно по компонентам ключа.
ТОГДА существуют две разные identity.
ДОЛЖНЫ UUID различаться, account/name читаться без преобразований.
НЕ ДОЛЖЕН разбор подписи через разделитель влиять на lookup. Broker RPC для синтетических account не выполняются.

### AC-EDGE-007 — Равные строки разных типов broker ID
Требования: REQ-DATA-016, REQ-DATA-009, REQ-ERR-002.
Уровень: store-integration. Роли: boundary, negative.

ДАНО две доказанно разные заявки A; строка OrderId первой равна строке ExecId второй, связи между ними нет.
КОГДА выполняется lookup отдельно по каждому типизированному входному ID.
ТОГДА равенство строк не считается доказательством общей заявки.
ДОЛЖНА сохраняться раздельная атрибуция: lookup OrderId находит первую заявку, lookup ExecId — вторую.
НЕ ДОЛЖНЫ сливаться строки или обновляться оба кандидата.
Evidence: DEC-008 не гарантирует непересечение пространств; равные строки разных типов проверяются как поддерживаемая ситуация, а не как недопустимый ввод.

### AC-EDGE-008 — Имя есть только на другом счёте
Требования: REQ-FUNC-006, REQ-INV-001.
Уровень: store-integration. Роли: boundary, negative.

ДАНО `(B,name)` и отсутствие `(A,name)`.
КОГДА выполняется scoped lookup `(A,name)` без регистрации.
ТОГДА запись своего счёта не найдена.
ДОЛЖЕН быть not-found исход без изменений.
НЕ ДОЛЖЕН возвращаться одноимённый робот B.

## 7. Конкурентность и isolation

Для всех AC-CONC обязательны управляемое пересечение операций и независимые соединения там, где
гарантия межпроцессная. Последовательные A→B/B→A дополняют пересечение; stress/`-race` не заменяют его.

### AC-CONC-001 — Одновременная регистрация одной пары
Требования: REQ-CONC-001, REQ-FUNC-006, REQ-INV-002.
Уровень: store-integration. Роли: concurrency, uniqueness.

ДАНО два независимых клиента и отсутствующая `(A,name)`.
КОГДА оба одновременно регистрируют эту пару.
ТОГДА результат эквивалентен одной регистрации и её повтору.
ДОЛЖНЫ оба результата иметь один UUID; число строк пары=1.
НЕ ДОЛЖНЫ создаваться дубли или теряться строка из-за конкурентного конфликта.
Evidence: барьер начала конкурирующих операций, чтение третьим соединением после завершения.

### AC-CONC-002 — Одно имя на разных счетах
Требования: REQ-CONC-001, REQ-INV-002.
Уровень: store-integration. Роли: concurrency, isolation.

ДАНО независимые клиенты A/B и отсутствующие пары с одинаковым name.
КОГДА регистрации пересекаются.
ТОГДА каждая создаёт своего робота.
ДОЛЖНЫ существовать две пары с разными UUID и исходными account/name.
НЕ ДОЛЖЕН conflict одного счёта перезаписывать другой.
Evidence: независимые соединения и управляемый старт, полное чтение обеих строк после commit.

### AC-CONC-003 — Stop между чтением и регистрацией
Требования: REQ-CONC-001, REQ-STATE-001.
Уровень: store-integration. Роли: concurrency, state.

ДАНО регистрация увидела running; независимая операция фиксирует stopped/error/pending_stop до её завершения.
КОГДА оставшаяся часть регистрации завершается.
ТОГДА установленный запрет запуска сохраняется.
ДОЛЖЕН итоговый статус быть запрещающим, UUID прежним.
НЕ ДОЛЖЕН stale snapshot регистрации записать running поверх запрета.
Evidence: контролируемый порядок read → commit stop → завершение регистрации; отдельные случаи для трёх статусов.

### AC-CONC-004 — Список и count одного снимка
Требования: REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003.
Уровень: store-integration. Роли: concurrency, snapshot.

ДАНО чтение состава A пересекается с изменением членства (первый INSERT, DELETE пустого робота, откатываемый INSERT).
КОГДА возвращается снимок.
ТОГДА список и count представляют одно зафиксированное состояние.
ДОЛЖЕН count равняться длине списка; откатившаяся строка отсутствует; при наличии version она соответствует тому же членству.
НЕ ДОЛЖНЫ смешиваться список до изменения и count после него.
Evidence: барьеры writer/read boundary, два соединения, сравнение с разрешёнными снимками до/после commit.

### AC-CONC-005 — Совместимые IDs из live/recovery/create
Требования: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011.
Уровень: store-integration. Роли: concurrency, idempotency.

ДАНО независимые источники знают совместимые aliases одной заявки A.
КОГДА live linking, recovery и CreateOrder пересекаются попарно.
ТОГДА устанавливается одна доказанная identity.
ДОЛЖНЫ все успешные ответы соответствовать реально сохранённым связям; lookup по каждому alias даёт ту же заявку.
НЕ ДОЛЖНЫ возникнуть дубль, потеря O или вымышленный alias в возвращённом объекте.
Evidence: независимые экземпляры store и барьер resolve/write; после завершения — свежий reader без кеша.

### AC-CONC-006 — Конкурентные противоречащие связи
Требования: REQ-CONC-003, REQ-CONC-004, REQ-ERR-002.
Уровень: store-integration. Роли: concurrency, negative.

ДАНО две доказанно разные заявки одного счёта, две операции претендуют на один типизированный alias; отдельный вариант — один OrderId и два разных ExecId в нарушение принятого 1:1.
КОГДА операции связывания пересекаются.
ТОГДА одна identity не получает чужое доказательство.
ДОЛЖЕН каждый результат соответствовать допустимому последовательному исходу: сохранённая связь подтверждена, противоречащая отклонена.
НЕ ДОЛЖНЫ обе заявки получить alias или проигравший вернуть успешный несохранённый результат.
Evidence: оба порядка победителя, независимые соединения, перечитывание после окончания обеих операций.

### AC-CONC-007 — Конкурентные совместимые trade replay
Требования: REQ-CONC-006, REQ-DATA-012, REQ-REC-009.
Уровень: store-integration. Роли: concurrency, idempotency.

ДАНО один trade A из двух независимых источников; содержимое одинаково.
КОГДА обе вставки пересекаются.
ТОГДА сохранён один факт.
ДОЛЖЕН ровно один результат обозначать новую запись, остальные — совместимый повтор.
НЕ ДОЛЖНЫ создаваться два факта или conflict по одному представлению decimal/alias.
Evidence: независимые соединения; применение результата проверяется совместно AC-DATA-013.

### AC-CONC-008 — Конкурентные trade content conflicts
Требования: REQ-CONC-006, REQ-DATA-012, REQ-ERR-002.
Уровень: store-integration. Роли: concurrency, negative.

ДАНО две записи одного trade key A с разным существенным содержимым.
КОГДА их сохранение пересекается.
ТОГДА остаётся один неизменённый факт, а противоречащий получает conflict.
ДОЛЖЕН итог соответствовать одному допустимому последовательному порядку, без смешивания полей двух вариантов.
НЕ ДОЛЖНЫ оба результата считаться совместимым replay или происходить перезапись победившего факта.
Evidence: барьер INSERT, оба порядка, отдельные строки с тем же broker ID на B остаются независимыми.

### AC-CONC-009 — Delete пересекается с появлением истории
Требования: REQ-DATA-014, REQ-INV-005, REQ-CONC-002.
Уровень: store-integration. Роли: concurrency, atomicity.

ДАНО пустой robot A; один клиент удаляет его, второй создаёт допустимый связанный факт.
КОГДА операции пересекаются.
ТОГДА результат эквивалентен допустимому последовательному порядку.
ДОЛЖЕН либо сохраниться robot с историей и отказом Delete, либо завершиться Delete до отказа новой несогласованной записи.
НЕ ДОЛЖНЫ потеряться уже принятая история или возникнуть новая runtime-сирота.
Evidence: независимые соединения; варианты с родительскими связями и facts вне FK, оба порядка commit.

### AC-CONC-010 — Конкурентные вызовы не обходят unknown legacy guard
Требования: REQ-ERR-006, REQ-CONC-003, REQ-CONC-004.
Уровень: store-integration. Роли: concurrency, negative, isolation.

ДАНО unknown legacy raw=X своего account, два независимых соединения и barrier перед evidence/CreateOrder
с O=Y/E=X; все parents существуют. Третий вызов использует независимый account или непересекающуюся позицию/IDs.
КОГДА два конкурирующих вызова одновременно продолжают запись.
ТОГДА оба получают legacy identity unresolved; независимый вызов проходит.
ДОЛЖНЫ после завершения транзакций сохраняться исходные source/aliases/refs и отсутствие новой identity/payload
для спорной пары. НЕ ДОЛЖНЫ guard race, zero candidates или повтор открыть путь записи.
Evidence: независимый reader после commit/rollback; оба порядка запуска, без sleep как oracle.

## 8. Restart, recovery и replay

### AC-REC-001 — SUPERSEDED BY AC-REC-007

Неактивный сценарий revision 2; заменён по DEC-009. Прежний текст:

Legacy Place(E), stream(O,E), restart
Требования: REQ-DATA-010, REQ-REC-002, REQ-REC-006.
Уровень: component, store-integration. Роли: recovery, idempotency.

ДАНО старая заявка, сохранённая прежним кодом по fallback E; затем подтверждён stream(O,E), с comment и без него в отдельных случаях. Новый runtime не создаёт такой fallback.
КОГДА новый экземпляр после restart принимает trade только с O без comment и повтор CreateOrder(O,E).
ТОГДА восстанавливается та же заявка и её атрибуция.
ДОЛЖНЫ оставаться одна заявка, доказанные aliases и одна классификация известного fill как entry/exit своей позиции.
НЕ ДОЛЖНЫ повтор CreateOrder или разные строки O/E создавать дубль/неклассифицированный известный fill.
Evidence: store-integration доказывает durable linking; component — атрибуцию/классификацию с новой книгой, без старых maps.

### AC-REC-007 — Legacy с доказанным E, stream(O,E), restart
Требования: REQ-DATA-016, REQ-REC-007, REQ-REC-009.
Уровень: component, store-integration. Роли: recovery, idempotency.

ДАНО legacy-заявка с сохранённым типизированным exec_id=E и raw=E; E доказывается отдельной колонкой,
а не названием raw. Затем подтверждён stream(O,E), с comment и без него в отдельных случаях.
КОГДА новый экземпляр после restart принимает trade только с O без comment и повтор CreateOrder(O,E).
ТОГДА восстанавливается та же заявка и её атрибуция.
ДОЛЖНЫ оставаться одна identity, исходные source UUID/refs, доказанные aliases и одна классификация fill.
НЕ ДОЛЖНЫ возникать новый fallback, второй fact или повторный apply.
Evidence: store-integration — durable linking, component — новая книга без старых maps.
Unknown raw/NULL проверяется отдельно по DEC-009; эту fixture нельзя подменить заранее доказанным E.

### AC-REC-002 — Ранняя связь переживает crash до persistOrder
Требования: REQ-DATA-011, REQ-REC-007, REQ-DATA-016.
Уровень: component, store-integration. Роли: recovery, crash.

ДАНО stream(O,E) по подтверждённой метке/позиции уже durably сохранил связь, финальной order-строки ещё нет.
КОГДА после crash/restart приходит поздняя запись placement(E).
ТОГДА поздняя запись объединяется с ранним доказательством.
ДОЛЖНЫ lookup по O и E дать одну заявку, атрибуция сохраниться, до позднего ответа отсутствуют вымышленные quantity/status.
НЕ ДОЛЖНЫ O теряться, поздний CreateOrder создавать второй факт или ExecId записываться вместо отсутствующего OrderId.
Evidence: durable checkpoint подтверждён до остановки; новая книга/store без памяти; сравнение БД до и после поздней записи.

### AC-REC-003 — Light/heavy recovery ограничены счётом
Требования: REQ-REC-001, REQ-INV-001, REQ-DATA-002.
Уровень: component. Роли: recovery, isolation.

ДАНО позиции и история A/B; книга A и независимая книга B; transport generation меняется без изменения account.
КОГДА выполняется восстановление A (light load, heavy restore, GetOrders, GetTrades — отдельные варианты).
ТОГДА восстанавливаются только данные A с исходной принадлежностью.
ДОЛЖНЫ book/request scope оставаться A, а успешная чужая сверка не менять reconciled-гейты A.
НЕ ДОЛЖНЫ B попадать в сегменты A, close менять счёт или смена клиента назначать другой account.
Evidence: подтверждённая фильтрация persistence отдельно AC-DATA-008; здесь проверяется проводка и применение.

### AC-REC-004 — Чтение и точный replay сироты
Требования: REQ-REC-004, REQ-DATA-006, REQ-REC-009.
Уровень: component, store-integration. Роли: recovery, boundary, idempotency.

ДАНО мигрированная сирота A без родителя с сохранёнными исходными ссылками.
КОГДА она читается и приходит её точный повтор.
ТОГДА история доступна, повтор завершается no-op.
ДОЛЖНЫ оставаться одна исходная строка, те же ссылки и account; account B её не получает.
НЕ ДОЛЖНЫ создаваться родители/сегменты, применяться fill или меняться reconciled-гейты.
Evidence: store-integration доказывает чтение/no-op без JOIN-родителя; component — отсутствие apply/gate effects.

### AC-REC-005 — Изменённая сирота не является точным повтором
Требования: REQ-REC-005, REQ-REC-004, REQ-ERR-002.
Уровень: store-integration. Роли: negative, recovery.

ДАНО legacy-сирота A; повтор меняет attribution или существенное содержимое при прежнем ключе.
КОГДА он сохраняется как якобы повтор.
ТОГДА исключение legacy no-op не применяется.
ДОЛЖЕН быть отказ при противоречии/неподтверждённых новых родителях, исходная строка сохраняется.
НЕ ДОЛЖНЫ автоматически восстанавливаться ссылки или изменяться владелец/содержимое.

### AC-REC-006 — Новый INSERT не получает legacy привилегию
Требования: REQ-REC-005, REQ-DATA-004.
Уровень: store-integration. Роли: negative, boundary.

ДАНО отсутствующий trade/order key и несогласованные либо отсутствующие требуемые родители.
КОГДА выполняется новый INSERT с заявлением вызывающего «legacy».
ТОГДА действуют обычные проверки новой записи.
ДОЛЖЕН быть отказ без создания факта; валидная контрольная запись проходит.
НЕ ДОЛЖНО существовать обхода проверок через входную legacy-пометку.

### AC-REC-008 — Unknown legacy не снимает гейт восстановления
Требования: REQ-REC-008, REQ-REC-009, REQ-ERR-006.
Уровень: component, store-integration. Роли: recovery, negative, isolation.

ДАНО активная позиция A с unknown legacy source, сохранёнными aggregates и refs; независимая позиция B
без такой истории. Новая книга после restart не имеет старых maps; fake snapshot внешне успешен.
КОГДА выполняется восстановление A и B.
ТОГДА A получает отказ legacy identity unresolved, B восстанавливается по обычному контракту.
ДОЛЖНЫ сохраняться история/aggregates/status A и закрытый гейт её robot/symbol; последующие open/close
сигналы A отклоняются без RPC, в том числе после повторного успешного snapshot и нового restart.
НЕ ДОЛЖНЫ неполные orders считаться пустым инвентарём, fills A обнуляться, all-reconciled обходить отказ
или ошибка A глобально блокировать B. Отдельная fixture: unknown история завершённой позиции
не блокирует другую активную позицию без общих unresolved refs.
Evidence: test DB — сохранность, component — гейт/spy RPC/диагностика; не только возврат error.

## 9. Ошибки, retry, cancellation и escalation

### AC-ERR-001 — Ошибки источника блокируют bootstrap
Требования: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005.
Уровень: component. Роли: negative, boundary.

ДАНО running-строки A в БД и источник с ошибкой: отсутствует/недоступен каталог, ошибка обхода,
нечитаемый файл, исчезновение/изменение файла при загрузке; каждый вариант задаётся отдельно.
КОГДА выполняется bootstrap A.
ТОГДА ошибка доходит до границы main.
ДОЛЖНЫ быть ненулевой исход bootstrap, 0 регистраций и 0 запусков supervisor/runners; созданные процессные ресурсы освобождены.
НЕ ДОЛЖНЫ ошибка трактоваться как пустой набор/config_missing или старый robots.config разрешать запуск.
Evidence: управляемый файловый адаптер вместо зависящих от прав ОС chmod-тестов; журнал bootstrap и завершения ресурсов.

### AC-ERR-002 — Полная проверка выбранных конфигов до записи
Требования: REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001.
Уровень: component. Роли: negative, validation.

ДАНО выбранный набор A с валидным первым файлом и вторым невалидным: неизвестный strategy_type,
невалидные типизированные параметры (например запрещённый текущим контрактом start_capital=0), повреждённый YAML или недостоверный account.
КОГДА выполняется bootstrap.
ТОГДА весь набор отклоняется до регистрации.
ДОЛЖНЫ число регистраций и запусков быть 0, исход bootstrap ненулевой; исправная строка из старой БД не запускается.
НЕ ДОЛЖНЫ порядок файлов, поздняя runner-валидация или объявление файла чужим обходить отказ; проверка не вызывает strategy/RPC.

### AC-ERR-003 — Конфликт двух определений одной пары
Требования: REQ-FUNC-005, REQ-ERR-001.
Уровень: component. Роли: negative, determinism.

ДАНО два разных определения `(A,name)` и ещё один валидный робот A.
КОГДА загружается набор в любом порядке файлов.
ТОГДА возникает конфликт конфигурации до записи.
ДОЛЖНЫ bootstrap завершиться ненулевым исходом и диагностика указать конфликтующую пару/источники.
НЕ ДОЛЖНЫ применяться ни последнее определение, ни неконфликтующий робот из этого набора.

### AC-ERR-004 — Ошибка регистрации после валидации
Требования: REQ-FUNC-004, REQ-ERR-001.
Уровень: component. Роли: error, partial-state.

ДАНО полностью валидный набор; первая регистрация завершилась, следующая получает сбой хранения.
КОГДА bootstrap обрабатывает этот сбой.
ТОГДА запуск прерывается до supervisor/runners.
ДОЛЖНЫ быть ненулевой исход и освобождение процессных ресурсов; оставшиеся регистрации не продолжаются после отказа.
НЕ ДОЛЖНЫ уже сохранённые регистрации объявляться доказательством успешного bootstrap; общий rollback пакета не требуется.
Evidence: fault injection на определённой регистрации, снимок допустимой частичной записи, журнал стартов=0.

### AC-ERR-005 — Ошибка чтения не доказывает удаление
Требования: REQ-STATE-002, REQ-ERR-005.
Уровень: unit. Роли: error, state.

ДАНО pending restart A; актуальное чтение реестра завершается DB unavailable.
КОГДА обрабатывается очередной reconcile.
ТОГДА отсутствие подтверждения не даёт права запуска или объявления удаления.
ДОЛЖЕН быть различимый сбой чтения без новых run/runner; subsequent успешное чтение вновь определяет право запуска.
НЕ ДОЛЖНЫ cached robot запускаться без подтверждения или intent удаляться именно как «UUID отсутствует».
Evidence: fake clock и ответы error → валидный актуальный реестр, без случайного времени.

### AC-ERR-006 — Comment противоречит локальной заявке
Требования: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004.
Уровень: component. Роли: negative, identity.

ДАНО локальная заявка R1/position1 и валидная метка R2/position2 того же account A.
КОГДА событие проходит order apply либо trade live/recovery путь (отдельные случаи одного конфликта).
ТОГДА атрибуция отклоняется до применения.
ДОЛЖНЫ aliases, обе позиции, fills и гейты остаться прежними, а конфликт диагностироваться.
НЕ ДОЛЖЕН приоритет comment/order или fallback молча выбрать удобного владельца.

### AC-ERR-007 — Неоднозначный ID не обходится fallback
Требования: REQ-ERR-002, REQ-CONC-004, REQ-DATA-016.
Уровень: component, store-integration. Роли: negative, identity.

ДАНО доказательства IDs указывают на разные заявки A; comment выглядит валидным для одной из них.
КОГДА выполняется resolve/apply через live или recovery.
ТОГДА неоднозначность остаётся конфликтом.
ДОЛЖНЫ быть различимый conflict и неизменные заявки/aliases/позиции/гейты.
НЕ ДОЛЖНЫ обновляться оба кандидата, случайная первая строка или выполняться обход через comment/retry.
Evidence: store-integration — неоднозначный lookup без записи; component — потребитель не превращает conflict в fallback.

### AC-ERR-008 — Lookup outage не подменяется not-found
Требования: REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012.
Уровень: component. Роли: error, negative.

ДАНО сбой чтения локальной заявки; независимого подтверждения всех нужных identity также нет.
КОГДА приходит событие, для которого требуется эта атрибуция.
ТОГДА оно не применяется как доказанно известное.
ДОЛЖНЫ диагностика различать доступность и not-found, а факты/гейты оставаться прежними.
НЕ ДОЛЖНЫ неподтверждённая метка, случайный scope или default разрешить запись; existing conflict не маскируется outage.

### AC-ERR-009 — Order persistence падает после успешного RPC
Требования: REQ-ERR-004, REQ-COMP-003.
Уровень: component. Роли: error, external-effect.

ДАНО согласованная команда A; fake broker принял заявку, затем order persistence возвращает ошибку.
КОГДА результат проходит цепочку executor → фасад.
ТОГДА применяется существующая критическая эскалация своего робота.
ДОЛЖНЫ быть один брокерский вызов, критический неуспешный результат и наблюдаемый stop своего runner/воркера.
НЕ ДОЛЖНЫ ошибка считаться duplicate, отсутствие локальной записи — доказанным отсутствием заявки, или выполняться повторный Place из-за этого сбоя.
Evidence: fake broker записывает внешний эффект; проверяется остановка, а не только вызов error callback.

### AC-ERR-010 — Transient trade persist восстанавливается в бюджете
Требования: REQ-ERR-004.
Уровень: component. Роли: error, recovery.

ДАНО trade A с подтверждённой атрибуцией; один persistence-сбой и следующий успех внутри текущего bounded бюджета.
КОГДА проходит обработка trade с retry.
ТОГДА сохраняется один факт.
ДОЛЖНЫ быть одна успешная запись и отсутствие fatal process stop.
НЕ ДОЛЖНЫ создаваться дубли, новый независимый retry budget или false replay вместо записи.
Evidence: fake clock/управляемое ожидание, заданная последовательность отказ → успех.

### AC-ERR-011 — Исчерпание trade persistence вызывает реальный stop
Требования: REQ-ERR-004.
Уровень: component. Роли: error, terminal.

ДАНО все попытки trade persistence в текущем ограниченном бюджете завершаются инфраструктурной ошибкой, ctx ещё жив.
КОГДА бюджет исчерпан.
ТОГДА срабатывает существующая fatal process escalation.
ДОЛЖНЫ остановиться процессные trading workers/loop в offline-сборке и установиться существующий признак деградации trade lens.
НЕ ДОЛЖНЫ только log/error callback считаться остановкой или запуститься бесконечные retries.
Evidence: fake clock, число попыток соответствует настроенному бюджету, наблюдаемое завершение loop.

### AC-ERR-012 — Cancellation во время retry
Требования: REQ-ERR-005, REQ-ERR-004.
Уровень: component. Роли: cancellation, lifecycle.

ДАНО обработчик ждёт повтор trade persistence после первой инфраструктурной ошибки.
КОГДА контекст отменяется до исчерпания бюджета.
ТОГДА обработка завершается как штатный shutdown.
ДОЛЖНЫ прекратиться попытки и завершиться принадлежащие операции ресурсы.
НЕ ДОЛЖНЫ появиться новый account conflict или false fatal persist/readiness degradation от самой отмены.
Evidence: барьер входа в ожидание → cancel → подтверждённое завершение, без sleep.

### AC-ERR-013 — Исправленный набор проходит новую полную проверку
Требования: REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001.
Уровень: component. Роли: recovery, validation.

ДАНО предыдущий bootstrap отклонён; источник исправлен, часть регистраций могла сохраниться ранее.
КОГДА выполняется новый bootstrap.
ТОГДА весь выбранный набор проверяется заново.
ДОЛЖНЫ быть применены только проверенные определения с сохранением UUID существующих пар и обычным запуском разрешённых роботов.
НЕ ДОЛЖНЫ кеш прошлой проверки или наличие DB-строки позволять пропустить валидацию файла.

### AC-ERR-014 — Совпадение typed ID с unknown raw не доказывает связь
Требования: REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002.
Уровень: component, store-integration. Роли: negative, identity, isolation.

ДАНО unknown legacy raw=X/NULL или empty в account A; вход O=Y/E=X либо O=X/E=Z;
отдельно — O-only trade X. Все необходимые parents валидны. H1/H2 из BLOCKER-002 дают одинаковые
сохранённые данные. Проверяются вызовы lookup/evidence/CreateOrder/trade intake, с comment и без него;
в одной fixture уже есть typed candidate, в другой его нет.
КОГДА операция пытается разрешить/использовать эти IDs.
ТОГДА возвращается legacy identity unresolved, а не not-found, replay success или разрешение merge.
ДОЛЖНЫ остаться прежними строки, aliases, refs, fills, aggregates и гейты; диагностируется причина.
НЕ ДОЛЖНЫ comment, единственный candidate, retry или одинаковые parents разрешить link/insert/apply.
Evidence: снимок до/после и spy caller effects; валидная контрольная операция с непересекающимися IDs
и той же операцией другого account проходит. Ошибка не попадает в transient persist retry/fatal.

### AC-ERR-015 — Прямой executor не обходит unknown legacy
Требования: REQ-ERR-006, REQ-INV-004.
Уровень: component. Роли: negative, security.

ДАНО валидная команда open/close существующей позиции с unknown legacy history; fake store возвращает
соответствующий отказ после проверки account/parents, fake placer считает вызовы.
КОГДА команда напрямую передаётся executor в обход facade gate.
ТОГДА отказ возвращается до RPC.
ДОЛЖНЫ сохраняться состояние/история и диагностическая причина; контрольная команда независимой позиции проходит.
НЕ ДОЛЖНЫ отправляться Place, создаваться новый payload или повторяться отказ как transient DB error.
Evidence: fake identity reader/placer, точные counts; post-RPC persistence failure отдельно сохраняет AC-ERR-009.

## 10. Конфигурация и время

### AC-CONF-001 — Нет неявного account
Требования: REQ-CONF-001, REQ-CONF-004, REQ-DATA-002.
Уровень: contract. Роли: boundary, negative.

ДАНО valid config кроме одного account-дефекта: нет robot.account_id, пустая строка, nil robot config,
отсутствует/пуст FINAM_ACCOUNT_ID, либо robot account скрыт только внутри strategy config.
КОГДА конфигурация проверяется на loader/service/bootstrap границе.
ТОГДА соответствующий запуск/регистрация отвергается до эффекта.
ДОЛЖНЫ быть различимый validation outcome и 0 регистраций/RPC в вызывающем контуре.
НЕ ДОЛЖЕН доступный другой источник account подставляться вместо обязательного поля.

### AC-CONF-002 — Account остаётся непрозрачной строкой
Требования: REQ-CONF-002, REQ-INV-002.
Уровень: contract. Роли: positive, boundary.

ДАНО допустимые локальным контрактом значения `00123`, `AbC`, `abc`, `0` без пробелов.
КОГДА они проходят загрузку, сервисную передачу и сериализацию identity.
ТОГДА сохраняются исходные строки.
ДОЛЖНЫ `AbC`/`abc` и `00123`/`123` оставаться разными компонентами ключа.
НЕ ДОЛЖНЫ происходить numeric coercion, lower/upper-case normalization или trim. RPC для синтетических IDs не выполняется.

### AC-CONF-003 — Пробельный account запрещён
Требования: REQ-CONF-002.
Уровень: contract. Роли: negative, boundary.

ДАНО account с начальным, конечным или внутренним пробелом, tab, newline либо Unicode-пробельным символом.
КОГДА каждый вариант проходит loader и прямую сервисную валидацию.
ТОГДА он отклоняется одинаково.
ДОЛЖЕН быть validation error без регистрации.
НЕ ДОЛЖНА строка молча нормализоваться в другой допустимый account.

### AC-CONF-004 — Границы локального name
Требования: REQ-CONF-003, REQ-DATA-001.
Уровень: contract, store-integration. Роли: boundary, compatibility.

ДАНО допустимые name длиной 1, 254 и 255 символов, включая многобайтовые символы без краевых пробелов.
КОГДА они регистрируются под явным account.
ТОГДА имя принимается и читается без изменения.
ДОЛЖНЫ YAML name и сохранённое name быть равны, длина трактоваться согласованно с существующим пределом хранения.
НЕ ДОЛЖНЫ добавляться префикс, усечение или ограничение по числу байтов вместо символов.
Evidence: contract — валидатор; store-integration — фактический round-trip граничного значения.

### AC-CONF-005 — Невалидное name отклоняется
Требования: REQ-CONF-003.
Уровень: contract. Роли: negative, boundary.

ДАНО пустое name, строка с краевыми пробелами либо 256 символов.
КОГДА выполняется загрузка/сервисная регистрация.
ТОГДА значение отклоняется.
ДОЛЖЕН быть validation outcome без записи.
НЕ ДОЛЖНЫ trim, префиксирование или усечение создавать другую identity.

### AC-CONF-006 — Обновление поставляемых robot YAML
Требования: REQ-CONF-005, REQ-CONF-001, REQ-DOC-003.
Уровень: static, contract. Роли: compatibility, configuration.

ДАНО инвентаризация текущих robot YAML и их исходных локальных name.
КОГДА проверяется комплект поставки t-63.
ТОГДА каждый текущий конфиг содержит явное строковое account_id `1993176` на уровне робота.
ДОЛЖНЫ локальные name совпадать с исходными, а документы формата требовать поле.
НЕ ДОЛЖЕН старый YAML без поля проходить новый loader через fallback.
Evidence: static инвентаризация поставляемых конфигов и contract-проверка нового/старого формата; секретные файлы не читаются.

Время: отдельные AC-TIME не нужны — requirements не меняют timezone, расписание, lease/retry интервалы.
Fake clock в AC-STATE/ERR управляет порядком, но не вводит новую временную политику.

## 11. Наблюдаемость

### AC-OBS-001 — Раздельные DB gauges
Требования: REQ-OBS-001, REQ-OBS-004, REQ-INV-001.
Уровень: store-integration. Роли: observability, isolation.

ДАНО A и B с разными известными количествами robots/runs/positions по статусам и отдельные коллекторы их процессов.
КОГДА выполняется сбор обоих коллекторов.
ТОГДА публикуются раздельные значения account.
ДОЛЖНЫ все DB gauges равняться независимо подсчитанным строкам своего счёта; ни одно чтение не возвращает глобальный набор в runtime.
НЕ ДОЛЖЕН глобальный count публиковаться под label A или B.
Evidence: реальные запросы к тестовой БД и собранные серии, fixtures с неравными counts исключают случайное совпадение.

### AC-OBS-002 — Исчезнувшее состояние не остаётся в gauge
Требования: REQ-OBS-001, REQ-OBS-004.
Уровень: component. Роли: observability, lifecycle.

ДАНО успешный сбор содержит статус с ненулевым count, следующий снимок того же account не содержит таких строк.
КОГДА выполняется следующий успешный сбор.
ТОГДА старое ненулевое значение исчезает.
ДОЛЖНА серия стать 0 либо удалиться по действующему контракту конкретного gauge; общий count уменьшается по данным.
НЕ ДОЛЖНА оставаться stale серия; series другого account не очищаются.
Evidence: два детерминированных снимка, проверка exposition и принятого lifecycle каждого коллектора.

### AC-OBS-003 — Ошибка сбора и восстановление db_up
Требования: REQ-OBS-002.
Уровень: component. Роли: observability, error, recovery.

ДАНО коллектор с последовательностью успешный сбор → ошибка БД → успешный пустой снимок.
КОГДА выполняются три сбора.
ТОГДА здоровье отражает ошибку и последующее восстановление.
ДОЛЖНЫ trading_db_up иметь последовательность 1→0→1, trading_collect_errors_total увеличиться ровно на 1,
а последний успешный пустой снимок дать нулевые counts.
НЕ ДОЛЖНА ошибка интерпретироваться как подтверждённое отсутствие роботов; /metrics остаётся доступным.

### AC-OBS-004 — Диагностика не подменяет исход
Требования: REQ-OBS-003, REQ-SEC-002.
Уровень: contract. Роли: observability, negative.

ДАНО по одному воспроизводимому исходу: skip foreign, empty set, source/validation error, forbidden start, identity/content conflict.
КОГДА контур формирует диагностическую запись каждого исхода.
ТОГДА причины различимы и соответствуют фактическому результату.
ДОЛЖНЫ известные account, локальное name и UUID передаваться отдельными полями; supervisor mismatch — error инварианта.
НЕ ДОЛЖНЫ запись об успехе маскировать отказ или отображаемая подпись заменять структурную identity.

### AC-OBS-005 — Опубликованный metric contract и очистка
Требования: REQ-OBS-004, REQ-OBS-002, REQ-COMP-003.
Уровень: contract. Роли: observability, compatibility.

ДАНО действующий набор изменяемых account/robot метрик и lifecycle их владельцев.
КОГДА штатные production-пути emit/update/clear выполняются в offline-сборке.
ТОГДА сохраняются опубликованные names/types/labels и семантика обновления.
ДОЛЖНЫ descriptors сохранять account-контракт, gauges очищаться при удалении владельца, counters/histograms отражать соответствующие события;
существующие health degrade/re-arm сохраняются на прежних основаниях.
НЕ ДОЛЖНЫ появляться order/trade/position/request ID labels, series чужого счёта или новый readiness gate по отдельному роботу.
Evidence: descriptors и значения через реальные writers, а не одна регистрация метрик; регрессионные cases применимых collector/health контрактов.

## 12. Совместимость и consumers

### AC-COMP-001 — Репетиция окна внедрения D1
Требования: REQ-COMP-001, REQ-DOC-001.
Уровень: e2e-offline. Роли: compatibility, migration.

ДАНО старая схема/fixtures в тестовой БД и offline-модель остановленных writers.
КОГДА выполняется процедура D1 до запуска нового совместимого контура.
ТОГДА порядок остановка/запрет рестарта → backup и проверка восстановления → миграции/проверки → новые YAML → новый runtime выдержан.
ДОЛЖНЫ данные пройти проверки сохранности, новый контур загрузить account identity, а evidence содержать проверенное восстановление backup в изолированной тестовой БД.
НЕ ДОЛЖНЫ старые writers работать во время изменения схемы; live binary и broker RPC не запускаются.
Evidence: журнал порядка, проверка управляющих шагов runbook и offline-зависимости вместо торгового процесса; production deployment не выполняется.

### AC-COMP-002 — Неуспешная проверка запрещает запуск
Требования: REQ-COMP-001, REQ-DOC-001, REQ-DATA-007.
Уровень: component. Роли: compatibility, negative.

ДАНО процедура D1 дошла до проверки, которая обнаруживает противоречивую связь.
КОГДА процедура обрабатывает отрицательный результат.
ТОГДА разрешение запуска новой версии не выдаётся.
ДОЛЖНЫ writers оставаться остановленными, а оператор получить причину и предусмотренное действие восстановления.
НЕ ДОЛЖЕН провал проверки превращаться в разрешение запустить старую или новую несовместимую версию.
Evidence: управляемая offline-репетиция процедуры и проверка её условий продолжения; автоматическая deployment-система не требуется.

### AC-COMP-003 — Небезопасный rollback отклоняется
Требования: REQ-COMP-002, REQ-INV-005.
Уровень: store-integration, static. Роли: compatibility, negative.

ДАНО новая схема с одинаковыми name/broker IDs на A/B, несовместимыми со старой глобальной уникальностью.
КОГДА оценивается/репетируется откат к старому контракту.
ТОГДА несовместимость обнаруживается до разрешения старого runtime.
ДОЛЖНЫ сохраняться исходные данные и явный отказ такого отката; runbook описывает восстановление совместимого состояния.
НЕ ДОЛЖНЫ ради отката удаляться, переименовываться или переатрибутироваться факты.
Evidence: store-integration — фактические данные/конфликт; static — запрет запуска и порядок восстановления в D1.

### AC-COMP-004 — Decimal и trade-агрегаты не регрессируют
Требования: REQ-COMP-003, REQ-REC-009.
Уровень: component, store-integration. Роли: compatibility, idempotency.

ДАНО уже decimal-сохраняемые quantities; известные entry/exit aliases; заполнение 1.25, затем 1.5, затем устаревшее 1.25.
КОГДА scoped persistence и последующий пересчёт известных trade facts проходят те же операции после t-63.
ТОГДА сохраняются точность и действующие формулы.
ДОЛЖЕН итоговый filled quantity равняться 1.5 без усечения; повтор известного trade не меняет агрегаты;
классификация одинакова по доказанным aliases, UUID comments сохранены.
НЕ ДОЛЖНЫ account-изменения добавлять второго автора финансовых агрегатов или менять стратегию/формулу/lease/retry policy.
Evidence: store-integration — точные decimal значения; component — неизменные результаты выбранных baseline fixtures.
Непереведённый int64 broker DTO не объявляется исправленным: его полный repair остаётся t-58.

### AC-COMP-005 — Два одноаккаунтных процесса с общей БД
Требования: REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001.
Уровень: e2e-offline. Роли: compatibility, isolation, recovery.

ДАНО независимые process-сборки A/B с общей тестовой БД, одинаковыми local name и broker IDs, разными подтверждёнными владельцами.
КОГДА выполняется полный известный поток bootstrap → команда → fake broker event → persistence → restart/recovery.
ТОГДА каждый процесс работает только со своим счётом.
ДОЛЖНЫ robots/positions/orders/trades/runs/leases и gauges оставаться раздельными; каждый account получает свой известный факт ровно один раз.
НЕ ДОЛЖЕН успех только robots/positions части считаться полной приёмкой без D3/live/recovery.
Evidence: независимые containers/instances без общей памяти, полный снимок БД и журнал RPC; raw unresolved trades, net/reconciliation и risk admission не включены.

## 13. Security, trust boundaries и account isolation

### AC-SEC-001 — Чужой account в broker payload
Требования: REQ-SEC-001, REQ-INV-004, REQ-REC-001.
Уровень: contract. Роли: security, negative.

ДАНО запрос/подписка A; Order.AccountId либо AccountTrade.AccountId содержит B или пустое обязательное значение.
КОГДА обрабатывается payload в live либо GetOrders/GetTrades recovery (все четыре пути обязательны).
ТОГДА он отклоняется до преобразования в доверенный факт A.
ДОЛЖНЫ диагностика сообщать несогласованность, а downstream apply/store/gate calls отсутствовать.
НЕ ДОЛЖЕН адаптер маскировать payload присвоением account подписки.

### AC-SEC-002 — Account отсутствует в допустимой форме события
Требования: REQ-SEC-001, REQ-REC-001.
Уровень: contract. Роли: security, positive.

ДАНО форма протокола без account payload, например order state без вложенного Order, и проверенная подписка A.
КОГДА событие конвертируется до и после смены поколения транспорта.
ТОГДА account выводится из той же проверенной подписки A.
ДОЛЖЕН event scope оставаться A; fixture подтверждает допустимость отсутствия payload account.
НЕ ДОЛЖНЫ произвольный вызывающий аргумент, global env или новый клиент переатрибутировать событие B.

### AC-SEC-003 — Поддельный read-model не даёт право на acquire
Требования: REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004.
Уровень: component, store-integration. Роли: security, negative.

ДАНО реальная строка robot B с прежним run; процесс A получает объект с его UUID, но AccountID=A.
КОГДА вызывается acquire/start этого объекта.
ТОГДА сохранённый владелец препятствует чужому действию.
ДОЛЖЕН быть отказ до cleanup/нового run/lease/runner; исходный run B неизменён.
НЕ ДОЛЖНЫ подставленный AccountID или повторная проверка только памяти пропускать чужой UUID.
Evidence: store-integration проверяет записи; component отдельно подаёт честный AccountID=B на runner boundary и также получает отказ до старта.

### AC-SEC-004 — Все прямые записи ограничены account
Требования: REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002.
Уровень: store-integration. Роли: security, negative.

ДАНО сохранённые факты B и вызовы с scope A.
КОГДА выполняется каждая изменяемая runtime-операция: takeover/heartbeat/sweep/finish, robot status/config/error,
position transition, order alias/position link/fill update, trade write/dedup и Delete.
ТОГДА чужие строки не изменяются.
ДОЛЖЕН scoped bulk sweep затрагивать только A; обязательный переход чужого UUID даёт различимый отказ,
а допустимый no-op не выдаёт чужую запись как свою.
НЕ ДОЛЖНЫ lookup с побочным linking, stopped/error ветка или прямой store-вызов обходить scoping.
Evidence: таблица операций и снимки всех затрагиваемых таблиц; валидная операция A подтверждает работоспособность каждого случая.

### AC-SEC-005 — Несогласованная команда не доходит до брокера
Требования: REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002.
Уровень: component. Роли: security, negative.

ДАНО open/close команда, в которой process/request/robot/position account не согласованы; по одному несовпадению на вариант.
КОГДА команда проходит execution boundary.
ТОГДА размещение запрещено.
ДОЛЖНЫ быть различимый отказ и 0 вызовов fake PlaceOrder.
НЕ ДОЛЖНЫ account исполнителя, close default или доверие одному UUID скрывать несовпадение.

### AC-SEC-006 — Отвергнутое событие не создаёт состояние
Требования: REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002.
Уровень: component. Роли: security, negative.

ДАНО книга A; событие имеет чужой/пустой account либо несогласованные robot/position, сегмент может уже существовать.
КОГДА оно проходит apply (order/trade; ранний/существующий сегмент — обязательные комбинации).
ТОГДА событие отвергается до изменения канона и persistence.
ДОЛЖНЫ количество сегментов, aliases, facts/fills и reconciled-гейты остаться прежними.
НЕ ДОЛЖНЫ наличие сегмента или подтверждённый формат comment отменять проверку владельца.

### AC-SEC-007 — Секреты не попадают в диагностику account
Требования: REQ-SEC-002, REQ-OBS-003, REQ-OBS-004.
Уровень: contract. Роли: security, observability.

ДАНО синтетический секретный маркер в fake auth-контексте и воспроизводимый account validation/conflict outcome.
КОГДА собираются его logs/errors/metrics.
ТОГДА они содержат диагностическую identity без секрета.
ДОЛЖНЫ безопасные account/name/UUID поля оставаться различимыми.
НЕ ДОЛЖЕН маркер встречаться в экспозиции, сообщениях или labels; реальные credentials не используются.
Evidence: поиск точного синтетического маркера в перехваченных выходах и контрактный обзор изменяемых diagnostic boundaries.

## 14. Performance, backpressure и ресурсы

### AC-NFR-001 — Ожидание одного робота не вводит глобальную очередь
Требования: REQ-NFR-001.
Уровень: component. Роли: isolation, concurrency.

ДАНО два независимых робота с разными позициями, запросы не претендуют на общую identity; первый остановлен барьером fake RPC.
КОГДА второй обрабатывает согласованную команду.
ТОГДА он достигает своей разрешённой торговой границы до снятия барьера первого.
ДОЛЖЕН второй fake RPC быть наблюдён при заблокированном первом.
НЕ ДОЛЖНО добавление account создавать глобальную сериализацию всех независимых роботов.
Evidence: каналы/barriers; timeout только предохранитель зависшего теста, не SLA и не oracle скорости.

### AC-NFR-002 — Поток отвергнутых событий не плодит сегменты
Требования: REQ-NFR-001, REQ-FUNC-011.
Уровень: unit. Роли: resources, negative.

ДАНО книга A с фиксированным набором сегментов и детерминированная серия чужих событий с новыми robot UUID.
КОГДА серия полностью обработана.
ТОГДА набор сегментов не растёт.
ДОЛЖНЫ количество и ключи сегментов совпасть с исходными, число persistence/apply/gate effects равняться 0.
НЕ ДОЛЖНЫ отвергнутые identities попадать в торговой канон.
Evidence: конечная серия с заранее известным числом событий; новый числовой capacity limit не задаётся.

Новые queue capacities, overflow policy и числовой latency SLA — N/A: таких требований нет.
Очистка bootstrap resources проверяется AC-ERR-001/004/012; durable identity после потери памяти — AC-REC-002.

## 15. Документация и эксплуатация

### AC-DOC-001 — Полный runbook D1
Требования: REQ-DOC-001, REQ-COMP-001, REQ-COMP-002.
Уровень: static. Роли: documentation, compatibility.

ДАНО комплект документации внедрения t-63.
КОГДА проверяется runbook D1.
ТОГДА для четырёх таблиц определены остановка writers/авторестарта, backup и проверка восстановления,
миграционные проверки, сохранение сирот, обновление YAML, условия запуска и отказа, ограничения rollback.
ДОЛЖНЫ быть ссылки на offline evidence AC-COMP-001/002/003 и явное действие при каждом отказе.
НЕ ДОЛЖНЫ предлагаться rolling upgrade, удаление истории ради старых UNIQUE или запуск после провала проверки.

### AC-DOC-002 — Ручной перенос по D4 и граница t-61
Требования: REQ-DOC-002, REQ-STATE-004, REQ-STATE-005.
Уровень: static. Роли: documentation, residual-risk.

ДАНО инструкция изменения account существующего конфигурационного определения.
КОГДА проверяется процедура A→B.
ТОГДА указаны stop A → подтверждение остановки/отсутствия restart/состояния обязательств → start B.
ДОЛЖНЫ быть явно описаны независимые UUID/истории, требование авторитетного набора A для t-61 и отсутствие watcher/handover barrier.
НЕ ДОЛЖЕН запуск B служить свидетельством остановки A или удалённый файл — гарантией немедленного stop.

### AC-DOC-003 — Документы соответствуют новой identity
Требования: REQ-DOC-003, REQ-COMP-004, REQ-OBS-004.
Уровень: static. Роли: documentation, compatibility.

ДАНО изменённые config/runtime/store/monitoring контракты и документы для операторов/потребителей.
КОГДА оценивается полнота поставки.
ТОГДА отражены обязательный account, составной ключ и display name, count всех статусов, D3 и границы t-53/t-61/t-65.
ДОЛЖНЫ устаревшие утверждения о глобальном имени/ID и продолжении bootstrap после seed-error быть заменены;
затронутые dashboard/alert expressions соответствовать фактически публикуемым account series.
НЕ ДОЛЖНЫ документы обещать raw lossless, status-race fix, автоматический перенос или полную decimal-цепочку только за счёт t-63.

### AC-DOC-004 — Runbook объясняет неполноту legacy recovery
Требования: REQ-DOC-004, REQ-REC-008, REQ-ERR-006.
Уровень: static. Роли: documentation, residual-risk.

ДАНО deployment runbook и описание broker identity.
КОГДА проверяется процедура работы с unknown legacy.
ТОГДА указаны DEC-009/RISK-008, предторговая проверка source UUID/позиций и различие raw history/typed identity.
ДОЛЖНЫ быть описаны отказ восстановления, блокировка open/close активной позиции, отдельный контроль
внешних обязательств, продолжение независимых позиций и отсутствие automatic repair в t-63.
НЕ ДОЛЖНЫ предлагаться удаление истории, guessed mapping, принудительный ready или повтор Place.
Evidence: static сверка всех пунктов; runtime safety доказывается AC-REC-008/AC-ERR-014/015.

## 16. Требования к тестовой среде и безопасности

- Реальная БД только с именем `*_test`, DSN только через `internal/testdb.URL(t)`; `shares_analyzer` запрещена.
- Не запускать `cmd/trading_robot`, не выполнять реальные брокерские вызовы, не использовать реальные credentials.
- E2e-offline запускает локальную сборку с фейками брокера; статусы запуска проверяются через тестируемую
  границу bootstrap/main, а не реальным торговым процессом. Production deployment в приёмку документа не входит.
- Fixtures явно создают account/robot/position/run preconditions. Старые сироты создаются на разрешающей их
  legacy-схеме; позитивные runtime fixtures удовлетворяют новой схеме. Отказ из-за случайного пропущенного
  родителя не доказывает account guard.
- Для interleaving использовать barriers/clock, для DB-гарантий — независимые соединения, а не общий process mutex.
- Проверку «не изменено» выполнять после завершения/отката операций независимым reader; старый кеш недостаточен.
- Размеры сравнивать decimal-значениями. Числа для counts рассчитывать по fixture независимо от проверяемого query.
  Числа 1.25/1.5 и равные 1.0/1.00 не требуют новой точности price или новых финансовых формул.
- N=количество конфигов проверяется для 0/1/нескольких и дублей; name для 0/1/254/255/256.
  Новых лимитов account length, retry attempts или времени не устанавливается.
- `-race` и stress — дополнительные свидетельства. Никаких manual-only исключений для safety не принято.
- Скилл testing содержит устаревший пример прямого чтения DSN и упоминание make generate;
  применяются его явный testdb guard и проектный запрет make generate. Генерация и runtime-тесты на этапе 01 не выполняются.

## 17. Deferred scope и осознанные ограничения проверки

| Пункт | Почему не проверяется как готовая функция t-63 | Владелец | Текущее mitigation/evidence |
|---|---|---|---|
| Raw trade-before-order / late attribution | T-63 сохраняет только доказанную identity известной заявки | t-53, Фаза A | AC-REC-002 и AC-DOC-003; lossless не заявляется |
| Position status race / terminal cleanup | Отдельный порядок execution-result и stream | t-65 | AC-DOC-003; account isolation не считается исправлением гонки |
| Терминализация config_missing | Отдельная lifecycle семантика | t-61 | AC-EDGE-001/002, AC-DOC-002 |
| Cross-account handover / перенос истории | D4 принимает независимые identities | Оператор; расширение control plane отдельно | AC-STATE-005, AC-DOC-002 |
| Полная decimal fill цепочка | Существуют ещё int64 DTO; t-63 только сохраняет имеющуюся точность | t-58 | AC-COMP-004; полный numeric repair не засчитывается |
| Placement-unknown / durable attempts | Account request не заменяет resolver | t-58 | AC-ERR-009, AC-SEC-005 |
| Reserve/admission transaction и account lock | Отдельная гарантия accounting/risk | t-59/t-36 | AC-DATA-012 ограничен уже принятыми transaction-контрактами операций t-63 |
| Net reconciliation / evaluator | Не являются предметом identity | t-73/t-50/t-62 | AC-DOC-003 и scoped данные; net/freshness не принимаются |
| Versioned package apply / desired state / общий config refactoring | D2 принят в простом варианте | t-56/t-57/t-64 | AC-ERR-004/013, AC-STATE-001/002 |
| Lease/fencing всей системы при двух writers одного account | T-63 даёт DB-конкурентность identity, не новую ownership-политику | Текущий lifecycle, t-58/t-59 | AC-CONC, AC-SEC-003/004; owner guards не снимаются |
| Broker ID lifetime/cardinality | Контракт уже принят из подтверждения пользователя; повторное исследование не требуется | t-63, DEC-008; ASM-001 CLOSED | AC-DATA-015 проверяет соблюдение контракта и источник, а не открытый внешний вопрос |
| Реальные legacy данные / production rollout | На этом этапе БД не исследуется; D1 предусматривает окно внедрения | Оператор и t-63 | AC-DATA-001–004, AC-COMP-001–003 на тестовой БД |
| Изменение credentials/rotation, новые capacities/timezone | Поведенческой дельты в requirements нет | Существующие контракты | AC-SEC-007 сохраняет отсутствие утечки, без новой auth-политики |

Принятое ограничение DEC-009/RISK-008: автоматическое восстановление unknown legacy не гарантируется.
Это не потеря source history и не право угадать тип; дополнительный источник evidence/repair API вне t-63.

## 18. Gaps входных требований

Блокирующих gaps для определения AC не обнаружено. ASM-001 закрыт DEC-008: OrderId/trade_id
не переиспользуются, OrderId и ExecId раздельны и связаны 1:1. Контрактные fixtures фиксируют эти
свойства; новый второй ExecId для доказанного OrderId означает conflict.
Новый ExecId-only ответ и исторический fallback E/E — разные сценарии: первый сохраняет неизвестный
OrderId без подстановки, второй сохраняет исходную legacy историю. Архитектура обязана определить
миграцию и корреляцию, не удаляя исходные IDs/ссылки и не возобновляя запрещённый fallback.
Все 75 активных REQ покрыты 97 активными AC; прежние ID сохранены как tombstones.
DEC-009 отдельно покрыт сохранением unknown history и отказом автоматической корреляции.

## 19. Профиль полноты AC

| Аспект | Применим | AC / почему N/A |
|---|---|---|
| Happy + prohibited effect | Да | AC-HAPPY-001–005, AC-SEC-003–006 |
| State machine | Да | AC-STATE-001–006, AC-ERR-005; новые position terminal transitions вне scope |
| Boundaries | Да | AC-EDGE-001–003/005–009, AC-CONF-001–006; NULL не заменён пустой строкой |
| Concurrency/isolation | Да | AC-CONC-001–010, AC-NFR-001, AC-COMP-005 |
| Persistence/replay/crash | Да | AC-DATA-001–017, AC-REC-002–008; crash после durable evidence |
| Errors/retry/cancellation | Да | AC-ERR-001–015; conflict не обходится fallback, infra budget сохраняется |
| Config/time | Да / N/A для новой временной политики | AC-CONF-001–006; нет новой timezone/границы расписания |
| Observability lifecycle | Да | AC-OBS-001–005; db_up re-arm, gauge cleanup, реальные writers |
| Security/trust/account isolation | Да | AC-SEC-001–007, AC-CONF-001–003 |
| Performance/backpressure/resources | Да / N/A для новых capacities | AC-NFR-001/002, AC-ERR-001/004/012; без придуманного SLA |
| Consumers/docs | Да | AC-COMP-001–005, AC-DOC-001–004 |
| Математика/fixtures | Да | Независимые counts, decimal equality/max и согласованные parent fixtures; новых формул нет |

Покрытие в матрице означает наличие специфицированного сценария, а не PASS реализации.
Verification revision 1 существует по прежним входам и остаётся stale; plan отсутствует.

## Downstream impact revision 3

Вход — requirements revision 3. На выходе этапа 01 constraints revision 4 требует пересмотра по DEC-009; verification revision 1
остаётся stale. Старые AC-REC-001/AC-EDGE-004 заменены AC-REC-007/AC-EDGE-009, история сохранена.
Проверки не запускались; это нормативные сценарии этапа 01. Следующий шаг authoring chain — этап 02.
