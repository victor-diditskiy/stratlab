# ST-LIVE-STRATEGIES — смысловая проверка B

MIG-014 / task-15.1 / проверка исполнителем.
Source snapshot `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
98 входов сохранено в sources-B.zip/sources-B.json; before.zip — до изменений общих документов.
Кандидат содержит 7 REQ/AC, 1 CON, 8 ограничений; GAP-001…008 записаны. Runtime, БД и broker не запускались.

## Прочитанные цепочки

- Полностью engine.go, strategy.go/price_history.go/startup_retry.go, universal_classic.go,
  brokerretry.go, helper/time.go, indicators/sma.go; FuturesSimpleConfig/Validate из ts_config.go.
- Managed runner_wiring создаёт свежую strategy/engine каждый run, config JSON→Validate;
  единственная зарегистрированная стратегия FuturesUniversalClassic. Production guards не
  переносятся на самостоятельный constructor API без проверки callers.
- Engine.New требует positions fatalHandlerSetter, привязывает facade fatal → escalate.
  Security по TradeCode: ровно одна запись, без broker retry. History M1 [hostNow-48h,hostNow],
  затем GetTime, затем WarmUp один раз при nonnil history/nonzero brokerTime. WarmUp error — Warn.
- History и GetTime имеют по 6 total calls, delays 300/600/1200/2400/4800ms (cap8s не достигается
  на пяти паузах); RPC не получает собственного deadline из Retry. Поэтому комментарий ~15–20s
  не абсолютный budget. Context cancel учитывается, gRPC transient = Unavailable/DeadlineExceeded/
  Canceled/ResourceExhausted. Retry helper общий с recovery, семантика уже разобрана соседями.
- Engine history map ключ RFC3339; уже присутствующая свеча пропускается целиком до expiry/решения.
  Первая новая live свеча записывается в prevPrice, но НЕ history; последующие timestamps добавляют
  саму текущую свечу. Отдельный handledMinute хранит только последнюю минуту, не monotonic watermark.
  First minute replay после промежуточной минуты может пройти, если первой свечи нет в map.
- cachedCandle = candle timestamp < startup brokerTime, не скользящий freshness gate.
  GetPosition перед каждым допущенным решением. HandleCandle ctx.Canceled/DeadlineExceeded
  трактуется как штатный выход даже без проверки e.runCtx.Err; остальные ошибки дают threshold5,
  успех сбрасывает счётчик. Fatal callback выставляет escalated, отправляет unbuffered error;
  main loop проверяет escalated только после очередного HandleCandle.
- SendPrice: nil guard, atomic closed check, select ctx.Done/priceDone/send. Close priceDone
  раньше prices НЕ исключает выбор send в уже закрытый канал после precheck: ready receive
  не имеет приоритета. Комментарий/docs о полной защите неверны; возможный GAP по docs/engine.
- Escalate/sendBizStop используют один Once; побеждает первый вызов, приоритета crash нет.
  Close errChan конкурирует с внешним callback; связать с event-delivery limits, не дублировать
  другой owner. Run многократно на одном engine не поддержан reset механизмом, managed runner свежий.

## Strategy/WarmUp

- WarmUp: nil/empty → no-op; day последнего slice candle UTC.Truncate24h должен совпасть с broker
  now day. Фильтрует только этот UTC day, сохраняет входной порядок, security по первому ticker.
  Окна по helper.Hour/Minute (timezone свечи), SMA до индекса окна, до 5 предыдущих свечей.
  Обе nonnil SMA → (end-start)/start. Нет numeric zero guard и очистки старых окон при другом
  дне/неполной истории; managed объект свежий, same-input повтор идемпотентен.
- При окне с index0 CalculateSMA возвращает nil, но logger fields разыменовывают SMA немедленно:
  panic вместо безопасного partial WarmUp. То же в HandleCandle на недостаточной history.
  Engine recover делает crash; WarmUp returned-error nonfatal здесь не помогает.
- Live state: windows рассчитываются на len(history)-1 (не всегда индекс latest, первая свеча
  отсутствует в истории). Нет очистки при смене дня. Open: exact minute, koef nonnil, position nil;
  cached skip; >=LongThreshold → BUY, <=ShortThreshold → SELL, BUY приоритет при overlap;
  last-day skip; Publish успех очищает SMA, но НЕ koef.
- Close: только status open, opposite side BUY/SELL, PositionID из snapshot; штатный и early
  close skip cached, success очищает koef. Early проверяет расписание на следующий календарный
  день timezone candle, любые non-CLOSED sessions с overlap; nil response даёт no sessions.
- Force: open на last-day при minute>=900, cached игнорируется, one-shot forceCloseSent
  выставляется по успешному Publish, не по fill/rejection. Если CloseDealTime>=900 совпал с
  last-day, normal close не возвращается из HandleCandle: затем force branch может опубликовать
  второй close с новым RequestID по тому же snapshot. Book guards не превращают это в один сигнал.
- Engine expiry: UTC day equality, nil position→BizStop, closing после Hour>=15→BizStop,
  open остаётся для strategy force. Hour не переводится в MSK, требует входного location.
  Missing LastDayOfAppeal fail-open, но отсутствие/ambiguity security на startup error.
- Constructor проверяет securities nil, НЕ assets nil (хотя комментарий говорит mandatory).
  FuturesSimpleConfig.Validate только InstrumentType и positive StartCapital; время/threshold/
  finite math не проверяет. StopLoss/TakeProfit/ThresholdAlivePeriod/Allocation config не
  используются live strategy. Sizing принадлежит risk-admission, config sharing с offline
  не доказывает равенство поведения.

## Источники и остаток

Прочитаны все T-41 strategy-warmup REQ/AC/CON/final-verification, T-20 requirements,
T-21 requirements п13–23, docs/robot/engine.md и strategy.md. T-41 historical ГОТОВО содержит
оговорку о предсуществующих тестовых ошибках иных пакетов; не новый runtime PASS.
T-41 явно принимает dead zone и OpenDeal-in-history skip. AC-HAPPY.4 сравнение WarmUp/live
требует проверить границу UTC-day с <5 свечами: live history может включать предыдущий день,
WarmUp filteredSlice его исключает. TestWarmUp_Idempotent проверяет same input.

## Завершение прямого и обратного прохода

T-20 AC/CON: конфигурация/registry/запуски переданы MIG-013, persistence/recovery — MIG-008…011,
логирование/metrics — ST-OBSERVABILITY. Старый private state/RestorePosition hook заменён
snapshot API в T-21; это историческая архитектурная смена, не SPEC_ONLY дефект.
T-21 AC-HAPPY.5/6, EDGE.4/7/8/12/13/20, RACE.4, ERR.2/5/6 и CON Strategy/Engine сопоставлены
кандидату и handoffs. Placement/filled статусы позднее изменены T-32/34, не перенесены как
гарантии Strategy. Snapshot не означает блокировку до обработки асинхронного сигнала.
T-41 все WarmUp AC сопоставлены: полный same-day happy, partial/start-only, вчерашний tail,
idempotent same input, broker lag, history OpenDeal skip. PartialWarmupOpens шлёт 6 свечей,
компенсируя отсутствие первой в Engine history; не доказательство полного live/WarmUp равенства.
SMA контрпример 3×100 вчера +2×200 сегодня даёт live140 и WarmUp200; runtime не исполнялся.
ForceCloseOnLastDayAfter15 задаёт normal CloseDealTime=720: тест не покрывает совпадение normal
и force >=900. SendPrice_AfterClose проверяет завершившееся закрытие, не окно после precheck.
Schedule реализован до normal и force: ошибка не даёт перейти к force; cached само по себе
не отменяет schedule RPC. Nil/неполное расписание и overlap сохранены в REQ-005/GAP-008.
Adapter time.Unix возвращает Local; MSK-хост не проверялся. Nested context finding ограничен
errors.Is sentinel; не распространён на все grpc statuses.

Production callers включают managed wiring и cmd/strategy_comparison_tests/futures_simple.
Второй напрямую вызывает HandleCandle с synthetic position, InMemoryBus и cached=false, без
WarmUp; его результаты не подтверждают live delivery/lease/fills. Future deduplication proposal
не принят за уже реализованную общую стратегию. ST-OFFLINE/ST-SCENARIOS получают этот handoff.
Все существенные отобранные обязанности имеют обратную карту MIG-014. Исторические тестовые
отчёты не переисполнены; дефекты записаны без исправления/ослабления прежнего oracle.
