# Журнал этапов: t-65 close-order-stream-race

## Шаг 1 — proposal и повторный аудит

Статус: COMPLETE

- Выбран свободный номер `t-65` по основному checkout.
- Подготовлен подробный proposal по инциденту закрытия 2026-10-01.
- Зафиксированы связанные дефекты ранней trade attribution и stale pending.
- Выполнена повторная сверка proposal с исходным кодом, тестами t-43 и смежными t-50/t-53/t-54/t-58.
- По итогам self-review proposal исправлен: общий result-lock, open-result race, recovery ordering,
  точная матрица terminal statuses, независимость `close_filled=0` от потерянного trade.
- Владелец выбрал split: t-65 — bounded safety hotfix; raw-inbox/late-attribution — отдельный ранний
  самостоятельно принимаемый срез t-53.
- В proposal добавлены плюсы/минусы решения, влияние на scope, зависимости и критерии двух deliverable.
- После завершения этапа — обязательная остановка перед `requirements.md`.

## Повторный code review proposal с учётом t-41/t-63

Статус: COMPLETE — остановка перед `requirements.md` сохраняется.

- Выполнен `$spec-code-review` против исходного кода, t-41 revision 2/2/2 и t-63 revision 3/3/5.
- Добавлен `proposal_review.md` со стабильными findings SCR-65-001—005; SCR-65-005 не блокирует t-65 и
  возвращён владельцу t-41 как stale ссылка на prerequisite t-63 revision 3 вместо revision 5.
- Proposal уточнён: evidence-aware terminal no-op, один recovery lock с re-read и draft coverage,
  совместимость/pорядок поставки t-65 → t-63 и пересекающихся частей t-41.
- Deferred log-and-drop ошибка order apply зарегистрирована R6 в backlog t-51.
- Production-код, tests, migrations, plan/status и рабочая БД не изменялись; runtime-команды не запускались.
- Следующий этап остаётся `00-proposal-to-requirements` и требует отдельного подтверждения пользователя.

## Шаг 2 — requirements

Статус: COMPLETE — остановка перед `acceptance_criteria.md`.

- Создан `requirements.md`, revision 1: baseline evidence, принятые решения, scope и стабильные
  `REQ-*` для status/evidence matrix, process-local и cross-process ordering, persistence/audit,
  recovery/replay/restart/pending, ошибок, наблюдаемости и bounded isolation.
- Зафиксирована совместимость с t-63 (`AccountID`, `OrderRef.IdentityID`) и интеграционная граница t-41:
  hotfix функционально не ждёт t-63, но rebase не вправе вернуть unscoped/raw-ID fallback или потерять
  гарантии t-65.
- Сохранены владельцы deferred scope: trade-before-order — t-53, `placement_unknown` — t-58,
  order-apply fail-closed escalation — t-51; t-65 не вводит их реализации скрыто.
- Сверены завершённые t-27/t-32/t-42/t-43, актуальные t-41/t-63, robot docs и CHANGELOG.
- Обнаруженный stale close-flow в `docs/robot/position-book.md` оформлен как `REQ-DOC-001`, а не принят
  за действующий контракт; фактическим predecessor остаётся t-43.
- Production-код, tests, migrations, plan/status и рабочая БД не изменялись; runtime-команды не запускались.
- Следующий этап — `01-requirements-to-acceptance-criteria`; переход только после явного подтверждения.

## Шаг 3 — acceptance criteria

Статус: COMPLETE — остановка перед `constraints.md`.

- Создан `acceptance_criteria.md`, revision 1, на основе requirements revision 1.
- Все 58 `REQ-*` включены в coverage matrix; сценарии покрывают status/evidence matrix, оба порядка
  result/stream, точное TOCTOU-пересечение, cross-process transitions, recovery/replay/restart/pending,
  error classification, наблюдаемость, account isolation и bounded I/O.
- Уровни проверки разделены: unit/component для state и concurrency, store-integration только для
  persistence/atomicity/isolation, contract/static для совместимости и документации.
- Store-integration ограничена `internal/testdb.URL(t)` и `*_test`; live broker/robot, production DB,
  credentials и `make generate` запрещены.
- Deferred scope t-53/t-58/t-51/t-50/t-41 не превращён в скрытые AC t-65; проверяется сохранение границы,
  владельца и mitigation.
- Gaps нормативного поведения не обнаружены; production-код, tests, migrations, plan/status не изменялись.
- Следующий этап — `02-architect-constraints`; переход только после явного подтверждения пользователя.
