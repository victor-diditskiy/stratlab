# Checkpoint phase-2

Статус: COMPLETE / APPROVED на основании разрешения полного плана.

Task-2.1/2.2 завершены как pure calculations. Evidence `T67-P2-001` и snapshot
в `status.md` подтверждают числовые, temporal, nullable и ordering сценарии.

Канонический календарь не использует fallback по датам выхода. Дневной ряд включает
первый день; недопустимый предыдущий equity делает риск-метрики недоступными целиком.
Денежная/относительная просадки независимы, календарная annualization отличается
от 252 для Sharpe/Sortino. Bars и медиана сохраняют дроби, break-even прерывает серии.

Новые calculators выделены отдельно от legacy helpers. Переход production writers
на них выполняется в phase-3 вместе с nullable GeneralReportData/store mapping;
это сохраняет границу включения нового persisted контракта. Сквозные AC остаются PENDING.
