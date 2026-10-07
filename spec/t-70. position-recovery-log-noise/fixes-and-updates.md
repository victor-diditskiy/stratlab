# Исправления t-70

```yaml
cycle_id: COR-001
state: CLOSED
fixes: [FIX-001, FIX-002]
scope: "Отделить WARN-дедупликацию t-70 от старых identity-изменений t-74 и повторно логировать существенное изменение точного fill без изменения торгового поведения."
approval: "2026-10-07: пользователь поручил актуализировать t-70 и устранить конфликты."
```

| FIX-ID | Источник | Результат | Impact | Выполнение / проверка | Статус |
|---|---|---|---|---|---|
| FIX-001 | T70-R3, review 2026-10-07 | Удалить из t-70 recovery diff передачу `GetOrders.ExecID` в canonical `OrderRef`/`RecordEvidence`; сохранить источник ошибки recovery и актуализировать устаревший комментарий `BrokerOrder.ExecID` | NO_CHANGE торговому поведению; соблюсти t-74 source-scoped identity | `book_recovery.go`, `shared.go`; targeted unit validation PASS; SPEC-001; E70-001/E70-002/E70-003; final-verification.md | VERIFIED |
| FIX-002 | T70-R4, review 2026-10-07 | Считать точный нормализованный fill частью состояния WARN; изменение fill при неизменном статусе диагностируется | Только наблюдаемость; статус, held и reconciled gate не меняются | Код и tests обновлены; targeted unit validation PASS; SPEC-001; E70-001/E70-002/E70-003; final-verification.md | VERIFIED |

T70-R2 о периодических напоминаниях остаётся OPEN и вне COR-001: периодические WARN и новая метрика не вводятся без отдельного продуктового решения.

COR-001 закрыт 2026-10-07 по final-verification.md: ГОТОВО К ПРИЁМКЕ.
