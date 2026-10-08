# Требования: точность исполненных quantities (t-58)
Статус: ГОТОВО К РЕАЛИЗАЦИИ (SPEC-004 PASS; T-58 plan r3 approved)
Ревизия: 4
Дельта r4: live OrderStream validation failure передаётся process-level fatal receiver и останавливает
процесс через существующий StopCancel. T-50 AC-ERR-001 применяется только к GetOrders catch-up.

## Результат и scope

Сохранять точное cumulative filled quantity брокерской заявки на путях Place response, live order
stream, GetOrders, persistence и recovery. Durable placement attempt/outcome record остаётся будущей
T-69; T-58 передаёт validation failure через текущий production caller без зависимости от реализации T-69.
Применение статусов позиции и reconciliation gate остаются у владельцев t-65 и t-50/t-73. Единицы
quantity задаёт t-62. Cumulative fill здесь — факт одной заявки; фактический исполненный объём
позиции и его агрегаты по-прежнему определяются Trades (t-34). T-58 не выводит позиционный объём из
заявок и не определяет размер close request; order-based close sizing исправляется отдельно в T-76.

## Требования

- REQ-001: Валидное присутствующее cumulative quantity сохраняет численное значение без потери дробной
  части во всех охваченных входах, событиях, хранилище и восстановлении.
- REQ-002: Отрицательное, синтаксически некорректное или непредставимое в поддерживаемом numeric domain
  quantity распознаётся как validation failure до записи и
  не выдаётся потребителю как обычное нулевое/усечённое значение.
- REQ-003: Validation failure передаётся вызывающему слою отдельно от отсутствия broker response; этот
  контракт сам по себе не классифицирует attempt как accepted/rejected/unknown и не задаёт retry.
  Ошибка сохраняет тип и контекст до принимающего owner через production adapters/callbacks/wrappers;
  одного лога или ошибки внутреннего decoder недостаточно. Для Place production caller получает typed
  outcome с response-presence и correlation. Отказ не маскируется под transport failure и не попадает
  в обычную retry-ветку. Для live OrderStream production callback передаёт typed failure процессному
  fatal receiver; receiver останавливает процесс через существующий `RobotProcess.StopCancel`, а
  обычное order событие не доставляется. Это fail-closed поведение не добавляет retry/re-arm/gate policy.
  T-58 не создаёт durable attempt/outcome policy; будущая T-69 может подключить существующий Place
  typed seam к своему resolver. GetOrders failure передаётся как ошибка catch-up source по T-50.
- REQ-004: Cumulative quantity трактуется как абсолютное наблюдение по заявке. Более позднее меньшее
  наблюдение не уменьшает уже сохранённый максимум; quantity заявки не складывается повторно с отдельными
  trade facts.
- REQ-005: Materialized order и доступные order read models не возвращают quantity ниже максимального
  валидного cumulative наблюдения этой identity.
- REQ-006: Отсутствующее (`nil`) или пустое `ExecutedQuantity` не создаёт новое числовое наблюдение и не
  изменяет сохранённый максимум. Если предыдущего наблюдения нет, identity остаётся без observed fill;
  явное валидное `0` регистрируется как наблюдение и не может уменьшить предыдущий max.
  Различие отсутствия и нуля сохраняется после materialization, независимого чтения, рестарта и replay;
  числовой default payload/read projection сам по себе не создаёт observation.

## Решения и открытые вопросы

- **DEC-58-001 — ПРИНЯТО пользователем (2026-10-06):** `nil`/empty означает отсутствие нового наблюдения;
  сохраняется прежний максимум. Явный `0` — отдельное валидное наблюдение и не снижает уже известный max.
- Открытых продуктовых решений для этапа 00 нет. Потребители не выводят нулевой fill из отсутствующего
  поля; трактовка статуса заявки без числового наблюдения остаётся у владельцев order/status orchestration.
