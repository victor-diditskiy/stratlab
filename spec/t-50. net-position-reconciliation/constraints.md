# Ограничения: единый account catch-up и typed read API (t-50)
Статус: COR-003 — DELTA REVIEW REQUIRED
Ревизия: 6
Входы: requirements.md r7; acceptance_criteria.md r7
Изменение r6: учтён t-74 order identity contract: OrderID/canonical identity only, ExecID source-scoped; GetOrders snapshot preflight предотвращает частичное применение строки без OrderID.

## CON-001 — Единый владелец координации
Координация и общий retry/deadline budget принадлежат одному process-level account coordinator с изоляцией по account и полной auth/transport/subscription identity. Идентичности поколений и их lifecycle принадлежат t-41. Связанные REQ/AC: REQ-001, REQ-008; AC-HAPPY-001, AC-ERR-003.

## CON-002 — Подтверждение исхода после эффекта
Readiness основывается на подтверждённом результате application boundary каждого обязательного источника; enqueue, успешный RPC и метрики вызова не являются подтверждением. Ошибка/неизвестный исход не преобразуется в success. Связанные REQ/AC: REQ-002, REQ-003, REQ-007; AC-HAPPY-002, AC-ERR-001.

## CON-003 — Единственный канонический путь AccountState
Account frames идут через SubscribeAccount и t-35 reducer. Входное время получения и неизменная auth/transport/subscription identity фиксируются до очередей и передаются с кадром через весь путь; только полная identity текущей подписки может обновить canonical state или freshness. Поздний кадр старой identity является no-op для payload/version, ack и persisted event/snapshot. Typed read получает payload и receive/apply evidence одного кадра из того же канонического источника. Unary GetAccount не используется для catch-up или замены live apply acknowledgement. Связанные REQ/AC: REQ-005, REQ-006, REQ-007; AC-HAPPY-003, AC-HAPPY-004, AC-EDGE-003, AC-EDGE-005, AC-EDGE-006, AC-ERR-002.

## CON-004 — Полнота источника и разделение t-73
Ограниченное окно/лимит GetTrades само по себе не подтверждает и не опровергает полноту: для удерживаемых позиций Trade coverage доказывается сравнением `|Σ Trade.size − filled_quantity| ≤ 0.0001 × filled_quantity` каждой атрибутированной заявки по t-34 (допуск 0,01%). Как недобор, так и избыток за допуск, неизвестные fills/identity остаются incomplete. Это проверяет volume coverage, но не идентичность состава сделок; равный компенсирующий лишний объём нельзя выявить этим критерием. Coverage t-50 ограничен удерживаемыми позициями; полнота исторических closed-позиций и догон их метрик остаются в recovery-контракте t-34/t-38/t-39. t-50 не сравнивает broker net с локальной суммой, не владеет watermark и не выставляет `net_position_reconciled`; эти эффекты принадлежат t-73. Связанные REQ/AC: REQ-003, REQ-007; AC-EDGE-001.

## CON-005 — Сохранение существующих авторов фактов
Coordinator маршрутизирует данные в действующие order/fill и trade application paths, соблюдая identity contract t-74. Он не вводит параллельную запись позиции/PnL или собственные правила атрибуции и идемпотентности. Связанные REQ/AC: REQ-004, REQ-009, REQ-010; AC-HAPPY-002, AC-EDGE-002, AC-EDGE-004, AC-EDGE-007.

## CON-006 — Каноническая order attribution и атомарный preflight snapshot
В order-state и recovery `OrderID`/`OrderIdentityID` остаются канонической идентичностью заявки; `ExecID` ограничен контекстом своей операции/источника и не сопоставляется с Trade или GetOrders across sources. GetOrders catch-up должен проверить все строки до первого применения: любой пустой `OrderID` отклоняет весь snapshot, не допускает частичных side effects и не снимает reconciled gate. Связанные REQ/AC: REQ-002, REQ-004, REQ-010; AC-EDGE-007.

## Совместимость и внешние зависимости

- Затрагиваемые границы: Finam Orders/Account Trade API, account stream/reducer t-35, order/fill consumers, trade recovery и DI процесса.
- Ограниченные/targeted запросы сохраняют собственные семантику полноты и свежести; транспортные retry и auth принадлежат соответствующим владельцам.
- Проверки не используют live broker/robot или рабочую БД. Сравнение broker/local net, watermark и gate оставлены t-73.
