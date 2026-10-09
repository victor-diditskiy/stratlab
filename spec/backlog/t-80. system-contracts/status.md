# Статус T-80 — постоянные контракты системы

Обновлено: 2026-10-09T22:42:40+03:00
Состояние задачи: COMPLETE подготовки / READY_FOR_INTEGRATION на T.
Текущий шаг полного flow: 06 завершён, ГОТОВО К ПРИЁМКЕ; knowledge/backlog выполнены.
Завершены 22 из 22 этапов. Blockers и обязательный остаток подготовки отсутствуют.
Следующее возможное действие: отдельно разрешённая Git-интеграция по [integration.md](integration.md).
Доменные контракты не включены в master; INTEGRATED не заявлен. Commit/push не выполнялись.

## Результат и границы

18 доменных r01, 299 REQ/AC/CON, 102 GAP RECORDED; common распределён по семантическим владельцам.
[Карта доменов](../../contracts/README.md), [карта миграции](migration-map.md),
[расхождения](requirements_discrepancies.md), [финальная проверка](final-verification.md).
Полный пакет находится в основном checkout по REQ-010a. Worktree — read-only источник B.
Автоматическое продолжение REQ-015 соблюдено: checkpoint не требовали команды «продолжай».

| Параметр | Факт |
|---|---|
| Целевой ref | локальный refs/heads/master |
| B | 1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8; refs/t80/baseline |
| P / T / last_reconciled_sha / target_sha | c13fd5ea230c6e2404ee330573c98f847769ed2e |
| Диапазон сверки | B..T; ADDED 3 ACCOUNTED, REMOVED 0; runtime неизменен |
| Worktree B | /private/tmp/t80-system-contracts; codex/t80-system-contracts |
| Основной checkout | /Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader |
| process_release_id | t80-process-20261009-01, PROCESS_ACTIVE; EV-ACTIVE-001 |
| integration_id | t80-contracts-20261009-01; READY_FOR_INTEGRATION, integration SHA отсутствует |
| Runtime WIP stash | 4723c1317425f9a2a9156b5454a90301194a2959; сохранён, не восстановлен |
| pending_operation | нет |

Ранняя отдельная Git-авторизация использована для a862ecd/3720b4b/c13fd5e; новых разрешений
на commit/push не предполагается. Последующее изменение T или существенных текстов пакета
требует адресной сверки перед поставкой; этот COMPLETE относится к указанному срезу.

## Этапы

Все исторические доменные PASS на B актуальны на T: поведение/зависимости не изменены,
12 кандидатов идентичны снимкам, шесть редакционных CON-правок проверены итоговым evidence.
Число этапов не является процентом трудозатрат или runtime-покрытия.

