# EV-POSITIONS-001 / VAL-DOMAIN-POSITIONS

Результат: PASS static для документарной миграции на B
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Проверка исполнителем.

- Проверены подготовка signal, result/pending ownership, committed transitions/audit,
  broker status apply, light/heavy recovery, completeness tokens, lock/transaction/lifecycle boundaries.
- Кандидат: 8 REQ/8 AC/2 CON, 7 ограничений, 3 GAP RECORDED. MIG-011 содержит прямую
  и обратную карту; semantic-review.md сохраняет начальные вопросы и итог их разбора.
- В source inventory 326 файлов, включая production runner wiring. Команда
  `python3 'spec/backlog/t-80. system-contracts/evidence/positions-20261009/check_positions.py'`
  сверила hashes и тексты archive с Git B, ID/ссылки и карту — PASS (structure-result.json).
- Существующие test bodies использованы как исторические oracle, а не как новый runtime PASS.
  Test-only UUID comparison T-65 отделён от production raw-O predicate; найденное отличие сохранено.
- Проверенные тексты доступны в checked.zip/checked-manifest.json; источники — sources-B.zip.

PASS означает документированное фактическое поведение B с явными расхождениями. Нормы не
опубликованы; runtime Go tests/build/race, БД, network/broker NOT_RUN. Coherence defects
не исправлялись. Полный target B..T и downstream handoffs ещё проверяются в ST-FINAL.
