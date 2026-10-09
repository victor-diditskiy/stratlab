# EV-INTERFACES-001 / VAL-DOMAIN-INTERFACES

PASS static на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Ручной способ: входы/callers→поставщики→состояние/эффекты→ошибки, сопоставление исторических
REQ/AC/CON и альтернатив; подробности semantic-review.md и MIG-018 в migration-map.
Команда: `python3 "spec/backlog/t-80. system-contracts/evidence/interfaces-20261009/check_interfaces.py"`.
Результат: 206 исходных текстов сверены Git B/zip; 9 REQ/AC,1 CON,9 ограничений,9 GAP.
Проверены links/ID, прямое/обратное покрытие и границы соседей; тексты сохранены в checked.zip.
Runtime/тесты/БД/network NOT_RUN. Это PASS документарной миграции; дефекты не исправлены,
исторические oracle сохранены, кандидат не опубликован, актуальность T предстоит установить.
