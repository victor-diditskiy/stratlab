# Итоговый смысловой разбор — EV-FINAL-REVIEW-001

## Сверка B → кандидат → T

B..T включает a862ecd (карта/методика), 3720b4b (входы процесса), c13fd5e (CHANGELOG).
Все 24 пути сохранены в process-B-T.zip/B-T.patch. Runtime/config/dependencies и старые spec
побайтно те же Git blobs. Нет merge в этом диапазоне и нет REMOVED. Документы процесса на T
введены самой T-80, их методика сохранена в текущих кандидатах. Потребители ранней поставки:
AGENTS/CLAUDE/memory → howto → full/short; full 00–07, прямой review и skill-builder → maintenance.
Они направляют к одной карте, сохраняют task-local fallback и независимость 03; новых gates нет.
Все 18 r01 отсутствуют в T: коллизий опубликованных адресов/ID нет.

Указатели docs/skills добавлены отдельно от их исходного текста: pointer-before.zip хранит
пересечения с WIP, pointer-map.json — точные владельцы. Тело документа сохраняется буквально.
В интеграционную дельту включается только указатель поверх текста T, а не соседний WIP.
Нормативный приоритет включается только вместе со всем пакетом: до этого прежние владельцы
действуют. После передачи нормативная часть описания адресуется через REQ/AC/CON контрактов;
остальной текст — справка/runbook или ещё не перенесённая обязанность. Будущие задачи не отменены.
Исходные spec, правильные runtime-оракулы и runbooks не редактировались.

## Замыкание междоменных передач

| Передача | Проверенный результат потребителя и граница |
|---|---|
| Account/typed identity → transport/placement/trades | MIG-002 IDENTITY-REQ-003…010; MIG-006 TRANSPORT-REQ-006; MIG-008 ORDERS-REQ-001/006; MIG-009 TRADES-REQ-001/002. Legacy fallback ограничен режимом; stream snapshot не становится durable identity. |
| Unary/stream retry → startup/recovery | TRANSPORT-REQ-002/005 → LIFECYCLE-REQ-005…008, POSITIONS-REQ-006, TRADES-REQ-007; bounded retry не at-most-once и не гарантия полноты upstream. |
| Bus ack/FIFO → executor/book/shutdown | EVENTS-REQ-001…005 → ORDERS-REQ-002/004, POSITIONS-REQ-003/004, LIFECYCLE-REQ-007; FIFO одного worker не SQL transaction и не сквозной shutdown barrier. |
| Trade facts → close sizing/position convergence | TRADES-REQ-004…008 → POSITIONS-REQ-005…007; order status, trade facts и account net не взаимозаменяемы. |
| Account reducer/catch-up → process/risk/readiness | RECON-REQ-005…007 → LIFECYCLE-REQ-001/008, RISK-REQ-001…003, OBS-REQ-003; freshness seam не доказывает отсутствующий publisher/динамическую проверку всех process flags. |
| Security/calendar → engines/offline/reports | REFERENCE-REQ-001…004 → STRATEGIES-REQ-001/005/006, OFFLINE-REQ-004/008, REPORTS-REQ-003/007. Nullable step/expiry и sessions не подменены общим календарём. |
| History/cache/SMA → стратегия/исследование | MARKET-REQ-001…005 и ANALYTICS-REQ-001…004 → STRATEGIES-REQ-001…004, OFFLINE-REQ-007…011, SCENARIOS-REQ-005/008. WarmUp bounds/clone/harness limitations сохранены. |
| Dividend data → offline/UI/report dispersion | ANALYTICS-REQ-005…008 → OFFLINE-REQ-010, REPORTS-REQ-013, INTERFACES-REQ-008; формат источника и отсутствие Profit не скрыты. |
| Execution/deals → canonical report → API/UI | OFFLINE-REQ-002…005 → REPORTS-REQ-001…012 → INTERFACES-REQ-002/004…006. Partial delete не выдаётся за report publication transaction; null и zero различаются. |
| Scenario config/clone → отдельный execution | SCENARIOS-REQ-001…005 → OFFLINE-REQ-001/006/011; shallow Clone/Div nil и fail-fast T-67 ограничивают исторические T-15 ожидания. |
| Shared saver → CLI/TUI | MIG-018 INTERFACES-REQ-007…009; callers обоих SaveToFile исследованы. Исправлена ранняя пометка MIG-001 об отсутствии callers. |
| Metrics/health → operator | OBS-REQ-001…007; gauges/labels, static flags и readiness/liveness не усиливают гарантий торговых owners. Дополнение T-34/T-35 — obs-supplement.md. |

Все переданные обязанности получили результат у соседей; ранние записи checkpoints на B
остаются историей, а не открытым остатком. Нового самостоятельного common-домена нет: DI/store/types
обслуживают перечисленные семантические обязанности. Внешние SLA, полнота данных брокера/рынка,
фактическое развёртывание и runtime-прохождение извлечённых AC не заявляются.

## Исправления итогового оформления

CON-007 и VAL-STAGE-TRANSFER приведены к уже согласованному REQ-010a, без нового поведения.
Общее worktree-правило удалено из full/short согласно прямому ограничению пользователя.
Уточнены CON-ссылки четырёх поздних кандидатов; снимки прежних проверок сохранены.
OBS validation ID приведён к плановому VAL-DOMAIN-OBSERVABILITY отдельной EV-OBS-002.
Общий список MIG и GAP больше не сообщает, что завершённые домены ещё не исследованы.

## Границы проверки

Авторский static review, Git-деревья, адреса/снимки и документарные модели. Runtime/БД/HTTP/live
NOT_RUN. GAP остаются RECORDED, не являются findings дефектов самой миграции и не закрываются ею.

Финальная структурная проверка обнаружила старый порядок CON-REFERENCE/CON-MARKET.
До публикации ID нормализованы в REFERENCE-CON-001 и MARKET-CON-001; старые HTML anchors
сохранены для ссылок historical evidence. Смысл и номер пункта не менялись.
