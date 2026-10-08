# Независимая верификация спецификации: Метрики отчётов ТС (t-67)

Статус: ДЕЛЬТЫ НЕЗАВИСИМО ПРОВЕРЕНЫ — PASS
Ревизия: 4
Основано на requirements revision: 3
Основано на acceptance criteria revision: 4
Основано на constraints revision: 5
Изменения ревизии: сохранён исходный verdict этапа 03 и PASS независимого review MultiStrategy; добавлена и независимо проверена дельта REQ-CONF-003 / AC-CONF-003 по обязательному GenerateKey каждого supported config.
Независимость: требования/AC/constraints подготовлены ранее; текущий reviewer их автором не является
Текущие дельты: PASS; исходные findings этапа 03 и MultiStrategy delta не переоткрываются.

## 1. Решение и границы

Решение: спецификация согласована для перехода к этапу 04 (планирование). CON-SCOPE-001 rev 2
разрешает изменения для активных REQ/AC в заявленном change surface и сохраняет явные исключения.
Ранее отсутствовавший backend baseline получен из основного checkout; его HEAD совпадает с указанным
в requirements SHA `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`.

Проверялись исходники backend, migrations, API, frontend и цепочки вызовов в основном checkout;
изменения исходников не вносились, тесты/сборка/БД не запускались. Файлы t-67 доступны в
`frontend/spec/`, код — в корне основного checkout. Файл `.agents/skills/spec-code-review/SKILL.md`
в checkout отсутствует, поэтому применена документированная ручная проверка по REQ/AC/constraints.
Это ограничивает соответствие локальному reviewer workflow, но не мешает подтверждению baseline.

## 2. Входы и lineage

| Артефакт | Ревизия/статус | Результат |
|---|---|---|
| requirements.md | rev 1 / ГОТОВО К ФОРМИРОВАНИЮ AC | PASS; исходные claims сверены с кодом |
| acceptance_criteria.md | rev 1 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | PASS; независимые oracle и границы проверены на согласованность |
| constraints.md | rev 2 / ГОТОВО К ВЕРИФИКАЦИИ | PASS; lineage и scope соответствуют входным документам |
| Основной checkout | HEAD `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb` | PASS; совпадает с baseline requirements |

SHA-256 requirements: `23a4496153eb23ae80c92d1d24b40ae58698a93d1fc1dbc3e7dfc302916b0c73`.
SHA-256 AC: `2151d3c84b1f6e7ce4a6b2fbb138a18705c7358727e163351d97e0629bb7bec5`.
Оба значения совпадают с constraints rev 2.

## 3. Findings

### VER-001 — Ограничение scope противоречило требованиям

- Статус: CLOSED.
- Проверка: CON-SCOPE-001 rev 2 разрешает необходимые изменения по активным REQ/AC в §17 и исключает
  только перечисленные посторонние области: торговые сигналы, broker/account state, исторические
  миграции, внешние сервисы, production data и несвязанные файлы.
- Итог: конфликт rev 1 устранён; требованиям не приходится нарушать constraint.

### VER-002 — Backend baseline отсутствовал в frontend checkout

- Статус: CLOSED.
- Evidence: основной git checkout доступен по `..`; `git rev-parse HEAD` равен
  `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`, указанному в requirements §2. Доступны
  `internal/`, `migrations/`, `cmd/`, `frontend/src/` и тестовые файлы.
- Независимо подтверждены ключевые claims EVD-001…013 чтением соответствующих owners/call sites,
  включая executor/report/statistic/store/API/frontend и основные миграции. Skill
  `.agents/skills/spec-code-review/SKILL.md` отсутствует; это отражено как ограничение метода,
  а не как непроверенный baseline.

## 4. Source → requirements и реализуемость

| Поток | Evidence из основного checkout | Результат |
|---|---|---|
| Единицы execution/general/capital | `internal/trading_system/executor.go` умножает execution profit на 100; general report хранит fraction; `capital_report.go` умножает дневные проценты на 100 | CONFIRMED; REQ-INV-001 и display-boundary требования обоснованы |
| Rate и identity | executor жёстко передаёт `0.15`; только отдельные config имеют rate; ранний lookup идёт по `(ts_name,idempotency_key)` | CONFIRMED; REQ-CONF/DATA корректно требуют общий контекст и полную identity |
| Дневные риск-метрики | `DailyReturns` начинает со второй точки; Sharpe/Sortino используют `/365`, не годовую annualization; downside и `std_negative_dev` не совпадают с новыми oracle | CONFIRMED; AC-HAPPY-002/003 требуют заменяющие независимые формулы |
| Drawdown/Calmar | `Drawdowns` делит денежный max drawdown на последний peak; Calmar в general report делит annual return на деньги | CONFIRMED; AC-HAPPY-004 адресует дефект |
| Поля и persistence | `win_rate` хранит payoff; `math_expectation` присутствует в модели/allowlist/schema; bars поле имеет конфликт JSON tag и не включено в полный путь | CONFIRMED; требования переименования/удаления/bars покрывают фактический surface |
| Series/break-even/drag | max-consecutive зависит от порядка входного массива; нулевая сделка сбрасывает streak; drag использует max streak × avg loss и sentinel | CONFIRMED; REQ-FUNC-008…011 задают требуемые оракулы |
| API и frontend consumers | DTO отдают non-nullable floats и legacy имена; execution UI отображает `profit_rel` как points; percent formatter умножает general values на 100 | CONFIRMED; nullable canonical contract и consumer update необходимы |
| Persistence и transaction | executor уже объединяет execution/deals/report под одной транзакцией; API/store list/filter/distribution читают таблицы напрямую; report direct paths есть вне общего executor | CONFIRMED; constraints указывают атомарного publisher, SQL projection и перечисляют direct paths как область работы |

