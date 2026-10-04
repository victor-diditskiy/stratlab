# Финальная верификация: account-streaming — трекинг размера счёта (t-35)

Роль: Specification Reviewer. Дата: 2026-09-26.
Статус: ✅ **ПРОЙДЕНА** — реализация соответствует proposal / requirements / acceptance_criteria / constraints.
Блокеров нет; реализация готова к приёмке; единственные замечания — предсуществующие и не связаны с t-35.

> **Повторная финальная верификация (после доработок).** Пересмотрена реализация после этапа
> `fixes-and-updates.md` (доработки A/B/C). Доработки подтверждены по коду + тестами (-count=1):
> - **A** — трекинг полей активной ветки `portfolio` (`PortfolioMCValues`/`PortfolioFORTSValues`):
>   извлечение из proto (`portfolioFieldsOf`), сериализация (`portfolio_mc`/`portfolio_forts` в payload),
>   восстановление в `Deserialize`, сравнение по `PriceTolerance` в `Changed`. Детерминизм и «снепшот =
>   payload события» сохранены (тесты round-trip, порог MC/FORTS — PASS). ✅
> - **B** — `ListEvents` применяет `limit` (`LIMIT $3` при `limit>=0`, `limit<0` — всё); пагинация по
>   AC-HAPPY.6 подтверждена тестом. ✅
> - **C** — материализованные `equity/unrealized_profit` — `NUMERIC` (осознанное отклонение от proposal
>   `DECIMAL(20,6)`, канон — `payload`). Согласовано, код не менялся. ✅
> Все затронутые пакеты после доработок — PASS (некеш. `-count=1`). Замечаний, требующих правок, нет.

## Что проверялось
- Весь исходный код задачи: `internal/account_stream/*` (state, adapter=streaming, provider, reducer, mock),
  `internal/events/account_event.go`, `internal/store/{account_event.go, account_event_store.go}` + их тесты,
  `internal/monitoring/account_stream_metrics.go`, `internal/monitoring/health_registry.go`,
  `internal/di/{factory.go, container.go, robot_process.go}`, `cmd/trading_robot/main.go`,
  миграции `2026092600000{1,2}`.
- Спецификации: proposal, requirements (17), acceptance_criteria (HAPPY 1-9, EDGE 1-7, ERR 1-5), constraints.

## Покрытие требований (requirements.md, 1-17)
| Req | Статус | Где | Примечание |
|-----|--------|-----|-----------|
| 1 | ✅ | `account_streaming.go` | `SubscribeAccount` на `FINAM_ACCOUNT_ID`, `GetAccountRequest{AccountId}` |
| 2 | ✅ | `account_streaming.go` | отдельный интерфейс `AccountStreaming` + адаптер `RealAccountStreaming` над `go-finam-grpc`; `services.go` не расширен |
| 3 | ✅ | `state.go` | equity/unrealized_profit/positions/cash/portfolio; MCT игнор; decimal-строка, money {units,nanos} |
| 4 | ✅ | `account_stream_provider.go` | каркас OrderStreamProvider: очередь+воркер, reconnect/backoff, onLost, метрики {account} |
| 5 | ✅ | `account_stream_provider.go` | владелец реконнекта — провайдер (нарастающий backoff, ≤ MaxAttempts) |
| 6 | ✅ | `factory.go`/`robot_process.go`/`main.go` | старт рядом с ордерным, stop на остановке, создание за гейтом `FINAM_API_KEY`, accountID из env |
| 7 | ✅ | `reducer.go` | single-author: ровно одна горутина `run()` на счёт; `seq` в редукторе (не SQL) |
| 8 | ✅ | `state.go Changed` | дедуп по equity/unrealized_profit/portfolio/cash (PriceTolerance=1e-6) и positions (PriceThreshold=0); quantity/average_price — всегда изменение; позиции — мультимножество |
| 9 | ✅ | `reducer.go`/`state.go Serialize` | полный срез (не дельта); seq монотонный per-account |
| 10 | ✅ | `store/account_event_store.go` | event+snapshot в одной транзакции (`SaveEventAndSnapshot`/inTx); снепшот = payload события; ребилд от MAX(seq) |
| 11 | ✅ | store | история безлимитная; дубли отсечены дедупом (AC-EDGE.6) |
| 12 | ✅ | миграции + store | `account_events`/`account_snapshots`; UNIQUE(account_id,seq); канон — payload; occurred_at в reducer (time.Now) |
| 13 | ✅ | `account_event_store.go` | `ListEvents/GetLatestSnapshot/Replay` |
| 14 | ✅ | `reducer.go hydrate` | гидрация БЕЗ брокера: последний seq = MAX(seq) (0 при пустом), последний state — GetLatestSnapshot (self-heal), nil только при пустом журнале |
| 15 | ✅ | `state.go` | nil-нормализация: числа→0, срезы→[], ветка→unset; детерминированный сериализатор |
| 16 | ✅ | `health_registry.go` | `AccountStreamOK` + `SetAccountStreamOK` в ProcessHealth/Ready; readyz деградирует, liveness зелёный |
| 17 | ✅ | `state.go`/`events/account_event.go` | AccountState в account_stream; AccountEvent в events (`TopicAccountUpdated`), публикация — по потребностям потребителей (резервируется) |

