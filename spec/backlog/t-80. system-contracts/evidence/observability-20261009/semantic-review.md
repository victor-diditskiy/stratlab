# ST-OBSERVABILITY — смысловой разбор B

107 текстов сохранено. Runtime/metrics server/Grafana/DB NOT_RUN.

## 1. реестр и атрибуция

Один Metrics registry на process; metric factories вызываются один раз через DI. TradingRecorder/streams/supervisor/run/position/account recorders раздельны. Robot-scoped vectors имеют account первым dynamic label, затем robot/symbol/reason; process aggregates могут не иметь account. Метрики trading_*, counters _total, durations _seconds. Источники monitoring/*/DI, T-26A–D/H/M, T-34/35, identity/MIG002.
Проверенный вывод: Повтор MustRegister тех же имён может panic; no-op component recorder не выдаёт фиктивный эффект. Robot request получает per-call robotID. Broker order/trade/request IDs не входят в label set; полный список деклараций сохранён в evidence. L-001.

## 2. DB snapshot метрик

Collect сериализован, читает robots/runs/positions только своего account, сначала собирает данные полностью, затем обновляет gauges. Ошибка сохраняет прошлые gauges, db_up0/collect_errors+1; полный успех db_up1 и удаляет stale status series. Источник metrics.go, T-26H/I, T-63 scope/MIG002.
Проверенный вывод: Ошибка последнего CountByStatus не публикует новый robots count. Следующий успешный пустой snapshot даёт robots0 и очищает старые status labels. /metrics всё равно отвечает exposition после Collect error; этот успех HTTP не означает DB up.

## 3. health и readiness

/healthz отражает SupervisorAlive; /readyz — conjunction ProcessHealth флагов; /health/robots — snapshot records. Robot up=наличие active/stopping handle, ready=running/ErrChOpen/no backoff/no errored/staleness<threshold. Backoffice /api/v1/health отдельно всегда status ok с UTC timestamp. Источники health_registry.go,supervisor/health.go,cmd/trading_robot,api/health.go; T-26E, T-34/35. L-002.
Проверенный вывод: SupervisorAlive false→healthz503; TradeStreamOK false→readyz503 при живом healthz200. Per-robot sick не обязательно делает process readyz503. API health200 не проверяет DB. HealthRecord bool up/ready и snake_case last_processed_at, не числовой/ camel-case исторический формат.

## 4. свежесть цен и расписание

Sessionizer кэширует inSession bool по symbol/TTL; Sessions error считает сессию открытой. Non-CLOSED interval Start<=now<=End, zero bound открыт. LastProcessedAt nonzero вне сессии→0, future timestamp→0. Last=zero в bootstrap→0, после→elapsed run time. Health defaults5min stale/1min fatal/5min cache/2min bootstrap/2s interval; Validate положительные. Источники supervisor/health.go,config/health.go; T-26F/G. L-003.
Проверенный вывод: Старый бар в закрытой сессии не sick, но last=zero после bootstrap считается elapsed даже вне сессии (L-003). Cached bool может сохранять вчерашнее/open-state до TTL на границе session. ReadyFatalWindow/HealthInterval не применяются к health loop на B.

## 5. сигналы торгового пути

RunManager active gauges и finished counters с unknown для пустой причины дополняют DB snapshot. Stream lost/reconnected/exhausted и supervisor start/backoff/reconcile/panic events имеют своих emitters; событие metrics не подтверждает финансовое исполнение. TradeLens: slippage nonnegative histograms, Profit наблюдается как готовый gross, partial counter только false→true per robot; gauges Set current state. Источники monitoring,position/trade_apply,DI,T-26/T-34; L-004.
Проверенный вывод: Повтор partial=true не повышает partial_entry_total; false затем true повышает. Negative lag/slippage не наблюдается; profit может быть отрицательным. Зарегистрированная metric без вызова emitter не доказывает delivery. Semantic trading outcome — MIG008/009/011.

## 6. логи и recovery episode

Process logger orderedCore JSON stdout+rotating file: ts,level,robot_id,robot_name,run_id,request_id,прочие,caller,message,stacktrace. Priority key первое вхождение; With copy-on-write. T-70 active-open WARN dedup per segment/position по stored/broker IDs,status,normalized fill,close resolution; run/ExecId только diagnostics. Successful exit/missing position reset, error не reset, restart process reset; reminders не добавлены. T-42 confirmed held Info по смене status/fill. Источники helper/ordered_core,rotating_logger,position/book_recovery; T-70 все REQ/AC/CON. L-005.
Проверенный вывод: Одинаковый fill0.10/0.1 и новая run/ExecId не создают новый WARN; изменение точного fill при прежнем status создаёт. Cache lock не охватывает SQL/RPC, торговые transitions/gate не меняются ради logging. Общий logger не закрепляет robot_id через shared With. Не логируются credentials/full config/auth payload.

## 7. экспозиция и эксплуатационная конфигурация

Robot metrics mux служит metrics/health endpoints; Prometheus15s scrape host.docker.internal:9090, alerts.yml подключён rule_files, Grafana provisioned finam-prom и dashboard directory. Артефакты конфигурации не доказательство запущенного deployment. Debug ENABLE_DEBUG читается once; Log создаёт goroutine и вызывает MessageFunc. Источники cmd/trading_robot,deploy/observability,debug; T-26K/L и skills. L-006.
Проверенный вывод: DBUnavailable использует db_up, target down — up{job=finam-downloader}; это разные сбои. Debug disabled не создаёт сообщения. Ошибка logging sink/неподключённый debug callback не меняет торговую гарантию; доставка каждого debug сообщения не обещана.

### GAP-OBS-001

T-26 req26/30, AC-HAPPY16: gauge labels ограничены живыми роботами; metrics catalog/skills. Health.ClearRobot удаляет только последний symbol; UpdateRobot записывает gauges после unlock и может гоняться с Clear. TradeLens partialPrev/гauge series не имеют общего ClearRobot. Counter history lifetime process, не число только живых robots. Catalog/robot-metrics skill часть price/trade collectors описывают как отсутствующие, хотя они зарегистрированы.

### GAP-OBS-002

T-26E17,HAPPY13/ERR4 требуют динамическую деградацию DB/broker/async/book/provider; docs health. DI выставляет DBUp/BrokerOK/AsyncAlive/BookOK/ProviderOK=true, других production setters найдено не было (readiness-search). DB Collect не обновляет HealthRegistry, readiness может оставаться200 при db_up0. Health robots JSON не содержит обещанные docs unclassified/unconverged counts.

### GAP-OBS-003

T-26F18–21/G22–23: вне session не sick, configurable fatal window/interval и <=0 error. Кэшируется bool, не intervals, поэтому boundary stale до TTL; zero last проверяется раньше session. ReadyFatalWindow и HealthInterval не имеют consumers вне config. ApplyYAML explicit0 сохраняет default, Validate direct0 error. Ready использует errored/backoff, не заданное fatal time window.

### GAP-OBS-004

T-34 collector comments/spec и position caller разобраны; MIG009 владеет trade fact/dedup. Partial/unconverged/unclassified Set per robot, не агрегат нескольких позиций; поздний consumer overwrite может скрыть другую position. Profit histogram не net PnL, counter/histograms in-memory теряются при restart; rollback SQL не откатывает уже наблюдённую метрику автоматически.

### GAP-OBS-005

Core logger skill fixed order не включает robot_name; исходный orderedCore/test задаёт фактическое поведение. В порядке есть robot_name; priority duplicate выигрывает старый With, не новый per-call. EncodeEntry buffers не Free, WriteSyncer не обёрнут общей Lock; универсальная concurrent sink guarantee не доказана. Debug callback/global assignment без lock и unbounded goroutine, порядок/полнота доставки не гарантированы.

### GAP-OBS-006

T-26K31/L32 и deploy alerts/docs: desired vs active, account-scoped диагностика. ActiveVsDesiredMismatch считает count(series), не сумму0/1 значений: существующая active=0 series учитывается как активная. RobotPriceStale max by(robot,symbol) теряет account. Docs обещают дополнительные health counts и отстают от registration, Grafana files сами не подтверждают delivery/наличие scrape target.

T-70 status COMPLETE подтверждён de330745 предком B и реальными activeOpenWarnState methods,
не поиском слова episode. Fields/debug snapshots не перечитывались из runtime файлов.
T-42 recovery cadence/identity имеют соседних владельцев, переносится только Info suppression.
Ready setters поиск сохранён полностью; наличие ProcessHealth полей не объявлено наблюдением DB.
