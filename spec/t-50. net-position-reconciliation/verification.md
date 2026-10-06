# Проверка спецификации: единый account catch-up и typed read API (t-50)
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
