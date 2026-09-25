# Критерии приёмки: независимый position manager — risk, opening, restore, стрим (T-32)

Формат: КОГДА / ТОГДА / ДОЛЖЕН. Тесты — unit в пакете `internal/trading_robot/{position,risk_management}` и
`internal/store` на существующих фейках (`fakePositions`/`fakeLocalOrders`/`fakeOrders`/`fakeExecutor`), если не
указано иное; интеграция — реальная БД за `TEST_DATABASE_URL` (фейки только для orderPlacer/брокера).

Нумерация: домейн-префикс. `open`/`closed` (fill-подтверждаемые) пишет только OrderStreamHandler (single-author, ADR);
воркер — команды и rejection-переходы (`failed`, `RevertClosing`).

---

## Раздел 1 — RiskManager

### AC-HAPPY-RISK.1 дефолтный сайз
КОГДА `FixedAllocationRisk.ComputePositionSize(req)` вызван с валидным `SizeRequest`
ТОГДА риск-слой возвращает захардкоженный сайз
ДОЛЖЕН быть возвращён `Size` (дефолт `1`), без обращения в сеть.
Тест: unit

### AC-HAPPY-RISK.2 сайз проставляется в открывающий request
КОГДА в `onOpenSignal` у робота нет held/pending/pendingPos (гейты пройдены), создан draft
ТОГДА до построения `ExecutionRequest` вызывается `risk.ComputePositionSize`
ДОЛЖЕН `req.Size` == возвращённому сайзу; `StrategySignal.Size` не используется.
Тест: unit

### AC-EDGE-RISK.1 отказ при size≤0 + cleanup
КОГДА `ComputePositionSize` вернул `size == 0` (или отрицательный — инвариант-ошибка)
ТОГДА открытие детерминированно отклоняется (reject, не критическая эскалация)
ДОЛЖЕН in-memory pending снят, позиция переведена `opening→failed` (`MarkFailed`), заявка НЕ размещена, символ
разблокирован для повторной попытки.
Тест: unit

### AC-ERR-RISK.1 сбой ComputePositionSize → отказ + cleanup
КОГДА `ComputePositionSize` возвращает ошибку
ТОГДА это бизнес-отказ, а не сбой слоя данных
ДОЛЖЕН pending снят, `opening→failed`, заявка НЕ размещена; НЕ выполняется критическая эскалация робота.
Тест: unit

### AC-EDGE-RISK.2 StrategySignal.Size удалён
КОГДА `events.StrategySignal` больше не имеет поля `Size`
ТОГДА стратегии (`filtered_trend_v1`/research) и их тесты не ссылаются на `Size`
ДОЛЖЕН проект собирается; `ExecutionRequest.Size` остаётся и заполняется ядром (риск-слоем).
Тест: build + unit

### AC-EDGE-RISK.3 размер закрытия НЕ пересчитывается риск-менеджером
КОГДА в `onCloseSignal` формируется закрывающий `ExecutionRequest`
ТОГДА `ComputePositionSize` для close не вызывается
ДОЛЖЕН `req.Size` == фактическому fill открывающей заявки (объём из канона по `PositionID`), не пересчитан.
Тест: unit

### AC-EDGE-RISK.4 NewPositionBook с risk — все вызовы обновлены
КОГДА сигнатура `NewPositionBook` дополнена полем `risk RiskManager`
ТОГДА обновлены все ~14 вызовов (DI + тесты/бенчи/хелперы)
ДОЛЖЕН проект собирается и существующие тесты проходят.
Тест: build

---

## Раздел 2 — персистентный транзиент `opening`

### AC-HAPPY-OPEN.1 MarkOpening до размещения
КОГДА открытие проходит гейты (`in_flight`/`duplicate_open`/`open_pending` → ok) и создан `draft`
ТОГДА до размещения открывающей заявки вызывается `MarkOpening(ctx, draft.ID)`
ДОЛЖЕН позиция в БД становится `opening` (проставлен `open_order_id`), затем размещается заявка.
Тест: unit + integration

### AC-HAPPY-OPEN.2 принято → остаётся opening, pending снят
КОГДА `applyOpenResult` получает `ExecutionResult{Success:true}` (заявка принята, fill может быть partial/0)
ТОГДА `open` не ставится, БД остаётся `opening`
ДОЛЖЕН in-memory pending снят (символ разблокирован от `in_flight`), в каноне позиция held как `opening`;
финальный `open` поставит стрим/сходимость.
Тест: unit

