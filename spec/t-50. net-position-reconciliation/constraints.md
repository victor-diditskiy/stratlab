# Ограничения: единый account catch-up и typed read API (t-50)
Статус: ГОТОВО К ПЛАНИРОВАНИЮ ПО SPEC-005
Ревизия: 4
Входы: requirements.md r5; acceptance_criteria.md r5
Изменение r4: кадр старой подписки полностью fenced и не меняет canonical payload/version, freshness или persisted event/snapshot (SPEC-005-F01).

## CON-001 — Единый владелец координации
Координация и общий retry/deadline budget принадлежат одному process-level account coordinator с изоляцией по account и полной auth/transport/subscription identity. Идентичности поколений и их lifecycle принадлежат t-41. Связанные REQ/AC: REQ-001, REQ-008; AC-HAPPY-001, AC-ERR-003.

## CON-002 — Подтверждение исхода после эффекта
Readiness основывается на подтверждённом результате application boundary каждого обязательного источника; enqueue, успешный RPC и метрики вызова не являются подтверждением. Ошибка/неизвестный исход не преобразуется в success. Связанные REQ/AC: REQ-002, REQ-003, REQ-007; AC-HAPPY-002, AC-ERR-001.

## CON-003 — Единственный канонический путь AccountState
Account frames идут через SubscribeAccount и t-35 reducer. Входное время получения и неизменная auth/transport/subscription identity фиксируются до очередей и передаются с кадром через весь путь; только полная identity текущей подписки может обновить canonical state или freshness. Поздний кадр старой identity является no-op для payload/version, ack и persisted event/snapshot. Typed read получает payload и receive/apply evidence одного кадра из того же канонического источника. Unary GetAccount не используется для catch-up или замены live apply acknowledgement. Связанные REQ/AC: REQ-005, REQ-006, REQ-007; AC-HAPPY-003, AC-HAPPY-004, AC-EDGE-003, AC-EDGE-005, AC-EDGE-006, AC-ERR-002.

## CON-004 — Полнота источника и разделение t-73
Ограниченное окно/лимит GetTrades нельзя считать полным без доказуемой границы покрытия. t-50 не сравнивает broker net с локальной суммой, не владеет watermark и не выставляет `net_position_reconciled`; эти эффекты принадлежат t-73. Связанные REQ/AC: REQ-003, REQ-007; AC-EDGE-001.

## CON-005 — Сохранение существующих авторов фактов
Coordinator маршрутизирует данные в действующие order/fill и trade application paths. Он не вводит параллельную запись позиции/PnL и не меняет правила атрибуции или идемпотентности. Связанные REQ/AC: REQ-004, REQ-009; AC-HAPPY-002, AC-EDGE-002, AC-EDGE-004.

## Совместимость и внешние зависимости

- Затрагиваемые границы: Finam Orders/Account Trade API, account stream/reducer t-35, order/fill consumers, trade recovery и DI процесса.
- Ограниченные/targeted запросы сохраняют собственные семантику полноты и свежести; транспортные retry и auth принадлежат соответствующим владельцам.
- Проверки не используют live broker/robot или рабочую БД. Сравнение broker/local net, watermark и gate оставлены t-73.
