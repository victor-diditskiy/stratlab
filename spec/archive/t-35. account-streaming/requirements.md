# Требования: account-streaming — трекинг размера счёта через SubscribeAccount (t-35)

## Резюме задачи
Отслеживать размер счёта в реальном времени через gRPC server-streaming
`AccountsService/SubscribeAccount`, реализуя персистентность по принципу event sourcing
в PostgreSQL: подписка на счёт, сохранение **только изменённых** срезов в append-only журнал
`account_events`, расчёт актуального снепшота `account_snapshots` после каждого сохранённого
события. Провайдер и reducer строятся по уже существующей модели стримов робота
(`OrderStreamProvider`), без сторонних event-store зависимостей.

## Уточнения
- [Q] Какой объём входит в задачу t-35 (границы реализации)?
  [A] Полный сквозной: провайдер + reducer + store (events/snapshots) + читающие методы
  репозитория + врезка в жизненный цикл робота (DI, `FINAM_ACCOUNT_ID`, Start/Stop, метрики).
- [Q] Политика хранения account_events (история изменения капитала)?
  [A] Безлимитная история (чистый event sourcing, без удаления).
- [Q] С чего начинаем состояние счёта при старте процесса?
  [A] Ждать первый тик стрима (без предварительного GetAccount-seed).
- [Q] Чем читаются данные (list events / snapshot / replay)?
  [A] Только репозиторий (ListEvents/GetLatestSnapshot/Replay); внешних HTTP-точек в задаче нет.

## Финальные требования

### Транспорт и контракт
1. Использовать серверный стрим `AccountsService.SubscribeAccount` на счёт `FINAM_ACCOUNT_ID`;
   запрос — `GetAccountRequest{AccountId}`, ответ — `GetAccountResponse` (полный срез счёта).
2. Стрим по счёту получать через **отдельный интерфейс `AccountStreaming`** (по образцу
   `OrderStreaming`), НЕ расширяя унарный `AccountService`. Адаптер `RealAccountStreaming`
   строится поверх вендорского `finam.Client.NewAccountStream*` (go-finam-grpc).
3. Отслеживаемые поля среза: `equity`, `unrealized_profit`, `positions` (повторяемое),
   `cash` (повторяемое), `portfolio` (oneof: MC / FORTS; активная ветка фиксируется, ветка
   MCT (US-портфель) игнорируется — она пустая и не трекается).
   Денежные значения — без float: `decimal` как строка, `money` через `Units + Nanos`.

### Провайдер и реконнект
4. Провайдер счёта строить по модели `OrderStreamProvider`: один стрим на счёт на жизнь процесса,
   подписка через очередь/воркера, reconnect/backoff, `onLost` (процессный колбэк), метрики
   `StreamLost/StreamReconnected/StreamReconnectExhausted` (атрибуция по account).
5. Реконнектом владеет **провайдер** (решение (а), как у цен/заявок): слой провайдера = страховка
   и метрики поверх авто-реконнекта вендора go-finam-grpc (он сам переподключает транзиентные
   разрывы и не закрывает канал данных). Принятое допущение (известное ограничение): на
   транзиентных разрывах возможен «пропуск» кадров между соединениями; для трекинга приемлемо —
   следующий кадр содержит полный срез и восстанавливает состояние.
6. Стрим стартует в жизненном цикле процесса рядом с ордерным (`robot_process.go`), останавливается
   при остановке процесса (`cmd/trading_robot/main.go`); создание — в finam-блоке DI
   (`factory.go`, гейт `FINAM_API_KEY`), accountID — из `FINAM_ACCOUNT_ID`.

### Reducer и запись (event sourcing)
7. Reducer — единственный владелец «текущего состояния» счёта, **ровно одна горутина на счёт**
   (безопасная генерация `seq`, без гонок на `lastState`). При старте гидрирует состояние из БД
   (см. треб. 14).
8. Сохранять событие `account_events` **только когда срез изменился** относительно последнего
   сохранённого состояния (по `equity`, `unrealized_profit`, мультимножеству `positions`,
   мультимножеству `cash`, активной ветке `portfolio`). Идентичные кадры не персистим.
   Для `positions`: изменение `quantity`/`average_price` — **всегда изменение** (персистим
   безусловно); расхождение по пл/маржа-полям (`unrealized_pnl`, а также `maintenance_margin`/`daily_pnl`)
   сравнивать с порогом `PriceThreshold` (настраиваемым, дефолт `0` —
   точное сравнение; ненулевой выставляется настройкой против price-jitter). `current_price` позиции
   в детекторе **не учитывается** (котировочный шум без экономического сигнала; экономический срез
   выражен в top-level `equity`/`unrealized_profit`) — изменение только `current_price` не персистится,
   что гасит price-jitter на флэте/неподерживаемых позициях. Для `equity`/
   `unrealized_profit`/`portfolio`/`cash` — общий эпсилон `PriceTolerance` (дефолт `1e-6`). Оба параметра
   `shopspring.Decimal`, дефолты зафиксированы здесь и в constraints.