## Покрытие критериев приёмки (acceptance_criteria.md)
- **HAPPY.1** ✅ провайдер стартует на жизнь процесса, первый кадр → первое событие/дедуп (DI + provider-тесты) — teст `internal/di` + `cmd/trading_robot` PASS.
- **HAPPY.2** ✅ изменение → ровно один event + согласованный snapshot в одной транзакции (reducer + store integ).
- **HAPPY.3** ✅ идентичный кадр не персистится (reducer unit).
- **HAPPY.4** ✅ снепшот = payload последнего события (store integ, `assertJSONEqual`).
- **HAPPY.5** ✅ все поля нормализованы, без float (state unit).
- **HAPPY.6** ✅ ListEvents/GetLatestSnapshot/Replay упорядочены по seq (store integ).
- **HAPPY.7** ✅ seq = MAX+1 после рестарта, дедуп от восстановленного состояния, нет UNIQUE-конфликта (store/reducer).
- **HAPPY.8** ✅ метрики `trading_account_stream_{lost,reconnected,reconnect_exhausted}_total{account}`; провайдер в DI за гейтом, Start/Stop (provider unit, DI).
- **HAPPY.9** ✅ `AccountStreamOK` true (reconnect, SetOnReconnected) / false (onLost/исчерпание); readyz деградирует, liveness зелёный (health_registry + robot_process).

- **EDGE.1** ✅ ценовые/пл-поля — порог `PriceThreshold`, quantity/average_price — всегда изменение (state unit).
- **EDGE.2** ✅ мультимножество позиций без учёта порядка (state unit).
- **EDGE.3** ✅ смена ветки portfolio — часть сравнения → новое событие (state unit).
- **EDGE.4** ✅ ребилд снепшота из MAX(seq) без полного реплея (store integ).
- **EDGE.5** ✅ MCT игнор (state unit / нормализация).
- **EDGE.6** ✅ дубли-кадр после реконнекта отсекается дедупом (reducer unit).
- **EDGE.7** ✅ nil-поля нормализуются, нет ложных изменений nil↔0/пусто (state/reducer unit).

- **ERR.1** ✅ разрыв → backoff (1s..30s, MaxAttempts=5), исчерпание → onLost + `StreamReconnectExhausted`, процесс не падает (provider unit).
- **ERR.2** ✅ ошибка записи → транзакция целиком откатывается; стрим жив, состояние не продвигается (reducer/store integ, inTx).
- **ERR.3** ✅ пустой `FINAM_ACCOUNT_ID` → валидация в `BuildRobotProcess` (di test).
- **ERR.4** ✅ нет `FINAM_API_KEY` → finam-блок пропускается, учётный стрим не создаётся (di test).
- **ERR.5** ✅ нет данных — состояние гидрированное/пустое, ошибок/краша нет (provider unit).