### AC-HAPPY-OPEN.3 opening→open при settled fill>0
КОГДА OrderStreamHandler видит завершённое исполнение открывающей с fill>0 (FILLED / PARTIALLY_FILLED с
завершившимся остатком)
ТОГДА применяется открытие
ДОЛЖЕН `opening→open`; объём позиции = фактический fill (может быть частичным); позиция становится held-`open`
и закрываема.
Тест: unit

### AC-HAPPY-OPEN.4 отказ размещения → opening→failed
КОГДА `applyOpenResult` получает `ExecutionResult{Success:false}` (заявка не ушла брокеру)
ТОГДА применяется откат
ДОЛЖЕН `opening→failed` (`MarkFailed`), pending снят, `open` не ставится (без «реверта» — сделки нет).
Тест: unit

### AC-HAPPY-OPEN.5 закрытие принято → остаётся closing, pending снят
КОГДА `applyCloseResult` получает `ExecutionResult{Success:true}` (закрытие принято, fill может быть partial/0)
ТОГДА `closed` НЕ ставится (fill-подтверждение не в зоне воркера, single-author)
ДОЛЖЕН позиция остаётся `closing` (в каноне held), in-memory pending снят (символ разблокирован от `in_flight`);
`closing→closed` выполнит OrderStreamHandler только при полном fill закрытия. (Зеркало AC-HAPPY-OPEN.2.)
Тест: unit

### AC-EDGE-OPEN.1 MarkOpening идемпотентен / недопустимый from
КОГДА `MarkOpening` вызван повторно для already-`opening`
ТОГДА переход идемпотентен (no-op)
ДОЛЖЕН не падать, аудит не дублирует; для не-`draft`/не-`opening` исходного статуса —
`ErrPositionInvalidTransition`.
Тест: unit

### AC-EDGE-OPEN.2 расширенные fromStatuses
КОГДА `MarkOpen`/`MarkFailed` вызываются из расширенных исходных статусов
ТОГДА валидируются: `MarkOpen` из `draft|opening`; `MarkFailed` из `draft|opening|open`
ДОЛЖЕН переход разрешён ровно из этих статусов; из прочих — `ErrPositionInvalidTransition`.
Тест: unit

### AC-EDGE-OPEN.3 ClosePosition из opening запрещён
КОГДА пытаются закрыть позицию в статусе `opening` через `ClosePosition`
ТОГДА `opening` отсутствует в fromStatuses
ДОЛЖЕН `ErrPositionInvalidTransition`; переход `opening→closing` не вводится.
Тест: unit

### AC-EDGE-OPEN.4 held-гейт по opening
КОГДА позиция символа в статусе `opening` (живая, в каноне)
ТОГДА `heldOfLocked` возвращает её как held
ДОЛЖЕН повторный открывающий сигнал отклоняется `duplicate_open`, `GetPosition` возвращает `opening`.
Тест: unit

### AC-EDGE-OPEN.5 открытие блокируется восстановленной opening
КОГДА по символу есть восстановленная `opening`-позиция (в `pendingPos`)
ТОГДА открытие по этому символу блокируется
ДОЛЖЕН сигнал open отклоняется `open_pending`; `GetPosition` возвращает восстановленную позицию.
Тест: unit

### AC-EDGE-OPEN.6 закрытие по opening → no_position
КОГДА приходит сигнал закрытия, а позиция ещё `opening` (принято-не-подтверждено)
ТОГДА закрытие по `opening` недопустимо (штатно — по `open`, `openOfLocked`)
ДОЛЖЕН сигнал закрытия отклоняется `no_position` (без падения и без перехода статуса, **без чтения размера
закрытия из канона** — `openOfLocked`/`Status==Open` отсекает `opening` до обращения к объёму); следующее
закрытие по
`open`-снапшоту закрывает. Тест дополнительно проверяет, что чтение объёма по `opening` не происходило (напр.
spy на канон — `closeSizeOfLocked` не вызван).
Тест: unit

### AC-ERR-OPEN.1 сбой MarkOpening → критическая, не размещать
КОГДА `MarkOpening` возвращает ошибку персиста
ТОГДА открытие не размещается
ДОЛЖЕН персист-откат выполняется по **фактическому состоянию**: если `MarkOpening` не записался, БД осталась
`draft` — откат `MarkFailed` из `draft` (разрешён из `draft|opening|open`); pending-correlation снимается только
при успешном персисте отката (ср. AC-ERR-OPEN.3); критическая ошибка наверх (эскалация воркером), заявка НЕ
размещена.
Тест: unit