| № / stage_id / домен | Статус | Результат | Проверки | Остаток | Подробности |
|---|---|---|---|---|---|
| 1 / ST-COMMON / common | COMPLETE | Изоляция B; карта всех областей, maintenance и переходные шаблоны; common без отдельной нормы с основанием | EV-ISO-001 / EV-COMMON-001 / EV-RECOVERY-001 PASS на B; актуальность на T ещё не установлена | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Результат](#st-common), [checkpoint](checkpoint_phase-1.md) |
| 2 / ST-PROCESS / процесс | COMPLETE | Полный ранний пакет включён локальным ff-only; WIP восстановлен | EV-PATHS-001 / EV-PACKAGE-001 / EV-GIT-001 / EV-ACTIVE-001 PASS; P зафиксирован | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Результат](#st-process), [checkpoint](checkpoint_phase-2.md) |
| 3 / ST-IDENTITY / identity | COMPLETE | MIG-002: identity/r01, 10 REQ/AC, CON, 4 ограничения и 3 GAP | EV-IDENTITY-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Карта](migration-map.md), [checkpoint](checkpoint_phase-3.md) |
| 4 / ST-REPORTS / report-metrics | COMPLETE | MIG-003: r01, 13 REQ/AC, 2 CON, 6 ограничений и 3 GAP | EV-REPORTS-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Карта](migration-map.md), [checkpoint](checkpoint_phase-4.md) |
| 5 / ST-REFERENCE / reference-data | COMPLETE | MIG-004 COMPLETE; кандидат r01, 4 REQ/4 AC/1 CON, 3 GAP | EV-REFERENCE-001 PASS static на B; runtime/DB NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Карта](migration-map.md), [checkpoint](checkpoint_phase-5.md) |
| 6 / ST-MARKET-DATA / market-data | COMPLETE | MIG-005 COMPLETE; кандидат r01, 5 REQ/5 AC/1 CON, 4 GAP | EV-MARKET-DATA-001 PASS static на B; runtime/DB/network NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Карта](migration-map.md), [checkpoint](checkpoint_phase-6.md) |
| 7 / ST-TRANSPORT / broker-transport | COMPLETE | MIG-006 COMPLETE; r01, 7 REQ/7 AC/1 CON, 8 ограничений, 6 GAP | EV-TRANSPORT-001 PASS static на B; runtime/network/DB NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-7.md), [evidence](evidence/transport-20261009/validation.md) |
| 8 / ST-EVENTS / event-delivery | COMPLETE | MIG-007 COMPLETE; r01, 6 REQ/6 AC/1 CON, 6 ограничений, 4 GAP | EV-EVENTS-001 PASS static на B; runtime/DB NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-8.md), [evidence](evidence/events-20261009/validation.md) |
| 9 / ST-ORDERS / order-management | COMPLETE | MIG-008 COMPLETE; 9 REQ/9 AC/1 CON, 6 ограничений, 4 GAP | EV-ORDERS-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-9.md), [evidence](evidence/orders-20261009/validation.md) |
| 10 / ST-TRADES / trade-accounting | COMPLETE | MIG-009 COMPLETE; r01, 9 REQ/9 AC/1 CON, 10 ограничений, 5 GAP | EV-TRADES-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-10.md), [evidence](evidence/trades-20261009/validation.md) |
| 11 / ST-RECONCILIATION / account-reconciliation | COMPLETE | MIG-010 COMPLETE; r01, 7 REQ/7 AC/1 CON, 8 ограничений, 2 GAP | EV-RECON-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-11.md) |
| 12 / ST-POSITIONS / position-lifecycle | COMPLETE | MIG-011 COMPLETE; r01, 8 REQ/8 AC/2 CON, 7 ограничений, 3 GAP | EV-POSITIONS-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-12.md) |
| 13 / ST-RISK / risk-admission | COMPLETE | MIG-012 COMPLETE; 3 REQ/3 AC/1 CON, 3 ограничения, 2 GAP | EV-RISK-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-13.md) |
| 14 / ST-ROBOT-LIFECYCLE / robot-lifecycle | COMPLETE | MIG-013: 8 REQ/AC, 2 CON, 10 ограничений, 9 GAP | EV-LIFECYCLE-001 PASS static на B; runtime NOT_RUN | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-14.md) |
| 15 / ST-LIVE-STRATEGIES / live-strategies | COMPLETE | MIG-014: 7 REQ/AC, 1 CON, 8 GAP | EV-STRATEGIES-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-15.md) |
| 16 / ST-ANALYTICS / market-analytics | COMPLETE | MIG-015:8 REQ/AC,1 CON,11 GAP | EV-ANALYTICS-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-16.md) |
| 17 / ST-OFFLINE / offline-trading | COMPLETE | MIG-016:11 REQ/AC,1 CON,12 GAP | EV-OFFLINE-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-17.md) |
| 18 / ST-SCENARIOS / scenario-research | COMPLETE | MIG-017:8 REQ/AC,1 CON,8 GAP | EV-SCENARIOS-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-18.md) |
| 19 / ST-INTERFACES / user-interfaces | COMPLETE | MIG-018:9 REQ/AC,1 CON,9 GAP | EV-INTERFACES-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-19.md) |
| 20 / ST-OBSERVABILITY / observability | COMPLETE | MIG-019:7 REQ/AC,1 CON,6 GAP | EV-OBS-001 PASS static | На T подтверждено EV-RECONCILE-001; обязательного остатка нет | [Checkpoint](checkpoint_phase-20.md) |
| 21 / ST-FINAL / сверка | COMPLETE | 3 SHA ACCOUNTED; 18 доменов на T; пакет и указатели | EV-RECONCILE-001 / EV-PACKAGE-002 PASS | Остатка нет | [checkpoint](checkpoint_phase-21.md) |
| 22 / ST-TRANSFER / передача | COMPLETE | Пакет сверен на месте по REQ-010a | EV-TRANSFER-002 PASS | Остатка нет | [checkpoint](checkpoint_phase-22.md) |

