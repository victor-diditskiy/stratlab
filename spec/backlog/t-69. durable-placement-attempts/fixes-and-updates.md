# Fixes and updates: t-69. durable-placement-attempts

## Коррекционный цикл r1→r2 (2026-10-10) — OPEN

Повод: документация унаследована из объединённой постановки t-58, честно помечена «ТРЕБУЕТ РЕВИЗИИ», но не
была приведена к модели доменных контрактов ([карта `spec/contracts/README.md`](../../contracts/README.md),
кандидаты r01). По правилу skill'а: изменился нормативный смысл REQ/AC/CON → ревизия повышена, изменённая
часть назначена на независимую проверку (SPEC-03); изменения только ссылок/владельцев повторяют лишь
затронутые проверки с сохранением границ актуальности прежнего evidence.

### Перечень изменений (requirements / acceptance_criteria / constraints → ревизия 2)

1. Дубли доменных контрактов заменены ссылками (нормативный смысл сохранён как attempt-boundary):
   REQ-INV-003 → ORDERS-REQ-003/ORDERS-REQ-005 + boundary; REQ-DATA-005/006 → ORDERS-REQ-003/005,
   ORDERS-AC-003/005 + boundary; REQ-ERR-005 и producer-часть AC-ERR-004 → ORDERS-AC-003/REQ-004 + boundary;
   REQ-INV-004 → IDENTITY-REQ-010/AC-010 + attempt/recovery boundary (resolver/recovery по сохранённому
   account).
2. Конфликт владельца sizing разрешён: формула `max(open_filled − confirmed_close_filled, 0)` удалена из
   REQ-FUNC-008/AC-HAPPY-004. Размер close-заявки рассчитывает T-76 по Trade facts (trade-accounting);
   t-69 сохраняет переданное quantity как есть; при нуле/отсутствии размера — запрет mutating RPC и route
   в unknown/resolution. Пересчёт размера — вне scope t-69.
3. Владельцы action-gate разделены («одна обязанность — один domain_id»): persisted gate до доказанного
   outcome — дельта t-69 (order-management); проекция held/blocked-состояния в позицию — position-lifecycle
   (POSITIONS-CON-001/002). t-65 (r3) — зависимость-потребитель, не совладелец.
4. Attempt-дельта закреплена за order-management; ClientOrderId uniqueness — смежная дельта identity.
   Дельты привязаны к domain_id (order-management, identity, observability, position-lifecycle,
   robot-lifecycle) в requirements §3 и constraints §1.
5. Нормы COR-001 восстановлены в ревизии 2 по описанию [integration-contract-t50.md](integration-contract-t50.md):
   REQ-REC-005, AC-REC-005, CON-OWN-004 (изоляция targeted resolution от bulk catch-up t-50). Прежней
   нормативной редакции этих норм не существовало (task.md/integration-contract ссылались на отсутствовавшие
   ID); content восстановим — выбран вариант восстановления, а не пометка blocker.
6. Pinned-ревизии зависимостей актуализированы: t-63 r3 → identity r01 (кандидат, не опубликован,
   переходное правило методики); t-41 r2 → t-41 requirements r4 (независимый stage-03 не закрыт — VER-002);
   t-65 r1 → t-65 requirements r3 (delta verification PENDING). Constraints §1 перепривязан с skills на
   доменные контракты spec/contracts/*.
7. VER-findings исторического verification распределены адресно (constraints §22, proposal): VER-001 —
   blocker для REQ-SEC-003/CON-SEC-001, владелец не назначен; VER-003 — планирование t-69 (этап 02);
   VER-004 — EXT evidence research (EXT-69-001/002); VER-006 — вне t-58/t-69, владелец не назначен.
8. Трассировка §20 requirements синхронизирована: SCR-58-005 producer-path finding перенесён в t-58 review
   (покрыт ORDERS-REQ-003/005), в t-69 — attempt-boundary покрытие; EVD-006 (int64/silent zero) помечен
   историческим — T-58 реализована.

### Части, требующие независимой проверки

- Пункт 2 (sizing): нормативное изменение — удаление формулы из t-69 и закрепление расчёта за T-76
  (trade-accounting) должно быть подтверждено независимым reviewer'ом против proposal и границы
  trade-accounting.
- Пункт 5 (COR-001): REQ-REC-005/AC-REC-005/CON-OWN-004 восстановлены по описанию контракта, а не перенесены
  из прежней редакции — при SPEC-03 обязательна проверка полноты и точности восстановления.

### Статус

Цикл OPEN: ревизия 2 записана, независимая SPEC-03 проверка изменённой части не выполнена; после её
прохождения статус и evidence синхронизируются в task.md/verification.