9. Событие хранит **полный срез** счёта (не дельту); `seq` — монотонный per-account, генерится
   в reducer (брокер seq не даёт).
10. После каждого сохранённого события **синхронно, в той же транзакции** пересчитывать снепшот
    `account_snapshots` (снепшот = payload последнего события; поле `seq` — чекпоинт). Полный
    реплей не требуется; при потере снепшота — ребилд от последнего события счёта (`MAX(seq)`).
11. История событий — **безлимитная** (без ретенции/удаления). Дубли-кадры (переотправка стрима)
    отсекаются сравнением состояния.

### Хранилище
12. Создать таблицы: `account_events` (id, account_id, seq, occurred_at, payload JSONB, created_at;
    UNIQUE(account_id, seq)) и `account_snapshots` (account_id PK, seq/чекпоинт, event_id FK,
    equity, unrealized_profit, payload JSONB, calculated_at). Канон всех данных — `payload`;
    материализованные колонки `equity`/`unrealized_profit` — только в снепшоте.
    `occurred_at` — время приёма кадра (ставится в reducer при получении, `time.Now()`; в
    `GetAccountResponse` времени конкретного среза нет).

### Чтение (репозиторий)
13. Репозиторий даёт методы (без HTTP): `ListEvents(ctx, accountID, afterSeq, limit)`,
    `GetLatestSnapshot(ctx, accountID)`, `Replay(ctx, accountID, fromSeq)`.
14. При старте редуктор **гидрирует** in-memory состояние и `seq` из БД — **без вызовов к брокеру** —
    чтобы продолжить монотонность `seq` и корректную дедупликацию «от последнего сохранённого» при
    безлимитной истории. Источник `lastSeq` — всегда `MAX(seq)` из `account_events` (0 при пустом журнале);
    `lastState` — через `GetLatestSnapshot` (self-heal: при потере снепшота ребилд от `MAX(seq)`, см. треб. 10
    и AC-EDGE.4); `nil` только при действительно пустом журнале (событий нет). Затем ждём первый кадр стрима
    (GetAccount-seed не делаем). Взятие `MAX(seq)` как источника `lastSeq` устойчиво к «отстающему» снепшоту
    (`snapshot.seq < MAX(seq)`); гидрация через `GetLatestSnapshot` исключает дубль-событие на первом кадре
    после рестарта в lost-snapshot-кейсе (AC-EDGE.6).
15. **Nil-нормализация:** все отслеживаемые поля — указатели (`*decimal.Decimal`, `*money.Money`,
    `[]*Position`) и брокер может оставить их пустыми. Перед сравнением и сериализацией каждый nil
    приводится к детерминированному значению: числовые decimal/money — к нулевому `0` (по валюте),
    nil-срезы `positions`/`cash` — к пустому `[]`, отсутствующая ветка `portfolio` — к фиксированному
    состоянию «нет ветки». Это гарантирует однозначность детектора и «снепшот = payload события».
16. **Readiness по образцу t-34** (`TradeStreamOK`): добавить в `ProcessHealth` флаг `AccountStreamOK`
    и `SetAccountStreamOK`, выставляемый на успешный reconnect (true) и onLost/исчерпание (false), чтобы
    потеря потока счёта (источника истины для риск-аллокации) деградировала `/readyz`; liveness остаётся
    зелёным.
17. **Локация типов:** `AccountState` — доменный тип в `internal/account_stream/state.go` (канал
    адаптер/провайдер/reducer); `AccountEvent` — bus-тип в `internal/events` (реализует `Event.Topic()`,
    образец `PositionEvent`), публикуется reducer'ом на in-memory шину **опционально** (для
    риск-аллокации/мониторинга). Если потребители шины на этом этапе не требуются — публикация выносится
    в backlog, но тип остаётся в `internal/events`.

## Область изменений
- Домены этого сервиса: finam-grpc-client (AccountStreaming/RealAccountStreaming),
  order-management (образец провайдера/реконнекта — не изменяется), store (новые таблицы/репо),
  monitoring (AccountStreamMetrics), di (wiring), trading_robot (старт/стоп стрима).
- Создать (nov): `internal/account_stream/` (провайдер, адаптер, reducer), сущности и репозитории
  счёта в `internal/store/`, метрики в `internal/monitoring/`, миграции в `migrations/`.
- Изменить: `internal/di/factory.go`, `internal/di/robot_process.go`, `internal/di/container.go`,
  `cmd/trading_robot/main.go`. (`internal/finam/client/services.go` — НЕ меняем: интерфейс `AccountStreaming`
  живёт в `internal/account_stream/` по образцу `OrderStreaming`, см. constraints.)
- Не трогать: предметки `finam_positions`/`position_events` (независимый счёт-лог по account_id),
  ценовые/ордерные провайдеры и их метрики.
- Зависимости от других сервисов: только внешние `FinamWeb/finam-trade-api` и
  `Ruvad39/go-finam-grpc` (для информации, не реализовывать).
