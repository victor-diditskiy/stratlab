# EV-RISK-001 / VAL-DOMAIN-RISK

PASS static на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, проверка исполнителем.
Проверены все production ComputePositionSize callers, implementation/DI, open rejection/decimal
propagation и close bypass; будущие valuation/policy/reservation механизмы отделены.
Кандидат: 3 REQ/AC, 1 CON, 3 ограничения, GAP-RISK-001/002 RECORDED.
MIG-012 содержит двунаправленную карту, semantic-review.md — смысловое основание.

Команда `python3 'spec/backlog/t-80. system-contracts/evidence/risk-20261009/check_risk.py'`:
66 текстов source archive/manifest совпали с Git B; structure/IDs/links — PASS, result.json
записан как structure-result.json. Checked.zip/checked-manifest.json сохраняют проверенный пакет.
Runtime tests/build/race/БД/network NOT_RUN. PASS документации не подтверждает реализованный
active risk/admission. Нормы не опубликованы; актуальность на T и handoffs ещё проверяются.