## Актуальное evidence

| Evidence / validation | Способ и результат | Состояние / пределы |
|---|---|---|
| EV-ACTIVE-001 / VAL-PROCESS-ACTIVE | PASS фактической ранней поставки | [activation.json](evidence/rollout-20261009/activation.json), P=T |
| Доменные EV / VAL-DOMAIN-* | PASS static, ссылки checkpoint 3…20 выше | checked.zip и semantic-review каждого домена; B/T совпадают |
| EV-OBS-002 / VAL-DOMAIN-OBSERVABILITY | PASS static, уточнение источников и ID | [дополнение](evidence/final-20261009/obs-supplement.md); прежний VAL-DOMAIN-OBS — историческое сокращение |
| EV-RECONCILE-001 / VAL-RECONCILE | PASS Git trees + авторский разбор | [reconcile.json](evidence/final-20261009/reconcile.json), [review](evidence/final-20261009/review.md) |
| EV-RECONCILE-MODEL-001 | 32 сценария PASS | `python3 …/evidence/final-20261009/check_models.py`; [result](evidence/final-20261009/model-result.json) |
| EV-PACKAGE-002 / VAL-PACKAGE | PASS static, ID/ссылки/WIP/publication preview | `python3 …/evidence/final-20261009/check_final.py`; [structure](evidence/final-20261009/structure-result.json) |
| EV-TRANSFER-002 / VAL-STAGE-TRANSFER | PASS побайтовой сверки основного checkout | `python3 …/evidence/final-20261009/package.py`; [manifest](evidence/final-20261009/package-manifest.json), [result](evidence/final-20261009/transfer-result.json) |
| EV-FINAL-COVERAGE-001 / VAL-FINAL-COVERAGE | PASS static по всему сервису и handoffs | [review](evidence/final-20261009/review.md), карта MIG и доменные evidence |
| EV-FINAL-PROCESS-001 / VAL-FINAL-PROCESS | PASS static/model всех входов | review/model-result, ранний process-result; gates/fallback сохранены |
| EV-FINAL-STATE-001 / VAL-FINAL-STATE | PASS итогового состояния | `python3 …/evidence/final-20261009/check_completion.py`; [result](evidence/final-20261009/final-result.json) |

Git safety и файловое восстановление — ранее выполненные модели
[evidence/exec05-20261009/git-safety-result.json](evidence/exec05-20261009/git-safety-result.json)
и [common-result.json](evidence/exec05-20261009/common-result.json); механизм не изменён,
исторические тексты и evidence доступны. Runtime/build/race/БД/network/live NOT_RUN во всей T-80.

## Восстановление и сохранность

Полные тексты: package.zip; только T-80 поверх T: overlay-on-T.zip; публикационный вариант:
publication-preview.zip. Manifest задаёт точные hashes и отделённые пересечения WIP.
Исходный status/план перед финалом — evidence/final-20261009/before.zip; исходные тела docs/skills —
pointer-before.zip. Ранние этапы и перенос REQ-010a остаются в checkpoints/evidence; их PASS не
переписаны задним числом. Перенос на месте не изменил master/ref/index и не восстановил stash.

## Knowledge/backlog

41 указатель связывает docs/skills с владельцами; полезные runbooks и будущие нормы сохранены.
Дополнительных правил для memory нет: методика уже содержит отбор, границы и актуальность evidence.
Backlog синхронизирован: DONE подготовки, зелёный T80, без новых зависимостей и без изменения
приоритетов других задач. GAP сохраняются отдельно для последующих разрешённых изменений.
