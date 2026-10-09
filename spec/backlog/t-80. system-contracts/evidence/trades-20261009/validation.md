# EV-TRADES-001 / VAL-DOMAIN-TRADES

Результат: PASS static для документарного переноса на B
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Проверка исполнителем, без независимого reviewer verdict.

- Исследованы live/GetTrades входы, account/owner attribution, canonical/legacy replay,
  insert/retry/locks, агрегаты/VWAP/NULL, два recalc triggers, mismatch, coverage и close size.
- Сверены T-34 финальные требования, все группы AC и существенные CON с поздними fixes/checkpoints,
  scoped T-65, decimal scope T-58, исходный close sizing T-32. T-53 proposal отделён от реализации;
  T-35/T-39 account/monitoring и их история переданы соседям. Полная карта — MIG-009.
- Кандидат: 9 REQ/9 AC/1 CON, 10 ограничений, GAP-TRADES-001…005 RECORDED. Смысловой проход
  и существенные исправления draft зафиксированы в semantic-review.md; исходный draft — review-before.zip.
- Структурная проверка: `python3 'spec/backlog/t-80. system-contracts/evidence/trades-20261009/check_trades.py'`.
  183 сохранённых входа совпали с manifest и Git B; ID/ссылки/обратная карта/индекс согласованы.
  Результат — structure-result.json. Структура не подменяет авторскую смысловую проверку.
- Точные проверенные тексты — checked.zip и checked-manifest.json. Входы B — sources-B.zip/json.
  Проверка не зависит от HEAD основного checkout. Исторический draft-integrity.json относится
  к прежним 176 входам и прежнему draft; текущая проверка — structure-result.json.

PASS означает точность описания исследованного B, не устранение дефектов и не runtime PASS.
Тесты, сборка, race, БД, сеть и broker NOT_RUN. Контракт не опубликован. Политика общей readiness,
generation/admission/net convergence, lifecycle/last-day и metrics требуют своих этапов;
актуальность всех выводов на T проверяется в ST-FINAL.
