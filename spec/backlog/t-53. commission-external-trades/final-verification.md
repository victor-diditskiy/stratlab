# Финальная проверка: Внешние сделки и поздняя атрибуция (t-53)

Статус: **ГОТОВО К ПРИЁМКЕ**
Проверка: исполнителем; агент по явному поручению пользователя, 2026-10-12.
Область: текущий worktree e276, REQ r8 / AC r6 / CON r8, plan r5, SPEC-006.
Исходная база: HEAD `b6cecce439f127894cab243e1c6f4942446ee539` плюс WIP, включая untracked T53.
Исходные проверенные входы и контрпримеры: `/private/tmp/t53-final-review-ea6ex43d/`
(`snapshot/`, `manifest.json`, `BASELINE.txt`, два overlay-файла). Исходный аудит не менял код; затем по поручению пользователя основной агент и reviewer выполнили исправления (см. дополнение ниже).

## Findings

Открытых findings нет. FV-001…007 CLOSED; исходные дефекты и первые FAIL ниже сохранены как история.
Актуальная итоговая проверка всей задачи находится в последнем разделе отчёта.

### FV-001 — HIGH: прямой T-34 apply обходит raw external/conflict

Источник: `internal/trading_robot/position/trade_apply.go:37` (`ApplyTrade` →
`applyTradeOutcomeClassified`), `internal/trading_robot/position/book.go:210`.
Норма: уточнения AC-HAPPY-002/AC-EDGE-006, CON-002/003: direct T-34 вызов не обходит raw решение.

Проводка handler/recovery вызывает общий resolver, однако публичный `PositionBook.ApplyTrade`
не проверяет raw status и не использует установленный resolver. При известной canonical identity
прямой вызов записывает known trade для факта, который в raw ledger уже external.

Подтверждение FV-EVD-003: реальный SQL oracle на базе `raw_sql_handoff_test.go` с unique account,
raw/identity/known-trade/position stores. External факту дана существующая order identity, установлен
lateResolver, затем вызван direct ApplyTrade. Итоговый независимый SQL count: **3 вместо 2**;
raw fact остаётся external. Это не предположение о будущем caller и не crash-window T79: нарушена
явная граница публичного apply из текущего AC. Существующие production callers handler/recovery
проверяются отдельно; их нормальная DI-проводка сама по себе этот API-инвариант не обеспечивает.

Исправление: отделить guarded внешний вход от внутреннего T34 apply после выигранного arbitration;
не создавать рекурсию resolver → ApplyTrade → resolver. Добавить SQL negative tests direct external,
conflict и unresolved, а также happy-path уже доказанного handoff. Сохранить T34 единственным автором
fills/VWAP/gross PnL.

### FV-002 — HIGH: CAS-проигрыш теряет противоречивое evidence

Источник: `internal/trading_robot/attribution/late_resolver.go:331–346`, `markConflict`.
Норма: REQ-004/015, AC-EDGE-002/006, CON-002/004.

Resolver читает unresolved; lookup возвращает identity refusal. Другой resolver успевает attributed.
CAS unresolved → conflict проигрывает. Ветка Current=attributed возвращает
`ResolvedAlreadyAttributed, nil` без записи conflict/history и без проверки совместимости.
Противоречие исчезает из durable audit и наружу выглядит совместимым повтором.
Аналогично Current=external возвращает NoEvidence, хотя противоречие уже установлено.

Подтверждение FV-EVD-002: `TestFinalReviewConflictCASLoss` — **FAIL**, ожидался ResolvedConflict,
получен ResolvedAlreadyAttributed. Использован существующий fake CAS со stale-read seam;
ошибка воспроизводится детерминированно без БД и scheduler timing.

Исправление: bounded перечитывание и повтор conflict CAS от актуального статуса, сохранение
противоречивого evidence при победителе attributed/external/conflict. Exhaustion/ошибка записи
возвращаются как ошибка, не как compatible success. Добавить deterministic test и SQL race oracle.

### FV-003 — MEDIUM: повтор отклонённого disposition становится успешным

Источник: `internal/trading_robot/attribution/external_disposition.go:197–215`.
Норма: REQ-011, CON-010, VAL-EXT.

Первый key A устанавливает external. Другой key B записывается в audit, но правильно получает
ExternalDispositionConflictError. Повтор B даёт `RawDispositionReplay`; сервис на основании
существования audit-записи возвращает `ExternalReplay, nil`, хотя B никогда не принимался.
Повторяемость результата команды нарушена, отказ превращается в успех без audit resolution.