### AC-ERR-OPEN.2 single-author: воркер на пишет fill-open/closed
КОГДА воркер применяет `ExecutionResult{Success:true}` (открытие/закрытие)
ТОГДА воркер НЕ вызывает `MarkOpen`/`ClosePosition` (fill-подтверждение не в его зоне)
ДОЛЖЕН воркер пишет только команды/отказ (`MarkOpening`/`MarkFailed`/`RevertClosing`); `open`/`closed` пишет
только OrderStreamHandler.
Тест: unit

### AC-ERR-OPEN.3 сбой персиста при применении результата
КОГДА apply-переход (MarkFailed/сохранение в каноне) возвращает ошибку персиста
ТОГДА результат не молчит
ДОЛЖЕН error наверх (эскалация воркером), pending не снимается до успешного персиста.
Тест: unit

---

## Раздел 3 — восстановление не при развёртывании + гейт reconciled

### AC-HAPPY-RESTORE.1 лёгкая загрузка на старте без GetOrders
КОГДА `Runner.Start` запускает робота
ТОГДА выполняется лёгкая неблокирующая загрузка held (open|closing|opening) + draft по символу из БД
ДОЛЖЕН на пути старта нет вызовов `GetOrders`; старт не блокируется брокером.
Тест: integration

### AC-HAPPY-RESTORE.2 пустой активный инвентарь → сведён сразу
КОГДА по символу нет held (open/closing/opening) и нет draft/pendingPos (только closed/failed не в счёт)
ТОГДА сверять нечего (инвариант «non-terminal заявка ⇒ draft-строка»)
ДОЛЖЕН символ считается reconciled сразу; новое открытие (в т.ч. повторное после закрытия) НЕ ждёт событие
стрима.
Тест: unit

### AC-EDGE-RESTORE.1 held-символ → гейт закрыт до сходимости
КОГДА по символу есть held-позиция (open/closing/opening)
ТОГДА гейт reconciled закрыт
ДОЛЖЕН сигналы принимаются, но заявки по символу НЕ размещаются до первого события стрима ИЛИ первой успешной
fallback-сверки `GetOrders`.
Тест: unit

### AC-EDGE-RESTORE.2 рестарт процесса → гейт заново закрыт
КОГДА произошёл рестарт процесса (in-memory потерян, позиции перечитаны из БД)
ТОГДА флаг reconciled сброшен
ДОЛЖЕН гейт закрыт до первой сходимости по символу (даже если позиция была подтверждена ранее); торговля по
неподтверждённому состоянию исключена.
Тест: unit

### AC-EDGE-RESTORE.3 рестарт робота → гейт остаётся открытым
КОГДА рестартует только робот (сегмент переживает, канон/флаг сохраняются), стрим жив
ТОГДА гейт НЕ пере-вооружается
ДОЛЖЕН символ остаётся reconciled; при потере стрима (`onLost`) гейт снова закрывается (req 21.a).
Тест: unit

### AC-HAPPY-RESTORE.4 восстановление opening: FILLED → open
КОГДА восстановление находит `opening`-позицию с открывающим ордером FILLED
ТОГДА открытие подтверждено
ДОЛЖЕН `opening→open`, объём = полный fill открывающего ордера (из `filled`/статуса), канон обновлён.
Тест: unit

### AC-HAPPY-RESTORE.5 восстановление opening: ACTIVE → остаётся opening
КОГДА восстановление находит `opening`-позицию с активным открывающим ордером (NEW / PARTIALLY_FILLED-в-процессе)
ТОГДА ордер в процессе
ДОЛЖЕН `restorePending → restoreOpening`: позиция остаётся `opening`, held-блокировка сохраняется, повторного
размещения нет.
Тест: unit

### AC-HAPPY-RESTORE.6 восстановление settled-partial → open с частичным fill
КОГДА восстановление находит `opening`-позицию с открывающим ордером PARTIALLY_FILLED в завершённом состоянии
(settled-partial: остаток CANCELED/EXPIRED)
ТОГДА позиция реально частично открыта
ДОЛЖЕН `opening→open` с объёмом = фактический fill (не «застревает» в `opening`), позиция held-`open` и закрываема.
Тест: unit

