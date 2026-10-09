# ST-TRANSPORT — смысловой разбор на B

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Внешняя реализация — `go-finam-grpc v0.8.1`; сохранённые файлы и hashes: [sources-B.md](sources-B.md).
Метод: чтение достижимых исходников, DI, callers и прежних spec. Тесты, runtime, broker, сеть и БД не запускались.

## Область и ответственность

- `internal/finam/client` задаёт интерфейсы gRPC-сервисов и реактивный unary retry только для
  `Unauthenticated`. `brokerretry` отдельно классифицирует и повторяет ограниченные transient unary calls.
- `internal/price/provider/adapter.go` преобразует vendor bars в `store.PriceCandle`; realtime provider
  владеет shared streams по точному symbol key, reconnect state, подписчиками и per-owner потерей потока.
- DI строит один Finam client при непустом `FINAM_API_KEY`, ставит JWT refresh interval в одну минуту,
  и регистрирует price/order/trade stream providers. Runner передаёт один child context движку и владельцу
  price stream; отмена владельца снимает только его ownership. Потеря exhausted price stream вызывает
  `onLost` для владельцев, Runner прекращает собственного робота. Engine `SendPrice` учитывает context
  и `priceDone`; runner teardown сначала ждёт `Unsubscribe`, затем отменяет контекст.
- Order/trade stream adapters и provider lifecycle изучены как upstream/downstream граница. Содержание
  account frames/freshness, order-state/trade attribution, FIFO event application, run restart policy и
  торговые решения принадлежат ST-RECONCILIATION, ST-ORDERS, ST-TRADES, ST-EVENTS и ST-ROBOT-LIFECYCLE.
  Транспортная потеря не означает свежесть счёта, reconciled gate или permission to trade.
- Исторический Export/MOEX путь — MIG-005. MIC/security identity и инструментарий — reference-data;
  transport сохраняет symbol string, проверяет разделитель `@`, извлекает ticker для маршрутизации.

## Поведение, отобранное для кандидата

1. Client construction/auth and secret boundary: runtime client создаётся только в production DI при наличии
   ключа; raw key не является частью transport output. Клиент использует per-RPC token agent, фоновый JWT
   refresh; process DI задаёт интервал 1 минута.
2. Unary authentication retry и transient retry — разные механизмы. `RetryUnauthenticated` делает заданное
   число повторов после `JwtRefresh` и применяется к выбранным unary market-data/order calls. `brokerretry`
   повторяет только перечисленные gRPC transient codes, в пределах attempts/backoff caller-а и пока context
   активен. Ни один механизм автоматически не восстанавливает уже открытый server stream.
3. Price stream identity — точная строка symbol; первый `Run` создаёт stream/timeframe, следующие владельцы
   того же symbol присоединяются. Owner context отменяет только свой ownership; последний owner запускает
   teardown. Shared stream и per-symbol outage isolation подтверждены текущим кодом и поздней T-24 нормой.
4. Внешний vendor BarStream сам делает внутренние reconnect попытки. Локальный price provider начинает свой
   reconnect лишь когда его `barChan` закрыт; конфигурация локального backoff по умолчанию 1–30 секунд,
   максимум 5 попыток. Фактически после создания каждого handle backoff сбрасывается в 1 секунду,
   даже если этот handle закроется без данных: обещанное экспоненциальное нарастание не достигается.
   Получение бара сбрасывает счётчик; исчерпание отключает подписчиков, снимает stream и вызывает метрики/
   `onLost` владельцев.
5. Подписчик получает отдельную очередь capacity 100 и последовательный worker. Dispatch отправляет
   синхронно и по очереди, context подписчика прерывает заполненную очередь/`SendPrice`; доставка одному
   медленному подписчику может остановить чтение и доставку остальным на этом symbol.
6. Production runner выполняет `Run → Subscribe`; teardown делает `Unsubscribe` до cancel движка. Сам
   provider `Stop` отменяет stream/subscriber contexts и ждёт `runReader`, но не ждёт каждую `sq.wg`;
   production runner отдельно ждёт её через `Unsubscribe`.

## Существенные расхождения и ограничения

- Vendor `shouldTerminate` считает `EOF`, `Canceled` и `NotFound` терминальными, после чего `BarStream.run`
  выходит. Этот путь не закрывает `barChannel`; adapter продолжает ждать его закрытия, а realtime provider
  читает открытый канал. Он не начинает reconnect и не вызывает `onLost`. Для зависимости это подтверждённый
  статический путь; реальный ответ Finam и эксплуатационную частоту не утверждаем.
