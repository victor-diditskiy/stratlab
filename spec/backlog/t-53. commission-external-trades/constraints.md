# Ограничения: Внешние сделки и поздняя атрибуция (t-53)
Статус: спецификация проверена SPEC-006; реализация и runtime evidence — status.md
Ревизия: 8
Входы: requirements.md r8; acceptance_criteria.md r6
Изменение r6: по findings F-009/F-010 SPEC-004 — retention и граница отказа записи реестра source
passes зафиксированы в CON-011.
Изменение r5: по решению пользователя фиксация source passes персистентна (durable реестр проходов);
реестр не является частью account-reconciliation домена и не создаёт второго владельца RECON-поколений.
Правка CON-011.
Изменение r4: generation-handoff решён пользователем — `generation_id` T-53 является отдельным
per-pass понятием provenance, независимым от RECON-REQ-005/006; дельта к account-reconciliation
не требуется. Правка CON-011.
Изменение r3: F-002 закрыт минимальным disposition contract; F-003 детализирован полным account-scoped generation/provenance contract. Решения r2 сохранены.

## Распределение владельцев

Обязанности identity, trade-accounting, account-reconciliation, position-lifecycle,
order-management и observability сохраняют владельцев из таблицы источников requirements.md.
Редакции r01 пока кандидаты; все ссылки на их ID ниже используются только для навигации.
Нормативные источники — прежние T-34/T-50/T-63 и docs, перечисленные адресно в той таблице.
T-53 владеет raw intake → attribution и передаёт доказанный факт существующему apply owner.

Сохранение неатрибутированного факта — `CODE_DIFF` к `TRADES-REQ-001`, а не новая копия постоянного
trade-accounting контракта. T-79, T-73, T-77 и T-69 остаются будущими или внешними границами и не
считаются реализованными гарантиями T-53.

## CON-001 — Account identity и неизменяемый broker fact

Trade identity и arbitration остаются в account scope T-63: уникальность — по принятой account/trade
identity, существующие typed O/E aliases и content-aware отказ не ослабляются. Raw trade, ещё не
связанный с robot/position, обязан сохраняться без фиктивной robot attribution и без обязательной
ссылки на неустановленного robot owner. Поведение при совместимом повторе и несовместимом содержимом
для known trades определяется `IDENTITY-REQ-009`/`IDENTITY-AC-009`. Raw comparator — task-local
REQ-002/021: он не требует отсутствующих родителей, не выдаёт raw O за canonical identity
и не заменяет проверки known-trade store при последующем handoff.
Связанные: REQ-001, REQ-002, REQ-005, REQ-013; AC-HAPPY-001, AC-EDGE-002/003.

## CON-002 — Intake, attribution и apply имеют разные границы

Account-level broker fact сначала становится durable; attribution и robot-level apply выполняются
после этого. Не вводить сетевой broker RPC под store/PositionBook locks. Арбитраж перехода attribution
сериализуется в account/trade scope; конкурентный проигравший перечитывает решение, а несовместимое
evidence фиксируется как conflict до robot apply. Это не объединяет запись attribution с T-34 apply в
одну транзакцию и не гарантирует crash-safe сходимость между этими границами. Такая гарантия вынесена
в T-79. Доступные процессу partial/unknown outcomes обязаны логироваться.
Связанные: REQ-001, REQ-004, REQ-006/007/015/016; AC-HAPPY-001/002, AC-ERR-001, AC-EDGE-006,
AC-OBS-002.

Целевым владельцем raw-intake дельты является будущая редакция доменного контракта
`trade-accounting` (TRADES): task-local нормы T-53 — переходная форма по переходному правилу
методики T-80, а не второй постоянный контракт. До такой редакции дельта живёт как task-local
REQ/AC/CON этой задачи и не объявляется действующей нормой домена.

## CON-003 — Единственный владелец robot effects

Существующий T-34 trade apply остаётся единственным владельцем canonical robot fills, VWAP, gross PnL
и PositionBook effects. Account-level ledger хранит также external/unresolved facts, но сам не назначает
их произвольной позиции и не меняет робот-книгу. Связанные: REQ-003, REQ-007, REQ-014;
AC-HAPPY-001/002/003, AC-EDGE-004.

## CON-004 — Attribution status не кодирует длительность ожидания

