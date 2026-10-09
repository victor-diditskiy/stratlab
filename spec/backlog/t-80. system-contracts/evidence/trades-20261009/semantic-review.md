# ST-TRADES: рабочий разбор B

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
183 входа сохранены в sources-B.zip и sources-B.json, включая construction reader в container.go.
Inventory не означает полного прочтения.
Разбор на B завершён, VAL-DOMAIN-TRADES PASS static; validation.md. Документы ведутся в основном checkout по REQ-010a.

## Подтверждённые цепочки

1. RealTradeStreaming.ValidateTradeEvent проверяет account, затем convertTrade. Price — float64,
   Size — decimal; missing/malformed price или size молча остаются zero. Отрицательное валидное
   decimal не отвергается decoder. Это не typed QuantityFailure T-58 (её область — orders).
   Stream и brokerTradesReader используют один validator; reader выдаёт ошибку foreign account
   до возврата преобразованного snapshot. Transport conversion граница уже GAP-TRANSPORT-006.
2. PositionBook.ApplyTrade запрещает ambient transaction, проверяет account и наличие store.
   resolveAttribution использует O-only lookup/comment/owner/symbol/side. Unknown position без
   полной attribution → false,unattributed,nil; live теряет событие, recovery отмечает отказ.
   Отдельная ветка orphan replay проверяет InsertOutcome до нового parent/segment apply.
3. Store InsertOutcome внутри собственной транзакции (если caller не передал свою) блокирует
   account/trade/O keys; ранний replay сравнивает content до нового parent write. Compatible
   обычный replay сверяет canonical identity; legacy replay — исходный raw alias. Новый факт
   проверяет parent/identity, recordEvidence и повторный replay read под locks, затем INSERT.
   Outcome: Inserted/CompatibleReplay/LegacyReplay, conflict — typed error. Scope/replay owner MIG-002.
4. Production insertTradeWithPositionLock держит общий position lock на попытку; перед retry
   освобождает, ждёт, захватывает заново и reread owner. Identity refusal не retry; остальные
   insert errors ограниченно повторяются. После исчерпания инфраструктурного persist failure
   вызываются onCriticalTrade и onFatalPersist; DI деградирует TradeLensOK и вызывает StopCancel.
   Cancellation до/во время ожидания не запускает эту fatal policy.
5. После нового committed trade вызывается recalcPosition, после compatible/legacy replay — нет.
   Insert и UpdatePositionMetrics — разные транзакционные операции. Ошибка после insert может
   оставить ledger с новым фактом и старые metrics. Повтор live/recovery с тем же TradeID не
   исправляет metrics, так как выходит на replay. Order apply повтор после terminal closed тоже
   возвращается до recalc. Git-поиск callers B нашёл recalc только на новом trade и close fill;
   отдельный production repair/recompute caller не найден. Дальнейший новый trade может исправить
   полный пересчёт; без него сходимость не гарантирована. Требуется оформить ограничение/GAP.
6. recalcPosition выполняется только для closed после legacy guard, читает все trades позиции,
   пишет Entry/ExitFillPrice, Profit, SlippageEntry/Exit. Классифицирует только по текущим
   OpenOrderIdentityID/CloseOrderIdentityID: для каждой стороны raw O fallback, если UUID отсутствует
   у этой стороны позиции или у проверяемого trade.
   Иные orders остаются unclassified. Side trade не используется для bucket, но участвует в attribution.
7. VWAP: Σ(decimal.NewFromFloat(price)·size)/Σsize → float64; сумма size decimal, qty<=0 → нет метрики.
   Slippage=abs(VWAP-signal); profit long=(exit-entry)·exitQty, short=(entry-exit)·exitQty.
   Комиссия и financial multiplier в формуле не применяются. Отсутствующий entry оставляет profit NULL;
   отсутствие exit оставляет exit/profit/slippage_exit NULL. PnL offline/report owner отдельный.
8. syncMismatch требует обе стороны, positive close fill и покрытие exit в tol=0.0001.
   closeOrderFilled берёт МАКСИМУМ fill всех opposite-side known orders, а sumExit относится
   только к текущему CloseOrderRef. При нескольких close attempts denominator может принадлежать
   другой заявке. Ошибка чтения close fill подавляется как false (нет mismatch).
