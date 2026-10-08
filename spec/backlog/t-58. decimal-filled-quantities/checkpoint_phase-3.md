# Checkpoint phase-3 — broker ingress, recovery и production handoff

Статус: COMPLETE

Task `task-3.1` и phase validations `VAL-ROUNDTRIP`/`VAL-RACE` завершены; evidence и команды записаны в
[status.md](status.md). SPEC-004 остаётся основанием актуальной correction delta.

Place, live OrderStream и GetOrders сохраняют точный optional decimal и typed validation failure по своим
receiver-контрактам. Live failure останавливает process через существующий `StopCancel`; invalid Place
не попадает в обычную retry ветку. Independent SQL read и recovery projection сохраняют fractional fill.

Этап 05 завершён. Итоговая проверка 06 ещё должна зафиксировать полный `go vet` finding в неизменённом
`internal/store/report.go`; этот baseline blocker находится вне T-58 scope.