Требования различают подтверждённый baseline и целевое поведение. Ни один из проверенных baseline
дефектов не трактуется как уже исправленный. Ограничение production data и отсутствие live/broker
изменений согласуются с CON-SEC-001 и CON-SCOPE-001.

## 5. Согласованность REQ → AC → constraints

- Coverage matrix AC ссылается на действующие требования; проверенные edge cases имеют независимые
  числовые оракулы, включая первый день, NULL против 0, неизвестные единицы, ties и пустые выборки.
- Constraints задают нужные owners/seams для config adapters, calendar, publisher, canonical projection,
  normalization, HTTP aliases и frontend adapter. Они описывают целевое устройство, не выдают его за
  существующий baseline.
- CON-SCOPE-001 rev 2 согласован с полным scope requirements и §17; прежнее VER-001 закрыто.
- Критерии не требуют production DB, брокера или live-трейдинга; проверки ограничены unit/contract и
  тестовой БД по AC/constraints.
- Новый plan.yaml ещё не создан; старый plan.yml явно помечен историческим draft и не должен быть
  использован как исполнительный план.

## 6. Проверки и ограничения

| Проверка | Результат |
|---|---|
| Git baseline / SHA | PASS: HEAD совпал с заявленным baseline |
| Hash requirements и AC против constraints | PASS |
| Прямое чтение основных backend owners/call sites/API/frontend | PASS; статическая проверка |
| Проверка CON-SCOPE-001 rev 2 | PASS |
| Reviewer skill | NOT AVAILABLE: `.agents/skills/spec-code-review/SKILL.md` отсутствует |
| Сборка, unit/integration tests, БД | NOT RUN: не являются проверками готовности этапа 03 |

Полная техническая валидация реализации будет частью downstream acceptance по каждому AC; этот
документ подтверждает готовность спецификации к планированию, а не готовность к production rollout.

## 7. Downstream

- VER-001 и VER-002 закрыты; открытых blockers/majors/minors нет.
- Следующий этап: 04 — создать новый `plan.yaml` из requirements rev 1, AC rev 1 и constraints rev 2.
- Реализация не начиналась. `status.md` и execution task status не создавались, поскольку текущий
  этап — независимая проверка спецификации.

---
Этап 03 завершён: передать на этап 04 планирования.

## 8. Независимая проверка дельты MultiStrategy — 2026-10-07

**Результат: PASS** для дельты REQ rev 2, AC rev 3 и CON rev 4.

Проверка выполнена новым независимым reviewer context после уточнения MultiStrategy input contract.
Проверены REQ-ERR-004, AC-ERR-004/AC-DATA-007, CON-ERR-001/CON-DATA-003, plan task-1.4/task-3.1
и фактические вызовы `internal/trading_system/executor.go` и
`internal/trading_system/backtests/multi_strategy/multi_strategy.go`.

- AC-ERR-004 доказывает ошибку при отсутствующем ID до cache hit, вложенного Execute и публикации.
- AC-DATA-007 доказывает использование того же resolved snapshot без повторных lookup после preflight.
- План ставит preflight до executor cache lookup и передаёт тот же snapshot вложенному исполнению.
- Открытых замечаний к этой дельте нет. Тесты и БД не запускались; реализация не проверялась.

Эта запись не пересматривает findings VER-001/VER-002 этапа 03 по исходной спецификации; она
верифицирует только указанную дельту.

## 9. Независимая проверка дельты GenerateKey — 2026-10-07

**Результат: PASS** для REQ-CONF-003, AC-CONF-003 и CON-CONF-001 rev 5.

Reviewer независимо сверил требование с REQ-DATA-001/002, AC-DATA-001 и plan task-1.2, затем
статически проследил executor → `getIdempotencyKey` → cache lookup / `TradingSystem.Execute`.
Подтверждено: каждый из 12 supported config имеет `GenerateKey`; helper вызывает его один раз до cache
lookup, отклоняет отсутствие метода/ошибку генерации и добавляет rate/version только после успешного
вызова. AC-CONF-003 покрывает nil params и неизменность пользовательского ключа; persisted context
остаётся в AC-DATA-001. Противоречий и открытых замечаний к дельте нет.

Проверка статическая, независимый reviewer не менял файлы; тесты и БД не запускались. Реализация
целиком не подтверждена этой проверкой и остаётся в task-1.2.
