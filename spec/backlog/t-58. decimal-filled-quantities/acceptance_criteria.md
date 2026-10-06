# Критерии приёмки: точность исполненных quantities (t-58)

Статус: ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ
Ревизия: 1
Требования: requirements.md, ревизия 1

## AC-HAPPY-001 — точное decimal значение во всех order ingress и read paths

REQ: REQ-001, REQ-005.

Когда Place response, live OrderStream или GetOrders содержит валидное `0.5`, `1.25` или `0.1234567`, и
значение проходит через событие, сохранение и восстановление, тогда каждый order-level потребитель
возвращает то же числовое значение без усечения/округления. Пример с семью знаками после запятой проверяет
представление/хранение, не назначая quantity units или торговый шаг. Прямое чтение materialized order и
recovery/read model не ниже max observation canonical identity.

Проверка: component/integration с fake broker и изолированным store; уровень нужен, чтобы покрыть реальные
границы адаптер → DTO → persistence → read/recovery без live broker и рабочей БД.

## AC-EDGE-001 — монотонный абсолютный cumulative fill

REQ: REQ-004, REQ-005, REQ-006.

Когда по одной canonical order identity сначала наблюдается `4.25`, затем более поздние Place/recovery
значения `2.0` и `3.0`, отсутствующее (`nil`/empty) значение, явный `0`, replay или перестановка событий,
тогда сохранённое значение не становится меньше `4.25`. Новое валидное значение `4.5` повышает его до
`4.5`. Отсутствие нового наблюдения не эквивалентно событию с `0` и не очищает предыдущее значение.
При новой identity отсутствие оставляет observed fill отсутствующим, а явный `0` фиксирует нулевое
observation. Cumulative order fill не складывается повторно с Trade facts позиции.

Проверка: component/integration с конкурентными/переставленными ingress и рестартным recovery; требуется
проверить max semantics одновременно в identity evidence, materialized order и read paths.

## AC-EDGE-002 — отсутствие quantity при первом наблюдении

REQ: REQ-006.

Когда broker order state не содержит `ExecutedQuantity` (`nil` или пустая строка) и для identity ещё не было
наблюдаемого fill, тогда quantity evidence остаётся отсутствующим, а не записывается как явное наблюдение
`0`. При уже известном fill прежнее значение сохраняется. Order status продолжает передаваться отдельно
согласно своему контракту.

Проверка: unit/component на конвертере и его consumer DTO; проверка отделяет поле quantity от status.

## AC-ERR-001 — отрицательное или некорректное значение

REQ: REQ-002, REQ-003.

Когда Place response, live stream или GetOrders содержит отрицательное либо синтаксически некорректное
quantity, соответствующий ingress возвращает явную validation error и не выдаёт обычное нулевое,
усечённое или частично применённое quantity-событие.

Проверка: unit/component отдельно для каждого ingress adapter/converter с malformed и negative input;
snapshot gate/atomicity остаётся проверкой владельца catch-up/reconciliation, а не этого AC.

## AC-ERR-002 — validation failure в Place response не скрывает факт ответа

REQ: REQ-003.

Когда Place response получен, но его `ExecutedQuantity` невалиден, результат сохраняет различие между
полученным ответом с ошибкой поля и отсутствующим ответом. Quantity не подменяется нулём. Слой T-69
получает typed validation outcome и самостоятельно классифицирует broker effect/retry согласно своему
контракту.

Проверка: component с fake placer для ответа с malformed fill и отдельного transport error; проверяется
только факт/ошибка producer boundary, не политика attempt или повторного RPC.

## Границы критериев

Эти AC проверяют точность cumulative fill отдельной заявки. Они не подтверждают позиционный остаток,
trade aggregation, snapshot gate/re-arm, placement outcome/retry или quantity units; владельцы этих
результатов указаны в requirements и constraints.