Подтверждение FV-EVD-002: `TestFinalReviewRejectedDispositionReplay` — **FAIL**: ожидается ошибка,
получен nil. Сохранённый A не перезаписывается; дефект в outcome и семантике аудированного решения.

Исправление: сравнивать key с evidence принятого external-перехода, а не с фактом повторной вставки
в журнал. A остаётся replay; B и его повторы остаются conflict. Проверить также две конкурентные команды.

### FV-004 — MEDIUM: durable replay resolver не получает provenance прохода

Источник: `internal/trading_robot/attribution/late_resolver.go:157–176`,
`internal/trading_robot/position/trade_recovery.go:308`,
`internal/trading_robot/raw_intake/coordinator.go:239`,
`internal/store/finam_raw_trade.go:535`.
Норма: REQ-006/017/018/019, CON-011, AC-EDGE-007/008, VAL-PROV.

Реальный recovery вызывает ResolvePending, который читает сохранённые facts и сразу resolveFact.
Он не открывает source pass и не пишет observation fact → generation. История attribution содержит
owner evidence, но не source_kind/generation данного replay. Константа RawSourceKindReplay не имеет
production call site открытия прохода: она используется тестовыми/manual gateway-вызовами.
Live/catch-up intake observations реализованы; повторная обработка durable fact после restart
ими не покрывается. Тест двух вручную открытых pass доказывает возможность API, не проводку resolver.

Исправление: провязать coordinator и аддитивное observation для действительного replay/resolver
прохода; сохранять отдельность T53 generations от RECON T50. Проверить после restart реальные
ResolvePending/recovery → registry + fact observation, включая no-evidence/error и bounded shutdown.
Это provenance-диагностика T53, а не требование durable apply receipt из T79.

### FV-005 — MEDIUM: отчёт quarantine скрывает реальные причины отказа

Источник: `internal/monitoring/raw_intake.go:301–308,354–367`,
`internal/store/finam_raw_trade.go:314–324`.
Норма: REQ-010/022, AC-OBS-001, CON-008, VAL-OBS.

Для каждого unresolved отчёт безусловно пишет «insufficient evidence», включая missing/invalid/domain
numeric facts с сохранённым NumericError. При content conflict store кладёт в history исходный
payload, а reader отчёта ожидает поле conflict_reason; результат — «reason unavailable» при наличии
доказанного конфликта. Оператор не может отличить ожидание identity от неисправимых чисел и причины
content conflict через предусмотренный отчёт.

Исправление: единый bounded reason code/detail для numeric и content/identity conflict без выдачи raw
payload. Проверка должна создавать конфликт настоящим store/intake, затем читать QuarantineReport,
а не заранее подставлять ожидаемый conflict_reason в fake history. Проверить отказ history reader
как диагностическую деградацию, не скрывать его под штатной причиной.

## Доказательства

- **FV-EVD-001 — PASS**: свежий полный контрольный запуск
  `go test -mod=readonly -race ./internal/events ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution -count=1 -timeout=180s`.
  Все четыре пакета PASS. Новые контрпримеры не входят в существующие suites; зелёный suite их не опровергает.
- **FV-EVD-002 — FAIL**: `go test -mod=readonly -overlay /private/tmp/t53-final-review-ea6ex43d/overlay.json ./internal/trading_robot/attribution -run '^TestFinalReview' -count=1 -v`.
  Два независимых unit oracle, описанных в FV-002/003. Исходные тесты не переписаны.
- **FV-EVD-003 — FAIL**: `go test -mod=readonly -overlay /private/tmp/t53-final-review-ea6ex43d/direct-overlay.json ./internal/trading_robot/position -run '^TestT53RawToSQLPositionBook$' -count=1 -v`.
  SQL-контрпример FV-001. Только guard `testdb.URL`, общая `_test` БД, уникальный account и отдельная raw schema,
  адресная cleanup. Production БД, live broker и public migrations не использовались.
- **FV-EVD-004 — static findings**: реальные цепочки DI → handler/catch-up → intake/store →
  resolver → PositionBook, raw arbitration/history/observations и consumer QuarantineReport.
  FV-004/005 подтверждены разбором implementation и способов существующих tests, отдельный runtime
  контрпример для них в этом проходе не запускался.