9. Любой recalc без выявленного mismatch вызывает TradeUnconvergedSet(false) и общий
   tradeLensHealthyOrNil → DI TradeLensOK=true. Это включает неполные trades/неизвестный fill и
   подавленную ошибку close fill; другой здоровый position также может сбросить общую деградацию.
   Политику account/process health сверить с ST-OBSERVABILITY/ST-RECONCILIATION, не считать полнотой.
10. ReconcileFromTrades имеет sync.Once. Локальная переменная err повторного вызова остаётся nil,
    даже если первый failed; reader отсутствует → nil без consumption Once. Production caller
    этого legacy метода в Git B не найден. ReconcileFromTradesForCatchUp обходит Once, делает
    один read/apply и затем tradeCatchUpCoverage; retry/generation — coordinator.
11. reconcileFromTrades продолжает после unattributed/identity refusal, запоминает первый отказ;
    foreign account и обычная apply error завершают проход. Ранние inserted факты сохраняются,
    snapshot не атомарен. TradeRecoveryReplayed счётчик увеличивается на inserted, не duplicate.
12. tradeCatchUpCoverage проверяет held positions, наличие known orders/identity/fill presence,
    sum trade sizes каждой identity с tolerance. Не проверяет metrics закрытых позиций; пустой
    held список проходит. Эта проверка не восстанавливает потерянный recalc и не равна net-сверке.
13. brokerTradesReader имеет фиксированное window start/end от construction и limit, один GetTrades;
    не реализует pagination. tradesRecoveryWindow default=24h. Движущееся окно/полнота истории
    не следуют из повторных вызовов. Проверить wiring construction и coordinator consumers.
14. Close size на B остаётся order-based: closeSizeOfLocked→remainingOfLocked→fillBreakdown,
    max same-side order fill минус Σ opposite-side fill. Это не signed сумма Trade.Size.
    T-58 explicitly не меняла close sizing; будущая T-76 упоминается там. Дальнейшая проверка
    onCloseSignal и нулевого/отрицательного остатка обязательна.
15. Миграция T-34 задаёт trade.size NUMERIC(20,6), price float. T-58 снимает typmod только у
    order filled/identity observation. Decimal ingress сам по себе не гарантирует сохранение
    произвольной точности trade.Size. Проверить последующие миграции и replay после округления.

## Уточнения следующего прохода

- `container.go:RobotProcessDependencies` подтверждает однократное вычисление recovery window;
  `robot_process.go:brokerTradesReader.GetTrades` использует сохранённые start/end и один RPC.
- `book.go:onCloseSignal` после чтения остатка записывает optional signal_exit_price и формирует
  ExecutionRequest.Size=closeSize без проверки >0. `remainingOfLocked` не clamp-ит результат.
  Bound placer buildOrder передаёт decimal напрямую; ни executor.place, ни PlaceOrderWithComment
  не проверяют positive size. Точное последствие broker rejection не установлено, RPC не выполнялся.
  Это handoff для ST-POSITIONS/ST-RISK, а не утверждение допустимости неположительной заявки.
- Прочитаны T-34 CON §1–7, AC HAPPY/EDGE/ERR/LD и финальные REQ. П.3 финальных REQ явно задаёт
  float price, тогда как CON §2 ошибочно называет price/metrics decimal со ссылкой на тот же R4.1.
  FIFO в CON §4/REQ п.14 не следует из mutex. T-65 REQ-INV-004/CONC требует линейного порядка,
  не порядка времени прихода; точное распределение replacement проверяется в карте.
- Уточнён `tradeMatchesOrder`: UUID сравниваются, если они есть и у данной стороны позиции,
  и у trade; raw fallback применяется при отсутствии любого из этих двух UUID. Наличие UUID
  второй стороны позиции для этого условия не требуется.
- По Git tree B T-53 **есть**: `spec/backlog/t-53. commission-external-trades/proposal.md`, уже
  присутствовал в source snapshot. Статус BACKLOG/PROPOSAL: raw inbox/late attribution, комиссии
  и net PnL — будущие фазы A/B/C. Это не завершённый oracle реализации. Отдельные T-38/40/73/76/77/79
  на B не найдены. T-39 на B — position-capital-dashboards, не обещанная в старых комментариях
  реализация позиционной сходимости. Текущий WIP этих задач не переносится в B.