Статус отражает доказанное состояние, возраст — отдельный derived duration от неизменного первого
durable intake. Replay/resolver retry не меняют first-received timestamp. Threshold может вызвать
наблюдаемое overdue/alert, но не state transition. External разрешается только положительным
authoritative evidence или сохранённым disposition уполномоченного оператора с provenance, actor, time
и reason.
Противоречие после external/attributed фиксируется как conflict; исправление проходит аудируемое
разрешение с сохранением истории. Связанные: REQ-004, REQ-009—011; AC-HAPPY-003, AC-EDGE-001/002,
AC-OBS-001.

## CON-005 — Evidence precedence и поздний placement outcome

Account-scoped canonical order identity имеет приоритет. Comment — дополнительное проверяемое evidence,
не способ переопределить canonical identity. Bulk broker net/catch-up не является доказательством
результата конкретного placement. Для placement_unknown использовать durable attempt evidence T-69
только после доступности его контракта; пока его нет, сохранять unresolved. Эта узкая координация не
блокирует intake и resolver для остальных trades. Связанные: REQ-005, REQ-010, REQ-012;
AC-EDGE-002/005.

## CON-006 — Единая семантика stream/recovery и раздельное покрытие

Live stream, account GetTrades catch-up и durable replay сходятся к одному arbitration/apply contract.
Результаты разделяют сохранность account raw facts, attribution status и coverage известных robot fills:
durable unresolved fact подтверждает только intake, а не attribution/fill coverage. Критерий T-50
сохранён: неизвестная/неразрешённая связь, мешающая доказать его per-order fill completeness, остаётся
incomplete; T-53 не переписывает это в success и не меняет T-50 predicate.
Per-fact error isolation (REQ-006) — часть новой task-local дельты raw intake, а не изменение
действующего правила `TRADES-REQ-007` (`trade-accounting/r01`): текущий recovery завершает проход
по ordinary error (`internal/trading_robot/position/trade_recovery.go:232-233`), и T-53 не меняет
этот контракт — новая изоляция задаётся только для нового raw ledger.
T-52 владеет account lifecycle, T-73 — net reconciliation и TradingGate; T-53 предоставляет им account
facts, но не принимает их решения. T-65 владеет order/position status ordering и не является prerequisite
для raw intake. Связанные: REQ-006, REQ-008; AC-EDGE-004.

## CON-007 — Rollout и обратная совместимость

Существующие account-scoped known trades, trade identity и gross PnL сохраняют смысл и остаются
доступными. Новое хранение/чтение не должно терять или дублировать уже сохранённые facts; отсутствующие
исторические receive/source evidence нельзя выдумывать при переносе старых строк. Комиссии и financial
net PnL принадлежат T-77; net-position state/gate — T-73. Связанные: REQ-008, REQ-013, REQ-014.

## CON-008 — Наблюдаемость и broker data

Отчёт и метрики должны быть account-scoped; высококардинальные broker/order/trade/transaction IDs не
являются metric labels. External disposition принимается и аудируется по минимальному контракту
REQ-011/CON-010 — обязательные поля `source/actor/time/reason` и account-scoped идемпотентность;
ролевая модель авторизации не входит в минимальный контракт и является отдельным решением владельца
audit/authorization. Сырые payloads и broker evidence не попадают в логи без необходимости.
Связанные: REQ-009—011; AC-HAPPY-003, AC-ERR-002, AC-OBS-001.

## Совместимость и внешние зависимости

- T-63 завершена и предоставляет account identity/store guards.
- T-34 владеет текущим robot trade stream/apply/recovery путём.
- T-69 verification BLOCKED; attempt-specific path остаётся ограниченной контрактной зависимостью.
- T-65 интегрирована; финальная проверка находится в `spec/t-65. close-order-stream-race/final-verification.md`.
  Новый raw intake сохраняет её ordering, но не переносит position transitions в T-53.
- T-52 и T-73 — downstream consumers; их отдельная реализация не переносится в T-53.
- T-77 владеет комиссиями и financial net PnL.
- Production broker, рабочая БД, реальные сделки и изменяющие операции не применяются для проверки.


## CON-009 — Диагностика остаточного crash window