### AC-EDGE-RESTORE.7 восстановление opening: terminal неисполненная / нет → failed
КОГДА восстановление находит `opening`-позицию без подтверждающего открывающего (терминальная неисполненная с
0 fill ИЛИ нет вовсе)
ТОГДА это рассинхрон/phantom
ДОЛЖЕН `opening→failed` + `RestorePositions` возвращает ошибку (эскалация, AC-ERR.2). Контраст: `open` — keep,
`closing` — `closing→failed` + ошибка.
Тест: unit

### AC-EDGE-RESTORE.8 выборка GetHeldPositionsByRobot
КОГДА восстановление выбирает позиции робота
ТОГДА используется `GetHeldPositionsByRobot` (переименованный `GetClosingOrOpenPositionsByRobot`)
ДОЛЖЕН возвращает `open|closing|opening`; старый метод переименован и все вызовы/тесты обновлены.
Тест: build + integration

### AC-EDGE-RESTORE.9 гейт reconciled блокирует И open, И close
КОГДА по символу есть held-позиция (open/closing/opening) и символ ещё не сведён, и приходит открывающий ИЛИ
закрывающий сигнал
ТОГДА гейт reconciled — единый общий guard перед **обоими** путями размещения (не только open)
ДОЛЖЕН и `onOpenSignal`, и `onCloseSignal` режектят `not_reconciled` (частные гейты `duplicate_open`/`no_position`
— после); заявка не размещена, статус не меняется. Флаг — per-(robotID,symbol), собственный в `bookSegment`
своего робота: роботы по одному символу не «делят» гейт, сходимость (по метке стрима) снимает его только у
конкретного робота.
Тест: unit

---

## Раздел 4 — реальный стрим заявок счёта

### AC-HAPPY-STREAM.1 стрим заявок живёт на уровне процесса (потребитель — position manager)
КОГДА процесс стартует (потребитель заявок — `PositionBook`, а не робот)
ТОГДА `OrderStreamProvider` держит ОДИН поток на счёт на жизнь процесса
ДОЛЖЕН стрим создаётся один раз (`Start`, идемпотентно, без owner/refcount по роботам) и гасится `Stop()`
при остановке процесса; одиночный поток на счёт, `IsRunning` корректно отражает состояние.
Тест: unit

### AC-HAPPY-STREAM.2 reconnect/backoff ≤ MaxAttempts
КОГДА стрим разрывается и требуется reconnect
ТОГДА провайдер переподключается с backoff
ДОЛЖЕН число попыток не превышает `MaxAttempts`; при исчерпании — единый process-wide `onLost`
(ре-арм гейтов reconciled всех роботов счёта + GetOrders-сверка; эскалация process-wide, метрика
`ReconnectExhausted`).
Тест: unit

### AC-HAPPY-STREAM.3 атрибуция по метке
КОГДА событие стрима несёт заявку/позицию с меткой `comment = robotID:positionID:side`
ТОГДА `OrderStreamHandler` определяет `(robotID, positionID, side)`
ДОЛЖЕН событие маршрутизируется в сегмент нужного робота и применяется к нужной позиции.
Тест: unit

### AC-EDGE-STREAM.1 неизвестная/чужой/непарсящаяся метка → ignore
КОГДА метка отсутствует/не парсится/указывает на чужого робота/неизвестную позицию
ТОГДА событие не применять
ДОЛЖЕН log + ignore (без ошибки, без создания позиции, без влияния на других).
Тест: unit

### AC-HAPPY-STREAM.4 монотонное применение статуса
КОГДА OrderStreamHandler применяет событие заявки (FILLED/active/terminal) к позиции
ТОГДА переход идемпотентный/монотонный
ДОЛЖЕН `opening→open` при settled fill>0, `opening→failed` при terminal-0-fill, `closing→closed` при полном
fill закрытия; stale ignored (регресс недопустим).
Тест: unit

### AC-HAPPY-STREAM.5 closing→closed только при полном fill закрытия
КОГДА закрывающая заявка исполнена на весь объём остатка
ТОГДА закрытие подтверждено
ДОЛЖЕН `closing→closed` (`ClosePosition`), позиция удалена из канона; частичное закрытие не закрывает (см.
AC-EDGE-STREAM.3).
Тест: unit

### AC-EDGE-STREAM.2 частичное закрытие → остаток в open, вновь закрываем
КОГДА закрывающая заявка исполнилась частично
ТОГДА позиция НЕ закрыта
ДОЛЖЕН остаётся `open` с обновлённым остатком = `filled`(открывающей) − Σ`filled`(закрывающих); остаток
восстанавливается из заявок (колонка `filled`) при рестарте; повторное закрытие на остаток закрывает.
Тест: unit

