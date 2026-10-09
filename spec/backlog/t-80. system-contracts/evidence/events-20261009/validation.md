# EV-EVENTS-001 — event-delivery на B

VAL-DOMAIN-EVENTS: PASS, авторская статическая проверка документации.
B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Runtime/race/network/broker/DB NOT_RUN.

| Проверяемая обязанность/граница | Основание | Результат |
|---|---|---|
| Routing/no-op/timestamp, REQ/AC-001 | Publish type-check → stamp → router → enqueue; stampIfZero | Совпадает; non-signal no-op раньше closed check, no handler wait не означает lock-free |
| FIFO/ack/independence, REQ/AC-002 | popNext/run + facade onStrategySignal/applyPlaceResult/placeCloseWithRetry | Совпадает в одной queue; business apply/fill не присвоены bus |
| Sequential lifecycle, REQ/AC-003 | Register/Unregister/stopWorker, facade/runner order | Совпадает; concurrent map delete→new Register выделен GAP-002 |
| Error/panic boundary, REQ/AC-004 | safeSignal/run → facade.escalate → engine error channel → runner teardown | Совпадает; callbacks/metrics вне barrier, nil business refusal не считается error |
| Close/drain, REQ/AC-005 | closed/map snapshot/stopWorker(true)/deadline select/cancel | Предпосылки без concurrent teardown отражены; repeat Close не доказательство завершения первого |
| Sync harness, REQ/AC-006 | Git B: futures_simple runBacktest/recorder → InMemoryBus Publish/handlersOf | Обработчики синхронны и упорядочены по регистрации; error не пропускает остальных; offline вход включён |
| Producer/consumer boundary, CON-001 | Inline facade и borrowed pointer queue | Ack владеет handler; no independent async execution.result; post-Publish mutation не обещана безопасной |
| GAP-001/002 interleavings | Lookup→unlock→enqueue против Close; delete registry→wait done против Register | Составлена допустимая последовательность веток, которая опровергает сильный oracle; runtime reproduction NOT_RUN |
| GAP-003/004 | Context/timeout/callback branches; DTO и docs; downstream Executor.seen | Возможные ограничения не становятся обязанностью сохранять дефект; dedup/account гарантия docs не присвоена bus |
| Двунаправленное покрытие | MIG-007: T-22 REQ 1–23, все группы AC/CON; T-21 sync/harness subset; historical fixes M1–M3 | Каждый transport-of-events пункт разобран, business/metrics/offline strategy остатки переданы соседям |

Исходный рабочий rg пропустил harness из-за слишком широкого glob !**/*test*; Git-поиск на самом B восстановил его.
Кандидат и карта исправлены до PASS: InMemoryBus включена шестой обязанностью. Доступный текст
harness сохранён в `sources/cmd/strategy_comparison_tests/futures_simple/main.go`, hash — sources-B.json.
Исторический T-22 PASS не переносится на B; исправления M2 gauge учтены по текущему коду.

Команда структурной проверки:
`python3 'spec/backlog/t-80. system-contracts/evidence/events-20261009/check_events.py'`.
PASS: 27 входов совпали с B/saved source, 6 REQ/6 AC/1 CON, 6 ограничений, 4 GAP, новые ссылки/якоря
и обратные адреса согласованы. Результат — structure-result.json. Эта проверка не запускает Go-код
и не заменяет смысловую таблицу выше. `checked.zip` и `checked-manifest.json` сохраняют точные тексты.

GAP-EVENTS-001…004 RECORDED; перенос/нормативная публикация отсутствуют. B..T, ST-FINAL,
ST-TRANSFER и 06 остаются впереди. Static PASS закрывает подготовку этого домена на B.