Исторические EXEC-016…022 из [status.md](status.md) учтены как результаты предыдущего исполнителя:
T58 round-trip, полный position/monitoring, raw store, SQL gross/replay/external, целевые DI и vet.
В этом отчёте они не объявлены заново независимо PASS: полный набор их сохранённых транзитивных
входов и окружение не пересверялся после обнаружения открытых defects. FV-EVD-001 — новый собственный
запуск текущих inputs; FV-EVD-002/003 сильнее прежнего положительного handoff oracle для негативных границ.

## Границы, незакрытые проверки и вход в 06

- T34 остаётся автором gross arithmetic; комиссии/allocation/net PnL относятся к
  [T77](../t-77.%20broker-commissions-net-pnl/proposal.md). Financial B–C не заявляются частью проверки T53.
- Строгий durable attribution → apply receipt/recovery принадлежит
  [T79](../t-79.%20crash-safe-trade-application/proposal.md). Это исключение не оправдывает FV-001/002:
  они возникают без падения процесса и касаются разрешённости эффекта/arbitration.
- T50 per-order coverage не заменён raw intake; mixed-batch сохранение валидных строк и возврат refusal
  реализованы. Общий PASS T50 не заявляется по одному raw suite.
- T63 canonical identity/account guards сохраняются; новый raw comparator не требует фиктивных parents.
  Проверенный direct-bypass использует корректную account/identity и потому не закрывается T63 guards.
- По карте T80 редакции r01 остаются кандидатами: действующие источники REQ/AC/CON T53 и прежние
  T34/T50/T63/docs не заменены декларацией INTEGRATED. Изменения других задач в общем WIP не приняты
  за результат T53.
- Phase checkpoints и общий status ещё 05 IN_PROGRESS. Формальный итог закрытия phase-3/4 невозможен:
  VAL-RESOLVER/VAL-EXT/VAL-PROV/VAL-OBS имеют findings, VAL-E2E требует negative direct-apply oracle.
  VAL-FINAL не PASS. Это результат начатой по поручению итоговой проверки, а не отметка завершения этапа.
- Полные runtime store/DI не обязательны сами по себе по plan r5: нужны назначенные validations и
  релевантные сохраняемые guards. Их неисполнение следует оставить явным ограничением; не запускать
  suites с отдельными DB/goose или небезопасной cleanup ради формального полного package PASS.
  При исправлениях выполнить адресные SQL/concurrency/DI проверки и затронутую регрессию.
- Осталась сверка всех AC после устранения findings; в частности provenance реального replay,
  quarantine causes, direct-guard и CAS negative paths нельзя считать доказанными прежним happy-path.

Следующий вход: единый correction scope FV-001…005 по 07/текущему разрешённому implementation scope;
сохранить исходные REQ/AC/CON, исправить реализацию и oracle, затем повторить затронутые validations
и итоговую сверку. Status/backlog/checkpoints этим агентом не изменены, COMPLETE не поставлен.

## Исправления после исходного аудита — 2026-10-12

Пользователь поручил анализ и исправление дефектов в том же worktree. Исходные findings и FAIL
сохранены выше как контрпримеры; они не описывают состояние после приведённых исправлений.

- FV-001: основной агент ввёл guarded внешний PositionBook entry и приватное разрешение
  resolver на конкретный event pointer для внутреннего T34 handoff без рекурсии.
  SQL oracle расширен external/conflict/unresolved/missing-durable cases.
- FV-002: основной агент добавил bounded CAS retry с сохранением conflict evidence;
  deterministic SQL concurrent-winner oracle проверяет новый store/history и отсутствие apply.
- FV-003: основной агент сверяет disposition key с history принятого external перехода.
  SQL test сохраняет отказ key B при повторе после принятия A; A остаётся replay.
- FV-004: реализованы `attribution/replay.go`, `store/finam_raw_trade_replay.go` и обязательная
  DI-проводка recorder. Настоящий ResolvePending открывает replay pass, до обработки каждого
  fact сохраняет observation с generation и исходным persisted payload. Ошибка observation
  запрещает apply этого fact, не блокирует другие. Registry failure сохраняет generation и
  остаётся диагностической деградацией CON-011; Finish использует bounded detached context.
- FV-005: unresolved причины различают missing/empty/invalid/domain/conversion от ожидания
  attribution. Content conflict сохраняет bounded reason вместе с исходным incoming evidence;
  report получает причину из настоящего store. Ошибка чтения history видна как degraded diagnostics.
- Дополнительно закрыта обнаруженная неполнота REQ-022/AC-DATA-003: price `1e400` сохраняет
  exact typed decimal и persistent NumericError `price exceeds finite float64 domain`.
  Это проверка применимости, не построение T34 события до durable intake/attribution.
  Derived numeric_error исключён из raw broker comparator: уточнение диагностики не является
  correction исходного broker content. Adapter SQL oracle требует сохранённую причину для
  live и GetTrades. Основной агент также добавил apply_started по REQ-016.

