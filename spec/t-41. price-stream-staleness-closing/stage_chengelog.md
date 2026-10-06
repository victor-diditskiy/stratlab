# Журнал этапов T-41

## Шаг 1 — определение текущего этапа реализации

Статус: завершён.

- Активная задача: `T-41 — price-stream-staleness-closing`.
- Работа ведётся в основном checkout репозитория.
- `proposal.md` подготовлен и уточнён по результатам анализа исходного кода.
- `proposal_review.md` содержит результаты детального review и разбор найденных замечаний.
- Решение D1 принято в простом варианте: молчание Order/Trade/Account streams само по себе не запускает reconnect; периодический T-50 catch-up восстанавливает Order/Trade facts, Account freshness подтверждает только live frame apply ack.
- Решение D2 принято в простом варианте: full reconnect реализуется и тестируется в T-41, но в production остаётся выключенным до durable-фазы T-69; при необходимости полной замены transport manager закрывает placement admission и остаётся degraded.
- Открытых продуктовых решений, препятствующих преобразованию proposal в requirements, нет.

Следующий этап: шаг 2.1 — `00-proposal-to-requirements`.

### Решение от 2026-10-05 — unary Account catch-up

- Пользователь выбрал вариант A: unary `AccountService.GetAccount` исключён из catch-up.
- T-50 coordinator возвращает per-source read/apply result для Order/Trade. Account freshness остаётся отдельным
  обязательством до live frame текущего поколения и apply ack canonical reducer.
- Обновлены revisions: requirements, acceptance criteria и constraints — revision 3; coverage IDs и число требований
  не менялись, сценарии AC-DATA-004/005/006 и AC-REC-004 синхронизированы.
- Синхронизированы t-41 proposal, requirements, constraints, acceptance criteria и review; граница t-50 уточнена.

## Шаг 2.1 — proposal → requirements

Статус: завершён.

- Создан `requirements.md` со статусом `ГОТОВО К ФОРМИРОВАНИЮ AC`.
- Ревизия requirements: 1, первая версия.
- Зафиксировано 111 активных нормативных требований: 8 `REQ-INV`, 20 `REQ-FUNC`, 6 `REQ-STATE`,
  8 `REQ-CONC`, 6 `REQ-DATA`, 9 `REQ-REC`, 10 `REQ-ERR`, 7 `REQ-CONF`, 5 `REQ-TIME`, 8 `REQ-OBS`,
  4 `REQ-SEC`, 7 `REQ-NFR`, 9 `REQ-COMP`, 4 `REQ-DOC`.
- Baseline и происхождение требований оформлены как 14 `EVD-*` и 10 `DEC-*`; неподтверждённых допущений,
  влияющих на нормативный контракт, нет.
- Трассировка покрывает proposal, T41-R01—T41-R15, решения D1/D2 и границы T-48/T-49/T-50/T-69.
- Остаточные риски: недоказуемый silent half-open Order/Trade/Account до catch-up/heartbeat improvement;
  длительная production-деградация при запрещённом full reconnect до T-69; отсутствие close-deadline
  гарантии до T-48; локальное сопровождение fork до отдельной публикации; отсутствие полного net consistency
  до соответствующей фазы T-73.
- Deferred scope закреплён за владельцами: обязательное закрытие — T-48; Order/Trade catch-up и Account
  read/freshness — T-50; broker/local net consistency и watermark — T-73;
  durable `placement_unknown`/safe retry — T-69; публикация fork — отдельная будущая задача.
- Открытых вопросов нет.
- Downstream-документы отсутствуют: `acceptance_criteria.md`, `constraints.md`, verification и `plan.yaml`
  ещё не созданы и повторной проверки предыдущей ревизии не требуют.

Следующий этап: шаг 2.2 — `01-requirements-to-acceptance-criteria`.

## Шаг 2.2 — requirements → acceptance criteria

Статус: завершён.

- Создан `acceptance_criteria.md` со статусом `ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ`.
- Ревизия AC: 1; нормативный вход — requirements revision 1.
- Все 111/111 активных `REQ-*` присутствуют в coverage matrix и покрыты.
- Зафиксировано 105 активных сценариев: 10 `AC-HAPPY`, 8 `AC-STATE`, 7 `AC-DATA`, 3 `AC-EDGE`,
  10 `AC-CONC`, 10 `AC-REC`, 13 `AC-ERR`, 6 `AC-CONF`, 5 `AC-TIME`, 9 `AC-OBS`, 9 `AC-COMP`,
  4 `AC-SEC`, 7 `AC-NFR`, 4 `AC-DOC`.
- Каждый `AC-*` определён ровно один раз, включён в matrix, ссылается на существующие `REQ-*` и содержит
  предусловие, триггер, положительный/отрицательный oracle и требования к детерминизму/evidence.
- Уровни проверки: `unit`, `contract`, `component`, `store-integration/component`, `e2e-offline`, `static`
  и их узкие комбинации. Manual-only evidence отсутствует.
- Конкурентность и время проверяются fake clock/barriers; `-race` является только дополнительным evidence.
  Live broker/trading и рабочая БД запрещены; store-сценарии допускают только `*_test` через
  `internal/testdb.URL(t)`.
- Deferred scope не превращён в обязательства T-41: T-48 владеет close deadline, T-50 — реализацией
  catch-up/consistency, T-69 — durable placement outcome и production enablement full reconnect;
  публикация fork остаётся отдельной будущей задачей.
- Gaps входных requirements и непокрытые требования отсутствуют.
- Downstream-документы `constraints.md`, verification и `plan.yaml` ещё отсутствуют; предыдущих ревизий,
  требующих повторной проверки, нет.

Следующий этап: шаг 2.3 — `02-architect-constraints`.

Шаг 2.3 не начат: обязательная остановка task-flow до отдельного подтверждения пользователя.