- Vendor `SubscribeBars` error path вызывает `Close()` из `run()`; `Close()` ждёт `done`, который закрывается
  defer при выходе из того же `run()`. Это статический self-wait/deadlock path.
- Vendor `Close()` закрывает `barChannel` без синхронизации с `handleMessage`, который отправляет туда без
  select/cancellation. При параллельной отправке возможна panic `send on closed channel`.
- Realtime provider создаёт и запускает candidate stream до повторной блокировки `p.mu`. При одновременном
  первом `Run` один caller может присоединиться к уже опубликованному stream, оставив свой уже запущенный
  candidate без регистрации и Close. Текущая production последовательность запусков не доказывает
  отсутствие этой конкурентной гонки.
- `dispatchBar` выполняет блокирующую отправку по подписчикам по очереди. T-24 AC-EDGE.17 требует
  определённую политику переполнения и эскалацию, чтобы медленный consumer не маскировал потерю цен;
  в текущем коде blocked dispatch не запускает `onLost`. T-29 drop proposal не считается принятым решением.
- `Run` не проверяет, что timeframe второго owner совпадает с timeframe уже существующего stream. В текущем
  process DI значение timeframe задаётся общей конфигурацией; для прямого вызова provider конфликт молча
  использует уже созданный stream.
- Вендорные streams, local outer reconnects, unary auth refresh и transient RPC retries имеют разные
  владельцы/условия. Единое обещание «любая ошибка брокера переподключается» неверно.

## Источники прежних ожиданий

- T-24 requirements/final artifacts позднее зафиксировали shared stream по symbol, owner refcount, `onLost`
  и per-symbol failure isolation; эти текущие обязанности сопоставляются с transport и его потребителями.
- T-25 requirements в более раннем срезе требовали duplicate `Run` как error. Поздняя T-24 спецификация
  и текущий код используют shared-owner поведение; это изменение ожидания, а не требование вернуть старый
  отказ. T-25 final-verification PASS относится к тогдашнему snapshot и не переносится в T-80 evidence.
- T-24 AC-EDGE.17 прямо требует определить backpressure с drop либо эскалацией `onLost`; текущий блокирующий
  dispatch эту гарантию не выполняет. Сопоставление — GAP-TRANSPORT-002.
- T-29 — proposal о drop policy, T-49 — незавершённый proposal об ownership/reconnect. Ни один не считается
  реализованной или утверждённой нормой. Исходный фрагмент и фактическое поведение сохраняются в GAP,
  без требования сохранять текущий дефект.

## Order, Trade и Account: проверенные границы

`OrderStreamProvider.Start` / `TradeStreamProvider.Start` принадлежат процессу и ключу accountID.
Последовательный повтор обновляет callback; подписка handler идемпотентна по identity подписчика.
Отписка последнего handler не завершает stream. Оба provider имеют очередь 100 на подписчика,
синхронный worker и блокирующий dispatch, отменяемый subscriber context. Содержание/атрибуция
OrderState и TradeEvent остаются обязанностями identity, orders и trades.

RealOrderStreaming/RealTradeStreaming передают callback через две очереди по 100. Vendor `Close`
отменяет только свой дочерний context; adapter слушает переданный родительский context, а evCh
никто не закрывает. Поэтому ни terminal return, ни один вызов handle.Close без отмены родителя
не закрывают convertedCh. Комментарии адаптеров о terminal/Close не соответствуют этой цепочке.
Провайдеры не имеют таймера молчания: reconnect вызывается только при закрытии evChan.

RealAccountStreaming слушает rawCh или родительский ctx.Done и закрывает stateCh при выходе.
Vendor AccountStream.run закрывает done, но не dataChannel; Close тоже не закрывает dataChannel.
Терминальный выход потому не запускает outer reconnect. Все четыре vendor stream вызывают
Close из subscribeAndListen на первоначальной Subscribe-ошибке, а Close ждёт defer того же run.
AccountStream.handleMessage дополнительно имеет безусловный send: заполненный dataChannel при
отменённом adapter блокирует run и Close. У BarStream Close закрывает канал до ожидания sender,
что создаёт отдельный путь panic. Это статические пути, без заявления о частоте на Finam.

