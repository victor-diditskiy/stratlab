# Контракт targeted placement query относительно t-50

Назначение: связь между нормативным REQ/AC t-69 и контрактом t-50; нормативные документы t-69 приведены к ревизии 2 (2026-10-10) и ожидают независимой SPEC-03 проверки.

## Граница поставки

t-50 реализует account-level bulk Order/Trade catch-up и сообщает его per-source outcome. Он не получает право разрешать конкретную placement attempt по совпадению позиции, account snapshot или bulk order/trade result.

Для приёмки t-50 независимость проверяется contract fake targeted resolver параллельно с process catch-up: fake сохраняет собственные account/attempt identity, критерии coverage/freshness и outcome; bulk result не может заменить его результат. Такой тест принимает только границу t-50 и не является evidence реализации t-69 resolver.

t-69 отдельно реализует адресный resolver durable attempt и проверяет его против реальных query/application boundaries. При последующей межзадачной приёмке должны быть проверены конкурирующие bulk catch-up и targeted attempt query, несовместимые coverage/freshness, пустая bulk выдача, потерянная попытка и late evidence. Resolver остаётся `unknown` при отсутствии доказательства исхода; bulk snapshot не доказывает принятие или отсутствие конкретной attempt.

Нормативный минимальный сценарий этой интеграции описан в `REQ-REC-005`, `AC-REC-005` и `CON-OWN-004`; нормы восстановлены в ревизии 2 нормативных документов t-69 (2026-10-10) по содержанию этого контракта (COR-001) и ожидают независимого SPEC-03 t-69.

## Контракт потребителя t-50

- Bulk outcome t-50 ограничен источниками и boundary, описанными в его REQ/AC; он не несёт attempt-specific proof.
- Targeted query владеет собственной attempt identity и outcome, даже если выполняется одновременно с account catch-up.
- Plan r3 t-50 предусматривает contract fake только для проверки границы и отсутствия подмены результата; это не является evidence t-69 runtime или его safety guarantees.