### AC-EDGE-STREAM.3 отказ закрытия → RevertClosing
КОГДА закрывающая заявка отклонена/исполнена без сделок
ТОГДА закрытие не подтверждено
ДОЛЖЕН `closing→open` (`RevertClosing`), `close_order_id` очищен, позиция остаётся held-`open` (точка для
повторного закрытия).
Тест: unit

### AC-HAPPY-STREAM.6 реплей/снапшот при подключении
КОГДА при (пере)подключении брокер присылает текущие/старые (в т.ч. вчерашние) заявки как реплей
ТОГДА реплей — факты брокера (источник истины)
ДОЛЖЕН применяется тем же идемпотентным/монотонным путём, что и live; уже-в-целевом → no-op; вторая позиция НЕ
создаётся; реплей по символу снимает гейт reconciled (первая сходимость).
Тест: unit

### AC-HAPPY-STREAM.7 классификация по статусу, дата не участвует
КОГДА в реплее/live приходит заявка любой давности (вплоть до вчерашней)
ТОГДА классификация только по фактическому статусу заявки
ДОЛЖЕН FILLED подтверждает `open` без регресса; активная → `opening` held; терминальная неисполненная →
phantom-open/`opening→failed`; заявки нет вовсе → доверие персист-состоянию (`open` keep). Прежняя эвристика
«старше дня» отменена.
Тест: unit

### AC-HAPPY-STREAM.8 fallback GetOrders
КОГДА стрим недоступен/потерян
ТОГДА запускается/продолжается периодическая сверка `GetOrders`
ДОЛЖЕН восстанавливает события, пропущенные между реконнектами (та же идемпотентная логика).
Тест: unit

### AC-ERR-STREAM.1 onLost → process-wide эскалация
КОГДА стрим потерян без возможности восстановления
ТОГДА вызывается единый process-wide `onLost`
ДОЛЖЕН ре-арм гейтов reconciled всех роботов счёта + GetOrders-сверка (размещение по несведённым символам
блокируется до повторной сходимости); потеря стрима (account-wide) не гасит стрим по числу роботов — его жизнь
определяется процессом.
Тест: unit

### AC-HAPPY-STREAM.9 метрики стрима
КОГДА стрим заявок подключается/поднимается/теряется
ТОГДА обновляются счётчики по образцу `PriceStreamMetrics`
ДОЛЖЕН `StreamLost/Reconnected/ReconnectExhausted` атрибутированы accountID (потребитель — PositionBook,
потеря стрима account-wide, а не per-робот).
Тест: unit

---

## Сквозные решения

### AC-EDGE-CLOSE.1 размер закрытия = filled открывающей (канон)
КОГДА формируется закрывающий `ExecutionRequest` (live или по восстановленной позиции)
ТОГДА размер берётся из фактического fill открывающей заявки (canon/`filled`), НЕ пересчитывается риском и НЕ
берётся из `ExecutionResult.FilledQuantity` (на `Place` он 0)
ДОЛЖЕН `req.Size` == реальному исполненному объёму открытия с учётом partially-filled; чтение объёма — единый
метод из канона (`closeSizeOfLocked(positionID)`, `filled_quantity` открывающей), вызываемый только для позиции,
подтверждённой `open` (`openOfLocked`), live и restore — один источник.
Тест: unit

### AC-EDGE-CLOSE.2 окно opening не closeable
КОГДА сигнал закрытия приходит, пока позиция `opening`
ТОГДА закрытие по `opening` не вводится
ДОЛЖЕН сигнал закрытия отклоняется `no_position` (без создания `opening→closing`, без `ClosePosition` из `opening`);
порядок проверок однозначен — закрытие по `opening` отсекается **ДО** чтения размера закрытия из канона (`filled_quantity`
читается только для закрытия по подтверждённой `open`, см. AC-EDGE-CLOSE.1).
Тест: unit

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/trading-position — книга позиций, сегменты, pending, apply-переходы, восстановление
- domain/trading-executor — контракт `ExecutionResult` (Success ≠ fill), `FilledQuantity=0` на `Place`
- domain/trading-strategy — гейт close по `Status==Open`, `GetPosition` возвращает held/opening
- domain/async-bus — per-робот очередь/воркер, OrderStreamProvider по образцу RealtimePriceCandleProvider