Account provider отличается одним consumer и общей очередью 100. dispatch блокируется при заполнении,
несмотря на комментарий «не блокирует runReader». Worker вызывает ApplyAccountFrame, если consumer
поддерживает этот интерфейс; иначе SendAccountState. Ошибка apply логируется без повторной доставки
здесь; durable/freshness последствия проверяет ST-RECONCILIATION. Stop ждёт reader и queueWG.
Price/Order/Trade Stop ждут reader, но не каждую subscriber wg; Unsubscribe и exhausted path их ждут.

В конкурентных первых Start Order/Trade проигравший candidate не закрывается, как и в price Run.
Account Start вызывает Close проигравшего, но не scancel: adapter на родительском sctx остаётся
ожидать открытый rawCh. Singleton map сама по себе не доказывает отсутствие потерянных ресурсов.
Гонки Start/Stop и Release/Run не линеаризованы общим замком; проверка identity перед вызовом Stop
не атомарна со stopSymbol. Строгую гарантию concurrent lifecycle из комментариев не переносим.

## Поколения, unary и соседние обязанности

На B T-41 (`spec/t-41. price-stream-staleness-closing/requirements.md`, revision 4) требует независимого
SPEC-03 для delta; task.md прямо отделяет будущий runtime scope. Managed client/one-attempt streams,
terminal outcome, generation publisher, gap-fill, transport freshness и activation barrier не реализованы
этим legacy transport. Поиск SetAccountGenerationIdentity в internal/cmd нашёл определение в RobotProcess,
но не production caller. Account adapter считывает identity один раз при создании handle, stamps все
его frames и ReceivedAt после чтения rawCh. Это точка подключения T-50, а не генератор поколений и
не время broker Recv до очереди. При отсутствии publisher значение остаётся нулевым.
Fencing reducer/coordinator и readiness находятся в ST-RECONCILIATION; будущий publisher — ST-TRANSPORT.

RetryUnauthenticated используется также в orderPlacer.place и GetOrders. Повтор mutating PlaceOrder
после Unauthenticated не доказывает at-most-once размещение; это передаётся ST-ORDERS с точным
callsite и будущими REQ-INV-003/REQ-REC T-41, а не закрепляется как обязанность повторять запись.
brokerretry.Retry выполняет первый fn даже с уже отменённым ctx; возвращает lastErr после ошибки,
ctx.Err только при прерывании ожидания; при attempts<=0 возвращает zero,nil. Область нормального
контракта — положительный attempts и callback, соблюдающий context. Calls: Engine history/GetTime,
trade recovery GetTrades; IsTransient отдельно используется order recovery. Наличие retry не доказывает
ограничение времени произвольного callback или безопасное повторение side effects.

GetSchedule доступен через AssetService; assetSchedule.Sessions сохраняет type/start/end и возвращает
ошибку RPC. Health sessionizer/cache/включительность границ — robot-lifecycle, решение futures strategy
о торговле — live-strategies. В transport нет доказанной session-aware idle policy. LatestCandlesProvider
делегирует history в adapter: days<=0 — пустой результат; отсутствующий @ — ошибка; ForLastDays берёт
now+15min и from=now-days; ForPreviousPeriod передаёт указанные границы. WarmUp и достаточность истории
проверяет live-strategies; historical Export/MOEX не смешиваются с этим gRPC входом.

DI создаёт client на context.Background. RobotProcess.Close останавливает account/trade/order producers,
но не владеет полным lifecycle raw client/refresher/price provider. Vendor Client.Close закрывает conn,
не context refresher. Полный bounded shutdown не подтверждён; orchestration — ST-ROBOT-LIFECYCLE,
перенос владения client в managed transport остаётся будущей T-41.

## Уточнение исторической доказательности

T-25 final-verification — исторический PASS. T-24 final-verification содержит незакрытые findings,
включая недостаточную MIC-проверку; T-34 final-verification имеет частичный verdict по readiness/metrics.
T-32/T-35 содержат исторические подтверждения provider paths; ни один старый PASS не доказывает
корректность vendor terminal/Subscribe/cancellation на текущем B. Shared-owner поведение подтверждено
кодом, а новые требования T-41 не объявляются завершённой нормой. Backpressure T-24 остаётся сохранённым
прежним oracle, даже если историческая финальная проверка не закрыла всю задачу.

Данный review — авторский статический анализ. Формальная сверка кандидата, карты, GAP и источников
фиксируется отдельно; runtime, race detector, broker, сеть и БД NOT_RUN.
