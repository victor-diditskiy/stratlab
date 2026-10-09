# ST-RISK — смысловая сверка

B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, проверка исполнителем.

1. Прочитаны risk.go/risk_test.go полностью, production DI construction и единственный
   ComputePositionSize caller. Fixed decimal Size=4; входы и ctx не используются, I/O отсутствует.
2. OnOpenSignal устанавливает pending перед sizing; error/sign<=0 очищают pending без draft,
   положительный decimal переносится в draft/request. T-34 перенесла вычисление до draft,
   поэтому старое T-32 opening→failed здесь заменено согласованным более поздним порядком.
   docs/robot/risk-management.md ещё показывает MarkFailed — устаревшее описание, не новый writer.
3. Close читает fillBreakdown и не вызывает RiskManager. Formula ownership → MIG-009,
   state/guards → MIG-011. Наличие Fixed Size не меняет существующий остаток позиции.
4. T-32 п.1…7 и все risk AC (HAPPY.1/2, EDGE.1…4, ERR.1) сопоставлены.
   Decimal T-34 заменяет int64; default1→4 не найден в requirements — GAP-RISK-001.
   Hints price/equity не подключены — GAP-RISK-002; T-62 уже признаёт этот предел.
5. Поиск CheckAndReserve/reservation/risk_policy/InstrumentRiskSpec в runtime/SQL B не дал
   реализации. Production DI подтверждает placeholder, а T-36/59/62 явно PROPOSAL/BACKLOG.
   AccountState margin/equity используются reducer/gauges, не admission. Нет оснований
   объявить atomic capacity, fresh pricing, policy limits или reservation accounting готовыми.
6. T-33 proposal на B пуст; активные постановки нынешнего main (включая T-38/T-72) не подменяют B.
   Предлагаемый T-62 evaluator и T-36 policy относятся одному risk-домену, не создают вторых owners.
7. Scope — managed DI/PositionBook. Отдельные offline/legacy direct placements не проходят
   этот sizing автоматически; их поведение передаётся ST-OFFLINE/ST-LIVE-STRATEGIES/ST-INTERFACES.

Вывод: 3 REQ/AC, 1 CON, 3 ограничения; 2 GAP RECORDED. Полнота локального описания B установлена
по implementation/caller graph, а не по именам будущих задач. runtime Go/DB/network NOT_RUN.
Existing tests прочитаны как source oracle; их запуск/исторический PASS не присвоен миграции.
