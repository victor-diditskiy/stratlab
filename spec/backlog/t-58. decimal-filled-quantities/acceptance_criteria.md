# Критерии приёмки: точность исполненных quantities (t-58)

Статус: ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ
Ревизия: 4
Требования: requirements.md, ревизия 4
Дельта r4: live OrderStream validation failure поступает в process-level fatal receiver и останавливает
процесс через существующий StopCancel; T-50 catch-up contract остаётся только для GetOrders.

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
Варианты: раннее evidence до materialization; evidence после неё; повторный CreateOrderRef с большим
fill; отдельный fill update. При отказе между записью evidence и payload новый max либо виден согласованно
после commit, либо обе записи сохраняют предыдущее состояние; частичный commit запрещён. Проверка через
независимое соединение и управляемые interleavings обязательна, fake не доказывает SQL atomicity.

## AC-EDGE-002 — отсутствие quantity при первом наблюдении

REQ: REQ-006.

Когда broker order state не содержит `ExecutedQuantity` (`nil` или пустая строка) и для identity ещё не было
наблюдаемого fill, тогда quantity evidence остаётся отсутствующим, а не записывается как явное наблюдение
`0`. При уже известном fill прежнее значение сохраняется. Order status продолжает передаваться отдельно
согласно своему контракту.

Проверка: converter/component плюс store integration: absent → materialization → независимое чтение →
рестарт/recovery → replay → повторное чтение evidence. SQL `observed_filled_quantity` остаётся NULL и
read models сохраняют признак отсутствия. Парный сценарий с явным `0` даёт numeric 0 с presence=true;
после положительного наблюдения absence/0 не снижают max. Проверить Place/live/GetOrders и локальную
recovery-проекцию, исключив превращение default payload 0 в evidence. Статус передаётся отдельно.

## AC-ERR-001 — отрицательное или некорректное значение

REQ: REQ-002, REQ-003.

Когда Place response, live stream или GetOrders содержит отрицательное, синтаксически некорректное
либо непредставимое в numeric domain quantity, соответствующий ingress возвращает явную validation error
и не выдаёт обычное нулевое, усечённое или частично применённое quantity-событие.

Проверка: unit/component отдельно для каждого ingress и production handoff. Для live вызвать настоящий
callback адаптера с fake broker input через production wiring: `RobotProcess` получает typed failure с
account/source и причиной, вызывает существующий `StopCancel`, а обычное quantity-событие не доставляется.
Проверить malformed, negative и out-of-domain quantity; лог без callback и остановки не считается успехом.
Для GetOrders пройти реальный adapter с валидной и невалидной строками: caller получает typed отказ без
обычного успешного/частичного snapshot; он отражается как T-50 catch-up source failure. Эти два ingress
не используют один контракт receiver.

## AC-ERR-002 — validation failure в Place response не скрывает факт ответа

REQ: REQ-003.

Когда Place response получен, но его `ExecutedQuantity` невалиден, production result сохраняет различие
между полученным ответом с ошибкой поля и отсутствующим ответом. Quantity не подменяется нулём. Настоящий
inline caller получает typed failure с request/account/source correlation и response-presence. Он
передаёт отказ по существующему fail-closed пути, не трактует его как подтверждённый отказ брокера и не
повторяет Place. Durable классификация и журналирование attempt остаются будущей интеграцией T-69.

Проверка: fake только на broker input → настоящий Executor → production wrapper/RobotPositionFacade.
Malformed/negative response и отсутствие response с transport error остаются различимыми по typed failure
и response-presence. Строка Reason без typed failure недостаточна. Проверить, что facade не вызывает
PlaceRetry, не применяет обычный `MarkFailed` для definitive rejection и передаёт ошибку вверх по
существующему fail-closed пути. Отсутствие кода T-69 не блокирует это доказательство.

## AC-ERR-003 — границы представимости numeric

REQ: REQ-001, REQ-002, REQ-003.

Для поддерживаемого domain CON-004 проверить предельные допустимые значения и ближайшие значения вне
границ целой и дробной частей, в обычной записи и exponent notation. Допустимые значения сохраняются
точно; положительное синтаксически корректное, но непредставимое значение даёт typed validation failure
до вызова writer. Эквивалентные записи одного числа имеют одинаковый результат проверки. Отказ не
создаёт identity/payload и не изменяет прежний max. Точные fixtures и пределы фиксируются в плане по
поддерживаемым версиям PostgreSQL/decimal; произвольное округление или торговый шаг не являются решением.

Проверка: общий validator и все три ingress, включая handoff по AC-ERR-001/002; store-boundary guard
не позволяет обойти проверку прямым вызовом публичного writer.

## AC-COMP-001 — переход SQL precision

REQ: REQ-001, REQ-005, REQ-006.

На изолированной тестовой схеме с прежними типами применить forward migration: оба fill-столбца хранят
`0.1234567` и допустимые boundary fixtures без изменения значения. Прежние числовые факты, NULL identity
observations, keys и Trade ledger остаются прежними. Отсутствие новых observations не реконструируется
из legacy нулей. Проверить чтение новым runtime и повторное применение fill после миграции.

Проверка: отдельная schema/migration validation на disposable `*_test`, без рабочей/общей тестовой БД;
подготовка среды и запуск требуют разрешений выбранного процесса. Обратная миграция с округлением не
считается совместимым rollback; ограничения отката отражаются в migration documentation.

## Границы критериев

Эти AC проверяют точность cumulative fill отдельной заявки. Они не подтверждают позиционный остаток,
trade aggregation, snapshot gate/re-arm, placement outcome/retry или quantity units; владельцы этих
результатов указаны в requirements и constraints.
