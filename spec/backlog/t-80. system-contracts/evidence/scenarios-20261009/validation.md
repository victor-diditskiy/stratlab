# EV-SCENARIOS-001 / VAL-DOMAIN-SCENARIOS

PASS static на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Ручной способ: входы/callers→поставщики→состояние/эффекты→ошибки, сопоставление исторических
REQ/AC/CON и альтернатив; подробности semantic-review.md и MIG-017 в migration-map.
Команда: `python3 "spec/backlog/t-80. system-contracts/evidence/scenarios-20261009/check_scenarios.py"`.
Результат: 81 исходных текстов сверены Git B/zip; 8 REQ/AC,1 CON,8 ограничений,8 GAP.
Проверены links/ID, прямое/обратное покрытие и границы соседей; тексты сохранены в checked.zip.
Runtime/тесты/БД/network NOT_RUN. Это PASS документарной миграции; дефекты не исправлены,
исторические oracle сохранены, кандидат не опубликован, актуальность T предстоит установить.