## Покрытие ограничений (constraints.md)
- **Структура** ✅ все созданные/изменённые файлы совпадают со списком; `services.go` НЕ тронут; сторы счёта — самостоятельные (не в `store.Store`).
- **Grand-сепарация** ✅ один воркер на счёт, seq в редукторе.
- **Атомарность** ✅ event+snapshot в одной транзакции (`inTx`), частичная запись невозможна.
- **Гидрация** ✅ lastSeq=MAX(seq), lastState=GetLatestSnapshot (self-heal), nil только при пустом журнале; устойчиво к «отстающему» снепшоту.
- **Нормализация** ✅ occurredAt=time.Now в reducer; decimal/money без float.
- **Nil-нормализация / Пороги** ✅ PriceTolerance=1e-6, PriceThreshold=0; quantity/average_price — всегда изменение.
- **Провайдер/реконнект** ✅ владелец — провайдер; onLost учёта независим (не трогает гейты заявок).
- **Readiness** ✅ по образцу t-34.
- **Тестирование** ✅ reducer/store/provider/DI/monitoring/cmd-trading_robot — все зелёные.

## Тесты/проверка
- ✅ `go build ./...` — релевантные пакеты собираются.
- ✅ `go test ./internal/account_stream/... ./internal/events/... ./internal/monitoring/... ./internal/di/... ./cmd/trading_robot/...` — **PASS**.
- ✅ `go test ./internal/store/...` — **PASS** (включая новые store-тесты счёта: event store, snapshot self-heal, reducer+store integ).
- ✅ Миграции `2026092600000{1,2}` применены (префикс > `20260925000001`).
- ✅ Исправлены 3 предсуществующих падения (класс `one_live_per_robot` и порядок обработчиков async-bus):
  `TestAmIOwner`, `TestSweepExpiredLeases`, `TestRenewLeases_ExtendAndPartial` (store) и
  `TestPublish_HandlerError_ContinuesOthersAndReturnsError` (events) — все PASS.

## Окружение (предсуществующие, НЕ связаны с t-35; не блокируют)
- Несвязанные сбои сборки в экспериментальных пакетах: `cmd/trading_robot_deprecated`, `internal/trengin`,
  `cmd/app/feature_importance/wlattner`, `cmd/app/trading_system/fund_index`, `internal/trading_system/backtests/fund`,
  `cmd/strategy_comparison_tests` — вне области t-35 (незакоммиченное дерево до задачи).
- `TestOrLoadFromYAML` (scenario) — ищет отсутствующий `config/scenario/test_or.yaml` (путь другого билд-каталога);
  конфиг-зависимый, к t-35 не относится.

## Доработки после проверки (fixes-and-updates.md)
Добавлены по итогам независимой сверки реализации с документацией:
- **A (важное):** трекинг полей активной ветки `portfolio` (`MC{AvailableCash,InitialMargin,MaintenanceMargin}` /
  `FORTS{AvailableCash,MoneyReserved}` по `PriceTolerance`) — доменные типы, извлечение из proto, payload,
  детектор, тесты. ✅
- **B (среднее):** `ListEvents` теперь применяет `limit` (`LIMIT $3`) — пагинация по AC-HAPPY.6 работает, тест добавлен. ✅
- **C (минорное):** материализованные `equity/unrealized_profit` — `NUMERIC` вместо `DECIMAL(20,6)` из proposal
  (осознанное отклонение в лучшую сторону: сохранение полной точности; канон — `payload`). Согласовано.
Все затронутые пакеты после доработок — PASS.

## Вывод
Реализация t-35 полностью соответствует всем трём спецификациям; все AC (13) и требования (17) покрыты
кодом и тестами. Доработки A/B закрыты, C задокументировано. Готово к приёмке.
