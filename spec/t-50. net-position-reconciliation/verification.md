# Проверка спецификации: единый account catch-up и typed read API (t-50)

## SPEC-007 — delta COR-003 (PASS)

verification_id: SPEC-007
Статус: PASS — новых findings по delta не выявлено
Входы: requirements.md r7; acceptance_criteria.md r7; constraints.md r6; plan.yaml r5
Проверяющий контекст: независимый reviewer, 2026-10-07; master HEAD a693d041366c16cb82c2489e814d3ea7bffe212a

- **Статус:** PASS — независимый reviewer не выявил findings. REQ-010/AC-EDGE-007/CON-006 и plan r5 согласуются с t-74; canonical OrderID/OrderIdentityID используются в order/trade attribution, ExecID остаётся source-scoped diagnostics; preflight выполняется до application boundary в обычном и process catch-up путях; отказ не открывает reconciled gate и не оставляет частичных side effects.
- **Входы:** requirements.md r7; acceptance_criteria.md r7; constraints.md r6; plan.yaml r5.
- **Delta:** t-50 принимает t-74 OrderID/OrderIdentityID-only identity; operation ExecID не связывает Trade или данные разных источников. GetOrders catch-up валидирует весь snapshot до применения первой строки и fail-closes при любой строке без OrderID.
- **Обязательные вопросы:** соответствуют ли REQ-010/AC-EDGE-007/CON-006 коду и t-74; проверяет ли preflight реальные bulk и process catch-up callers; не трактуется ли отсутствие OrderID как успешный или частично применённый source; не расходится ли Trade coverage с canonical `Trade.OrderIdentityID`/`OrderID`.
- **Evidence:** T50-EV-COR-003-SPEC-007-01; reviewer подтвердил совпадение SHA-256 REQ/AC/CON/plan с master HEAD. Код и тесты reviewer не запускал; implementation validations приведены в status.md. Findings: нет.
- **Verdict:** PASS по нормативной и кодовой delta COR-003. Это не заменяет task/phase validations и финальный 06; история SPEC-005 сохранена ниже.

## Сохранённая история SPEC-005

verification_id: SPEC-005
Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Входы: requirements.md r5; acceptance_criteria.md r5; constraints.md r4; delta после SPEC-004
Проверяющий контекст: независимый reviewer

## Findings

Нет новых findings по delta SPEC-005-F01.

## Итог

Независимо проверено требование, что late Account frame прежней subscription generation после cutover является полным no-op для canonical payload/version, freshness/apply ack и persisted event/snapshot. AC-EDGE-006 задаёт проверяемый порядок: сохранить исходные payload/version/evidence, задержать старый кадр до cutover без смены transport generation, доставить его и проверить отсутствие state/evidence/event delta; затем подтвердить обычное применение кадра полной текущей identity. Это согласуется с t-41 REQ-INV-002, AC-CONC-009 и AC-DATA-006; владение generations остаётся у t-41.

Прежние гарантии SPEC-001/002/003 сохранены по предыдущему evidence: AC-HAPPY-004 требует apply ack после завершения reducer/dedup; receive timestamp и полная generation identity проходят с кадром через очереди; кадр старой identity не подтверждает freshness. Их независимая повторная проверка не выполнялась.

Тесты и код не проверялись в этой документарной delta-проверке. Для реализации остаётся актуальным кодовое evidence SPEC-003 о том, что текущие adapter/queues/reducer ещё не переносят эти метаданные и reducer назначает receive time после очередей; см. историю SPEC-003 ниже.

## Сохранённая история SPEC-004

- Входы: requirements.md r4; acceptance_criteria.md r4; constraints.md r3; delta после SPEC-003-F01.
- Verdict: `ГОТОВО К ПЛАНИРОВАНИЮ`, новых findings не выявлено.
- Проверено: полная auth/transport/subscription identity, сохранение её с Account frame, отсечение прежней subscription generation при неизменном transport generation; согласованность с t-41 REQ-INV-002, AC-CONC-009, AC-DATA-006 и AC-REC-004.
- При последующей author-side сверке обнаружен отдельный пробел SPEC-005-F01: r4 запрещала freshness ack старого кадра, но явно не запрещала изменение им canonical payload/version и persisted event/snapshot. Исправлено в r5 и независимо проверено настоящим SPEC-005.

## Сохранённая история SPEC-003

- Входы: requirements.md r3; acceptance_criteria.md r3; constraints.md r2; delta после SPEC-002-F01.
- Verdict: `ТРЕБУЕТ ДОРАБОТКИ`; SPEC-003-F01 — не определена полная generation identity для freshness кадра: старый кадр локальной подписки мог пройти по неизменившемуся transport generation.
- Коррекция: requirements/AC/constraints r4/r4/r3; добавлен AC-EDGE-006. SPEC-004 проверил эту delta без новых findings.
- Кодовое evidence: `internal/account_stream/account_streaming.go:69-80`, `internal/account_stream/account_stream_provider.go:92-96,236,274-283`, `internal/account_stream/reducer.go:135,168-175,249-255`; текущий путь не переносит receive time/generation до reducer. Этот код не перепроверялся в SPEC-004/005.

## Сохранённая история SPEC-002

- Входы: requirements.md r2; acceptance_criteria.md r2; constraints.md r1; delta после SPEC-001-F01.
- Verdict: `ТРЕБУЕТ ДОРАБОТКИ`; SPEC-002-F01 — нормативные REQ/AC/CON не гарантировали фиксацию receive timestamp до очередей.
- Evidence snapshot: `/private/tmp/t50-spec002-review-20261005.tgz`, SHA-256 `66f440ec35e61732e891ae6ec5e24b02f66b2315de962ab82bcf6f2fce13de03`.
- Исправлено в requirements/AC/constraints r3/r3/r2; normative gap был подтверждён закрытым SPEC-003 и повторно использован в SPEC-004/005.
