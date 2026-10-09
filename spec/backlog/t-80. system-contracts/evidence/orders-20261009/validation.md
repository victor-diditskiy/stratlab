# EV-ORDERS-001 / VAL-DOMAIN-ORDERS

Результат: PASS static для документарного переноса на B
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`. Проверка: исполнителем.

- Исследованы placement/outcomes, typed quantity handoffs, evidence/payload/read и NUMERIC,
  live/replay/normal/catch-up, отдельный recovery, прямой legacy вход и offline recorder.
- Сопоставлены исторические нормы и заменяющие задачи; 9 REQ/9 AC/1 CON, 6 ограничений,
  GAP-ORDERS-001…004 RECORDED. Код/spec происхождение и handoffs — MIG-008.
- Semantic review: `semantic-review.md`; структура/ссылки/исходники: `check_orders.py` и
  `structure-result.json`. Команда: `python3 'spec/backlog/t-80. system-contracts/evidence/orders-20261009/check_orders.py'`.
- 278 входов B сохранены полными текстами в `sources-B.zip`; manifest проверяется против Git B,
  независимо от HEAD основного checkout после переноса по REQ-010a.
- Точный проверенный пакет: `checked.zip` и `checked-manifest.json`. Позднейшие изменения общих
  status/map не делают это evidence свидетельством нового текста: проверенный текст хранится отдельно.

PASS относится к точности описания исследованного B и переносу обязанностей, не к исправлению GAP,
публикации нормы или runtime. Go tests/race/build/БД/network/broker NOT_RUN.
Position transition/audit/cleanup, trade aggregates и account gates ждут своих этапов.
Актуальность на T и полное покрытие микросервиса предстоит проверить в ST-FINAL.
