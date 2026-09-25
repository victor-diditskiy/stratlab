# Верификация: Серия багов атрибуции стрима заявок и сверки закрытия (t-42)
Статус: ГОТОВО К РЕАЛИЗАЦИИ
Проблем: 0 блокеров, 1 важная, 4 минорных
Итог: ВСЕ замечания (1 важная + 4 минорных) устранены правками в
`requirements.md` / `acceptance_criteria.md` / `constraints.md`. REVIEW CLEAN.

## Проблемы (все РЕШЕНЫ)

### РЕШЕНО — ВАЖНАЯ: Трассируемость GetOrders-пути к dual-key-матчу
Где: requirements.md треб. 3 / constraints.md (GetOrders-путь) / AC-HAPPY.1
Проблема: GetOrders-путь должен нести оба id, но путь потребления и факт прохождения через тот же
dual-key-матч не были завязаны; DTO `BrokerOrder` имел только `ID` (без `ExecID`), поэтому контракт
«оба id» на restore-пути не дал бы эффекта без расширения DTO.
Решение (внесено):
- `requirements.md` треб. 3 и `constraints.md` зафиксировали: GetOrders-путь
  (`ReconcileFromOrders` → `brokerOrderToEvent`) гонит события через тот же `ApplyOrderState`/
  fallback-матч, что и live; расширить DTO `BrokerOrder` полем `ExecID`, заполнять в адаптере
  GetOrders, `brokerOrderToEvent` кладёт `OrderID=bo.ID`, `ExecID=bo.ExecID`.
- Факт кода подтверждён: `ReconcileFromOrders` (order_apply.go:29) → `brokerOrderToEvent`
  (order_apply.go:114) → `ApplyOrderState`; DTO `BrokerOrder` — shared.go:70-77 (только `ID`).

### РЕШЕНО — МИНОР: AC-ERR.2 без явного пункта в требованиях
Где: acceptance_criteria.md AC-ERR.2 / requirements.md
Проблема: эскалация ошибки write-through была только в AC, в требованиях явного пункта не было.
Решение (внесено): `requirements.md` треб. 4 дополнено: сбой write-through возвращается ошибкой
(не подавляется) — фасад эскалирует (AC-ERR.2).

### РЕШЕНО — МИНОР: источник джиттера не конкретизирован
Где: requirements.md треб. 12 / AC-HAPPY.7 / constraints.md
Проблема: «пер-роботный джиттер» не задан детерминированно.
Решение (внесено): `requirements.md` треб. 12 и `constraints.md` — смещение детерминированное от
стабильного признака робота (напр. hash/индекс `robotID`), НЕ от `time.Now()` (стабильный тест).

### РЕШЕНО — МИНОР: стилистика формулировки AC-HAPPY.7
Где: acceptance_criteria.md AC-HAPPY.7
Проблема: «11 роботов не бьют в одной границе» — смешанный стиль.
Решение (внесено): переформулировано — «роботы не стартуют сверку синхронно на одной временной
границе».

### РЕШЕНО — МИНОР: предпосылка существования positions.GetPositionByID
Где: constraints.md (баг №3) / proposal.md §2
Проблема: существование `GetPositionByID` не было подтверждено.
Решение: предпосылка ПОДТВЕРЖДЕНА по коду — `GetPositionByID(ctx, id)` присутствует в интерфейсе
`positionStore` (shared.go:38) и реализован в `PositionStore` (position_store.go:115). Ограничение
остаётся в силе без изменений; отдельного метода добавлять не требуется.

## Чеклист

### Полнота
✓ каждый AC имеет стратегию теста (unit/integration/e2e) — по строке «Тест:» у каждого AC-HAPPY/EDGE/ERR
✓ все ERR описаны — AC-ERR.1 (сбой чтения позиции), AC-ERR.2 (сбой write-through), AC-ERR.3 (идемпотентность)
✓ EDGE явны — AC-EDGE.1 (оба ключа пусты), AC-EDGE.2 (историческая запись без exec_id), AC-EDGE.3 (чужой робот),
  AC-EDGE.4 (только filled изменился), AC-EDGE.5 (повтор без изменений)
✓ трассировка req→AC полная: req 1–6→HAPPY.1–4/EDGE.1–2/ERR.3; req 7–9→HAPPY.5–6/EDGE.3/ERR.1;
  req 10–12→EDGE.4–5/HAPPY.7
✓ AC-ERR.2 теперь привязан к явному пункту треб. 4 (правка внесена)

### Согласованность
✓ requirements ↔ AC: противоречий нет
✓ AC ↔ constraints: маппинг AC-X.Y в constraints сходится (AC-HAPPY.1/2/3/4/5/6/7, AC-EDGE.1–5, AC-ERR.1/3)
✓ constraints ↔ skills: отсутствуют дубли паттернов; дельта к code-style/skeleton/store корректна
✓ proposal ↔ requirements: решение багов №2/№3/№4 перенесено согласованно; баг №1 корректно вынесен в t-43

### Реализуемость
✓ ограничения конкретны (пути файлов, поведения)
✓ нет циклических зависимостей между изменяемыми пакетами (events — лист типов; position→store+events; runner→position)
✓ нет выхода за пределы микросервиса (внешние зависимости только Finam API «для информации»)
✓ предпосылка `positions.GetPositionByID` подтверждена (shared.go:38, position_store.go:115)
✓ GetOrders-путь завязан на единый `ApplyOrderState`/dual-key-матч; расширение DTO `BrokerOrder.ExecID`
  учтено в requirements/constraints/области изменений

### Тестируемость
✓ каждый AC → хотя бы один тест, условия успеха/провала однозначны
✓ error-path (AC-ERR.*) и edge (AC-EDGE.*) тестируемы через моки/spy-logger/БД
✓ джиттер старта детерминирован (по стабильному признаку робота) — тест стабилен
