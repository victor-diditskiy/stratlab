# ST-OFFLINE — смысловой разбор B

MIG-016/task-17.1. Source snapshot `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
188 текстов сохранено. Runtime/tests/БД/broker NOT_RUN. Кандидат и GAP подготовлены; документарная проверка отдельно в validation.md.

## Проверенные основные цепочки

- TradingSystem current Execute(ctx)→deals,key,error, Factory map[name] с replacement duplicate,
  active selection без clone/lock, map enumeration не сортирована. DI регистрирует10 TS:
  DivFarming/Long/Momentum,FuturesSimple/RTC,Momentum,MultiStrategy,TrendCheck,SimpleTrend,FilteredTrendV1.
  SimpleTS legacy two-return API не реализует современный TradingSystem, direct adapter есть;
  AntiMomentum stub(nil,nil), FundIndex Execute после чтения цен возвращает not implemented, DI их нет.
- T-11 REQ/AC/CON прочитаны. SimpleConfig.Validate требует tickers nonempty, Simple.Execute тоже:
  расходится с all-shares T-11 HAPPY7/EDGE1/ERR3. Simple ticker error log+continue.
  Momentum rebalance Add(days*24h), next trading date scan, не1-е каждого N-го месяца T-11 HAPPY6.
  Exact momentum datetime/ratio, проценты, max per ticker, descending/topN, ties не sorted ticker.
  Entry exact, exit fallback30days не раньше входа. No momentum→следующий день; read error abort.
  Capital/TopN sizing, не fixed config.Size; capital обновляется суммой сделок периода.
- T-14 REQ/AC/CON: per-TS YAML constructor→Validate, GetConfig same pointer, ApplyConfig обычно
  type assertion+assignment без Validate. Old unified YAML/Factory.WithConfig заменены согласованно.
  Futures Validate только instrument/positive startCapital; не полная валидация индексов.
- T-16 REQ/AC/CON history уже частично MIG-003: old status/sum profit replacement отменены поздними
  нормами. Executor GenerateKey→AdaptMetrics→preflight inputs→fingerprint→identity lookup→calendar→
  managed Execute→copy deals/ordinal→Publisher. No saveExecution или empty key →нет DB write,
  saveDeals true отдельно этого не меняет. Existing identity →IsSkipped, без DealList; direct wrapper
  может read facts при saveDeals. CSV after publication, не в транзакции. MIG-003 владеет этим.
- GenerateKey использует перечисленные yaml tags/порядок, nested dot работает только через struct,
  pointer промежуточного поля не dereference. Nil terminal →text null, params nil, не skip T-16 EDGE2.
  numeric string в Parameters может стать int. No delimiter escape by design T-19.
- T-19 все REQ/AC/CON прочитаны: Parse trims/split first =/skip empty/duplicate last. CreateExecution
  создаёт dictionaries names/values, bindings намеренно закомментированы (parameters JSONB вместо).
  Старые binding search APIs потому не находят новые executions без отдельного Bind.
  Batch names/values сортируют существующие FOR UPDATE, plain INSERT missing без ON CONFLICT:
  две транзакции на новое имя могут конфликтовать, uniqueness≠always-success get-or-create.
  BindLabelValuesBatch — цикл single-row DO NOTHING. Store transaction берётся из ctx; самостоятельный
  вызов без tx не имеет общей атомарности. FindBy executions читает JSONB filters/canonical reports.
- DealStore.SaveDeals один SQL с30 params/строка, не chunking: >2184 строк превышает65535 params.
  Metadata empty→{}, no nil deal, borrowed tx, ReportOrdinal. Read восстановление fields/metadata.

## DealFactory

MakeDeal блокирует только сам метод, setters/Clone/Reset без lock: builder не shared concurrent API.
Input first Close/Datetime; ticker/type непустые, size>0, prices>0, metadata valid JSON,
fixed>=0 and exclusive volume. Nil first candle/unknown nonempty dealType/finite/time order не
валидируются полностью. Futures PriceStep делит цены/PnL/commission, не рублёвый multiplier.
Absolute commission*size один раз, иначе rate*size*(in+out). Margin full elapsed24h days,
Alfa tariff приоритетно перед annual margin. Total Profit вычитает всё; ProfitSingle absolute
ветка вычитает только absolute, не margin; если только margin без rate/absolute — per-unit не
вычитает его. Relative values ratios, не percent (T-66 согласованный old test cleanup это подтверждает).
Volume slippage обе стороны используют одинаковый dealType high-long/low-short, abs difference;
недостаточный volume→0. Futures price conversion к нему не применяется. Fixed per-side*size,
total*2, единицы T-66 явно не гарантированно RUB. Metadata defensive copy set/make/clone, reset.
History MFE long>=0/MAE<=0, short аналогично, остановка только после OutDate, start bound нет.
Provided WithMAEMFE фактически per-unit despite comment totals, умножается на size/conversion.
Daily MFE/MAE positive deviations по UTC Unix day, без отсечения OutDate. Reset оставляет marginRate,
securityType/priceStep,bars; Clone теряет securityType/priceStep,bars и provided dates, сохраняет ptr
provided MFE/MAE. Это существенные пределы изоляции. BatchDealCreator отдельный wrapper, callers
кроме Example/tests не найдены; не новая торговая система.
Alfa tariff static ladder на B, exact upper bound переходит следующий тариф (int64 truncation).
RecommendedPositionSize может вернуть больше capital (capital<=0→4999, first bracket→4998),
threshold вне[0,1] panic; DivFarming применяет если AlignPositionByAlfaTariff.

## Конкретные стратегии

FuturesSimple: local cloned factory, mandatory glued cache/dates; SMA5 предыдущих, pendingSignal
на EndWindow (start>0), SHORT first on overlapping thresholds (отличается live BUY first).
Open exact minute consume clears pending; не проверяет уже открытую position и может заменить её.
Metadata T-66 snapshot9 fields привязана к EndWindow, включает sample counts/version.
TP/SL end i+30 не clamp→tail panic; normal close clamp. Weekend ветка с недостаточным i+90
делает continue до normal close. Completed cross-ticker discarded. Size capital*allocation/(entry/step),
missing step errors.Wrap(nil)→nil error; nil security panic. History slice entry:(entry+exit),
не entry:exit. Long MAE положительная и даты long не обновляются; short MAE отрицательная.
Capital += actual deal.Profit. Final open не принудительно закрывается. ThresholdAlive не используется.
FuturesRTC: start SMA then crossing/threshold hold count, equality ThresholdAlivePeriod,
SHORT priority, similar closes/errors/history. Capital не обновляется после deals. Clone через
FuturesSimpleConfig.Clone теряет ThresholdAlivePeriod и сохраняет pointer/slice aliases.
TrendCheck: первый MA direction без входа; crossing закрывает/открывает, cross-contract discard,
long MAE positive vs short negative; final open omitted. Missing security/step skip. SimpleTrend:
crossing заменяет position, exit по price versus longMA на non-crossing bar. FilteredTrend:
закрытие только иной date, morning<10/evening>19 gates, nonnil position prevents new entry;
prevBullish обновляется только на accepted open, Bars exit-entry. Общие policies не live-equivalent.
DivFarming: cutoff+1+offset, calendar-weekend shifts, M1/first day>=240, indexed entry (base index N,
Long/Momentum/V2 N-1), exit also base -1 отличается. KeepIfNegative условие same comparison,
base SHORT/Long LONG/Momentum side по amount vs gap. Base min size1 может превысить capital/volume;
Long/Momentum can size0→factory error. History i>4 regardless EntryCandle; Profit ptr nil/0
в Momentum direction не guard; Long log deref Profit. Clone base возвращает nil; Long/Momentum deep
legacy config+factory Clone.Reset. Configure не всегда Reset — flags могут сохраняться при reuse.
DivFarmingV2 legacy direct no-save, indexed logic, all prices DB, MakeDeal всегда SHORT (строка263), при size0 ошибка.
MultiStrategy: все IDs preflight snapshot до identity/cache/nested, duplicate IDs сохраняют multiplicity;
nested prototype всегда FuturesSimple, не factory по source.TSName; apply subset params, dates DateOnly,
unknown/unconvertible skipped. Re-size hardcoded step0.001, capital increases original deal.Profit,
WithMAEMFE получает deal.MFE и для MAE, повторно масштабирующийся total. Metadata не переносится.
T-67 preflight не обещает исправить эти old strategy calculations.

## Дополнительный direct RPC harness

internal/trading_system/strategies/filtered_trend_v1 — другой тип, caller только comparison harness
с recording placer. State hasPosition внутри, size1 direct PlaceOrder (MIG-008), no PositionBook/lease.
История5days, first candle skipped history, process each arrival; calculateMA last N включает history tail.
Position lock вокруг RPC, next-day close on crossover, open hour<19; SendPrice не слушает ctx,
может зависнуть после Run exit. ST-SCENARIOS обязан отразить предел harness, не live managed evidence.

## Остаток

Дочитаны constraints T-16: файловые границы исторические, WithExecutionID сохраняется,
публикация передана MIG-003/T-67. DDL bindings: UNIQUE пары, каскадное удаление; metadata JSONB
NOT NULL default {}. TestDealFactory_WithMarginCommission проверяет Commission, но не ProfitSingle,
поэтому не опровергает найденный разрыв. Тесты T-66 подтверждают defensive metadata, fixed slippage
без price-step conversion, validation/exclusivity, Clone/Reset только новых полей. Runtime NOT_RUN.

Поиск поздних норм сохранён в spec-search.json: T-67 preflight учтён через MIG003/REQ011;
T-66 metadata/fixed не обещает исправления остальных расчётов. Кандидат,12 GAP и прямая/обратная
карта оформлены. Существенные ограничения не стали требованиями сохранять дефекты.