**FV-EVD-005 — PASS**: `go test -mod=readonly -race ./internal/trading_robot/attribution ./internal/monitoring ./internal/di -run 'TestT53ResolverReplayProvenanceAfterRestart|TestT53ReplayObservationFailureRefusesApply|TestT53QuarantineReasonsFromDurableFacts|TestBuildRawIntakeStack' -count=1 -timeout=120s`.
Новые SQL oracle проверяют real ResolvePending после пересоздания → два разных replay generation,
связь каждого с fact, неизменность first_received/payload; failed replay без apply; missing numeric
и content-conflict причины в QuarantineReport через настоящий raw store. `git diff --check` PASS.

Финальный широкий race/vet и snapshot после этих исправлений выполняет основной агент.
До их результата и итоговой сверки всех AC report не объявляет всю T53 COMPLETE/ГОТОВО К ПРИЁМКЕ.

## Повторная проверка correction scope — промежуточный итог

**FV-001…005 CLOSED** после чтения исправленных production цепочек и regression oracle.
По [status.md](status.md), **EXEC-023/024/025 PASS**: шесть полных пакетов с race, raw store
с race, целевые DI с race и vet девяти пакетов. После последней правки numeric reason и добавления
apply-log oracle attribution/raw_intake повторены полностью с race — PASS. Первоначальный DI build
failure (отсутствовавший decimal import) сохранён в status; исправленный DI повторно PASS.
Это evidence запуска основного агента на общем worktree; reviewer повторно сверил его scope с
исправлениями, включая private guarded event, bounded conflict CAS, accepted external key,
реальный replay recorder и durable quarantine reasons.

Доступный post-fix текст: `/private/tmp/t53-final-review-ea6ex43d/corrected-snapshot/`,
manifest `/private/tmp/t53-final-review-ea6ex43d/corrected-manifest.json`.
Manifest основного агента: `/private/tmp/t53-correction-verified-dt8c7lu6/manifest.json`.
Исходный snapshot/overlay FAIL выше сохранён и не подменён исправленным текстом.

Новых открытых defects в данном correction scope не обнаружено. COR-004/FIX-004 можно закрыть
ссылкой на этот отчёт. Общий заголовок «ТРЕБУЕТ ДОРАБОТКИ» относится к незавершённой итоговой
сверке всех REQ/AC/CON и phase checkpoints, **не к открытым FV-001…005**. Полные runtime store/DI
не заявляются; crash-safe T79 и financial B–C T77 остаются исключениями. При дальнейшем закрытии
T53 сверить оставшиеся обязательные AC и актуальность evidence, а не повторять закрытые контрпримеры
без изменения входов. Полная приёмка/COMPLETE данным correction-review не объявлена.

## Завершение общей финальной проверки — 2026-10-12

Итог: **ГОТОВО К ПРИЁМКЕ**. Сверены все 22 REQ r8, 18 AC r6, 12 CON r8 и
назначенные plan r5 validations. Актуальная адресная привязка критериев к evidence находится
в [status.md](status.md); матрица здесь не дублируется. Записи выше о незавершённой матрице
описывают промежуточные срезы и этим итогом заменены. Нормативные ревизии не ослаблены.

При общей сверке дополнительно обнаружены и устранены два дефекта:

- **FV-006 — MEDIUM, CLOSED:** age gauge не давал promised configured overdue indication
  AC-EDGE-001. Теперь `QuarantineReportWithThreshold` принимает положительный порог;
  прежний QuarantineReport сохраняет совместимость с default 15 минут. Summary и facts
  содержат Overdue/threshold, статус и first_received_at не меняются. SQL controlled-clock oracle
  `TestT53QuarantineOverdueSurvivesReplay` проверяет unresolved/conflict до и после порога,
  replay и независимое чтение. Prometheus rule 900s и runbook добавлены как эксплуатационная
  поддержка; приёмка опирается на runtime report, а не предполагаемый rollout alert.
- **FV-007 — MEDIUM, CLOSED:** live-event от G1, задержанный в subscriber queue до reconnect,
  получал G2 при consumer-time lookup keeper. Детерминированный SQL counterexample
  `TestT53QueuedLiveTradeKeepsSourceGeneration` сначала **FAIL** (сохранён G2 вместо G1).
  Теперь reader фиксирует копию SourcePass в TradeEvent до dispatch; Gateway потребляет этот
  снимок. После блокировки consumer, закрытия G1 transport и открытия G2 первые/queued G1
  facts сохраняют G1, новое событие — G2. Legacy без capture сохраняет NULL generation через
  явный legacy pass, чужой account в captured envelope отклоняется. Все эти tests **PASS с race**.