T-53 логирует доступные процессу ошибки, unknown outcomes, recovery retries и обнаруженные расхождения
между attribution и robot apply. Логи помогают расследованию и не заменяют durable intent, idempotent
apply receipt или crash-safe recovery; эти гарантии принадлежат T-79. Raw broker payload не попадает
в лог, а broker IDs не используются как metric labels. Связанные: REQ-010/016; AC-OBS-002.

## CON-010 — Минимальный external disposition

`external` принимается только при наличии `source`, `actor`, `time` и `reason`. В рамках минимального
контракта T-53 не определяет ролевую модель или каталог доверенных источников; это отдельное решение
владельца audit/authorization. Disposition account-scoped и идемпотентен по стабильному ключу.
Конфликтующее disposition не заменяет сохранённое и требует отдельного audit resolution.
Связанные: REQ-004/011; AC-HAPPY-003, AC-ERR-002.

## CON-011 — Account-scoped generation и provenance

Локальный account coordinator создаёт `generation_id` для source pass/reconnect; каждое событие и
попытка обработки несут `source_kind`, generation и outcome. Generation не заменяет broker trade
identity, не делает старый event новым фактом и не даёт stale attribution перезаписать новое без
arbitration result. Overlapping generations должны быть наблюдаемыми и не превращаться в silent success.
Legacy payload без generation не получает выдуманный ID, а помечается отсутствующим provenance и не
доказывает coverage. Provenance попыток обработки фиксируется аддитивно (requirements r4, REQ-017):
различие source_kind/generation_id между попытками одного факта само по себе не является
content/provenance conflict. По решению пользователя (requirements r5) этот `generation_id` —
отдельное per-pass понятие provenance локального coordinator, независимое от поколений координатора
account catch-up (`RECON-REQ-005/006`, `account-reconciliation/r01`): связывание не требуется,
дельта к account-reconciliation контракту не нужна. Фиксация проходов персистентна (requirements r6,
REQ-019): durable реестр source passes (account, source_kind, generation_id, границы, outcome)
принадлежит дельте T-53, не пересекается с account-кадрами reconciliation и не создаёт второго
владельца поколений RECON. Автоматическая retention реестра не заявляется (по образцу RECON-REQ-003,
`account-reconciliation/r01`): политика очистки принадлежит реализации или будущей дельте. Отказ
записи в реестр или падение процесса между проходом и фиксацией — диагностическая деградация: он не
отменяет effects прохода, не меняет его outcome для T-50 completeness и не ослабляет durable raw
intake (REQ-001); строгая durable-гарантия этого окна не входит в T-53 — реестр является носителем
provenance-диагностики по REQ-019, а не обязанностью intake. Связанные: REQ-006, REQ-015,
REQ-017—020; AC-EDGE-007/008.

## CON-012 — raw envelope до потери precision/presence

Live и GetTrades адаптеры передают исходные numeric evidence в raw слой до legacy conversion.
Raw payload версионируется, сохраняет presence/source string/parse outcome; decimal storage
не строится из уже округлённого float64. Raw validation status не смешивается с attribution status.
T-34 adapter получает только проверенный факт после durable intake/attribution и сохраняет прежний
финансовый контракт; legacy payload без исходного evidence не получает фиктивный exact marker.
Связанные: REQ-002/021/022, AC-DATA-001/002. Финансовые B–C принадлежат T-77.

Уточнения CON-002/006: ошибка intake данного fact запрещает его apply; независимый batch intake
не зависит от остановки T-34 apply по ошибке. Resolver не ждёт success T-50 и справедливо обходит
pending facts. Общий attribution guard обязателен для live/catch-up/replay, а не только late resolver.
CON-011 допускает диагностическую деградацию реестра, но не бесконечное ожидание: все DB-записи,
включая Finish на shutdown/WithoutCancel, имеют bounded timeout. Это не durable recovery T-79.

## Уточнение CON-001/006/012 по SPEC-005

Known-trade parent comparator не является raw comparator (REQ-002/021/022). Изоляция
полученных facts действует до batch conversion: чужой/пустой account отклоняется без угадывания,
но не лишает независимый доказанный fact intake; partial outcome не становится T-50 success.
Сохранение исходного numeric evidence не зависит от возможности поместить число в NUMERIC
или finite float64. AC-DATA-003 проверяет обе границы; финансовая арифметика T-34 сохраняется.