- Создан непроверенный кандидат trade-accounting/r01: 8 REQ/AC, CON-001 и L-001…009.
  Назначены GAP-TRADES-001 (commit/recalc), 002 (denominator), 003 (healthy callback).
  Их исходные oracle и проверенные альтернативы сохранены в requirements_discrepancies.md.
  T-65 REQ-COMP-007 явно запрещает финансовые эффекты replay: GAP-001 не предлагает нарушить
  эту норму, а фиксирует отсутствие отдельного восстановления после частичного committed apply.

## История источников и итог сверки

История: T-34 final-verification от 2026-09-25 прямо помечена исторической после фаз 8–9;
нельзя присваивать её ранние findings текущему B без fixes/checkpoints. Её DDL-раздел подтверждает
исходную NUMERIC(20,6) для trade size и float price/metrics. T-35 final-verification сообщает
повторный PASS после A/B/C; её account reducer/payload/equity не является trade ledger.
T-34 t46-impact — плановый документ, его фраза о независимости потоков от worker требует
проверки актуального DI/lifecycle; сама по себе не доказательство выполнения LD-сценариев.

Завершён проход всех 23 финальных REQ T-34, HAPPY.1–10, EDGE.1–13, LD.1–5, ERR.1–6 и
существенных CON; полный split и обратные ссылки находятся в MIG-009. Кандидат после сверки:
9 REQ/9 AC/1 CON, 10 ограничений; GAP-TRADES-001…005 RECORDED.

Дополнительные результаты финального прохода:

- Обычный insert retry получает defaults 4/300ms/8s через RecoveryConfig и SetTradeRecoveryBudget;
  задержки 300/600/1200ms. Нет DB transient classifier: non-identity insert errors повторяются.
  Ранний orphan replay имеет отдельную попытку без обычного retry/fatal callback. Не смешаны
  production catch-up single read, legacy brokerretry и собственный insert loop.
- Terminal close вызывает recalc с escalate=false. Все trades до close → metrics рассчитаны,
  volume mismatch не проверен; duplicate не повторяет пересчёт. GAP-004 отделён от ошибки
  insert/recalc GAP-001 и неверного denominator GAP-002.
- Coarse re-arm и multi-close уже признаны T-34 fixes §9.7, FIFO отложен §8.6. Replay recheck T-65
  не даёт FIFO. Производная классификация только на recalc принята §8.9. CON decimal price
  противоречит финальному R4.1/DDL; GAP-005 сохраняет устаревшие нормативные копии.
- DI создаёт process TradeStreamHandler(book); Facade.Stop только UnregisterRobot. Stream Start/Stop
  принадлежат процессу. TRADES-009 ограничен допустимой attribution/живым процессом/доставкой;
  ни lossless delivery, ни финансовая repair-гарантия из этого не выводятся.
- Git B поиск всех callers recalcPosition/UpdatePositionMetrics/ApplyTrade/ReconcileFromTrades
  в internal/cmd, с исключением только *_test.go, подтвердил два production recalc triggers.
  Legacy ReconcileFromTrades не вызывается production; snapshots обычного recovery применяются
  поэлементно, ранее записанные trades не откатываются при поздней ошибке.
- DDL T-34 и T-63 сохраняют trade.size NUMERIC(20,6), добавляют account/identity, не переводят
  price/metrics в decimal. UpdatePositionMetrics не трогает pnl/commission/open_price/close_price.
- T-39 ранний final-verification имеет MAJOR, phase-7 сообщает corrections. Это handoff
  observability с историей, не повторный PASS всей задачи T-39. T-35 account/payload state
  не выдаётся за trade ledger. T-53 остаётся будущим proposal на B.

Смысловые AC сверены по ветвям кода и формулам: exact/refused replay; новый insert/ошибка recalc;
lock release/recheck; closed vs open; current-ref classification; VWAP/NULL/side; known fill
и mismatch; held-only coverage; order-based size; process consumer после worker stop.
Все существенные исключения имеют L/GAP либо явного владельца соседнего этапа. Неисследованной
локальной обязанности trades, блокирующей перенос на B, не осталось; handoffs проверяются соседями.
Go tests/race/build/БД/network/broker не запускались. Проверка на T и публикация норм впереди.