Повторная нормативная сверка учитывает существенные границы:

- REQ-001…008/013/015 и CON-001…003/005…007: durable raw до attribution, отдельные raw/known
  comparators, account guards, mixed batch и per-fact refusal, canonical identity и общий guarded
  live/catch-up/replay handoff. Реальные SQL stores доказывают отсутствие external/unresolved/conflict
  effects и сохранение gross 500/replay. T50 per-order coverage не подменено raw intake.
- REQ-009/010/011/016 и CON-004/008…010: first_received_at и полная history сохраняют время выхода
  и позволяют восстановить attribution latency после позднего conflict. Report/metrics дают
  age/overdue/cause; explicit external service сохраняет disposition/audit. Минимальный контракт
  не требует нового CLI/HTTP/UI/ролевой модели: service API и DI-export являются integration seam,
  /metrics — существующим операторским входом. Refusal доступен структурированному audit log.
  `TestLateResolverLogsApplyStartAndFailure` теперь отменяет context внутри applier ПОСЛЕ проверки
  durable attributed: start → failure/unknown, correlation и отсутствие raw payload подтверждены.
  `TestExternalDispositionRefusalIsAuditable` подтверждает rejected log и неизменный unresolved.
- REQ-017…020/CON-011: отдельные T53 generations, аддитивные fact observations, source-pass registry,
  реальный resolver replay и queued reconnect provenance. Registry degradation не отменяет raw
  факт/effects, ограничена timeout и не выдаёт себе T79 crash-safe гарантию. Legacy provenance не выдуман.
- REQ-021/022/CON-012: live/GetTrades source strings и presence до финансового handoff,
  exact decimal/nullable invalid, SQL-domain и finite-float overflow с persisted reason,
  независимые соседние facts и restart/replay. Сохраняется прежняя T34 float64 арифметика.
- REQ-012: fail-closed placement_unknown без T69 evidence — согласованная граница plan r5;
  появление canonical evidence закрыто поздним resolver oracle. Недоступный T69 protocol не заявляется.
  REQ-014: комиссии/net PnL принадлежат T77, строгая crash-safe attribution→apply сходимость — T79.

Последние проверки основного агента на общем срезе: полные events/order_stream/raw_intake/
attribution/position/monitoring с `-race` **PASS** (position 28.386s); raw-store + сохраняемые
T63 known-trade guards **PASS** в обычном package run; целевые T53/DI **PASS**; vet девяти пакетов,
форматирование и diff-check **PASS**. Точные команды — финальные записи status.md: **EXEC-026** (полные шесть suites),
**EXEC-027** (raw/T63 store и целевые DI), **EXEC-028** (vet/format/diff/YAML; promtool NOT_RUN).
Итоговый срез с доступным текстом source/tests/docs и manifest.json:
`/private/tmp/t53-final-accepted-20261012`. Документарное закрытие выполняется после runtime
прогонов без изменения production/test inputs.
Ранее полученные положительные результаты не используются вместо этих обновлённых проверок для
затронутого кода. Reporter повторно прочитал финальные production changes и новые oracle;
контрпример FV-007 и targeted исправленный race run выполнены этим агентом.

Ограничения результата: полные runtime store/DI suites не заявляются и не назначены blanket gate
plan r5; соседние T67 migration suites не подменяют адресные T53/T63 validations. `make lint`
не имеет target, `promtool` отсутствует: эти проверки не объявлены PASS. YAML syntax проверена,
развёрнутый/сработавший Prometheus alert не заявляется. Тесты использовали только `_test` БД,
уникальные accounts/отдельные schemas; public migrations, production БД, live broker,
основной checkout, commit и deployment не затрагивались.

Открытых findings и обязательных непрошедших validations принятого scope T53 не осталось.
Завершение status/checkpoints/backlog выполняет основной агент со ссылкой на этот отчёт.

## Поставка 2026-10-12

Проверенный пакет интегрирован в основной checkout / локальный master: `32f547d..019c5d4`.
SHA-256 215 файлов кода/tests/migrations/observability совпадает с финальным snapshot;
EXEC-026…028 актуальны. Чужой WIP сохранён; push и rollout не выполнялись.
