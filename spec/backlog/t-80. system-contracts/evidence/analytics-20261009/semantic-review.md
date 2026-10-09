# ST-ANALYTICS — смысловой разбор B

MIG-015/task-16.1, snapshot `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
81 исходный текст сохранён; runtime/БД/HTTP не запускались.

## Прямой проход и наблюдения

Полностью прочитаны T-7/9/10 REQ/AC/CON, их stage/checkpoints; оба калькулятора, SMA helper,
SMA/momentum/dividend stores, Planner/Loader/Parser, модели и соответствующие DDL.
T-7 archive противоречив: Q DO UPDATE vs поздний skip; batch10000/Period string в checkpoints
не соответствуют B (8000/int). Первые N дат не имеют N предшественников, поэтому N-1 неточно.
SMA счётчик считает новые подготовленные строки; при batch failure ранний commit возможен,
но счётчик тикера0. UI использует1d/default periods и сохраняет Errors в logs/sma; не приписываем
этот filesystem effect самому калькулятору. Unit TestCalculateSMA вычисляет формулу вручную,
не вызывает SMACalculator/SQL, поэтому не подтверждает DB idempotency.
Momentum universe Акции, grouping теряет tf, formula percent; test HappyPath подтверждает -90
на100/1000, против T-9 ratio0.1. GetExistingKeys не вызывается calculator: CPU пересчёт есть,
SQL insert-ignore защищает строки, Count не RowsAffected. Date parser сохраняет время/offset,
несмотря на comment normalize UTC. Неполная пара допустима по EDGE.2, уточняет FR-1.4.

Dividend Loader: config60s/3,2 года,100ms before и linear1/2/3 sleeps after failures. TUI
ctx timeout180s; sleeps не ctx-aware. Все страницы/pre-save price reads до Save; SQL save
построчный без общей транзакции. Поэтому HTTP fail no-partial подтверждается, SQL rollback нет.
Parser regex class order/quotes, обязательный CutOffDate, optional dates nil; guard7 перед
индексами7/8 может panic. EmptyTable test ожидает error вопреки AC empty slice. parseAmount
не отвергает0, теряет минус; parser invalid row лог не пишет. Quarter string не NULL.
Fixture headers и первая строка показывают6=КупитьДо01.05,7=Реестр04.05,8=Выплата14.05;
parser и HappyPath test закрепляют другой mapping. Не меняем исходный oracle ради теста.
Profit price query [cutoff,cutoff+24h] inclusive/default DESC, поэтому tomorrow может победить;
zero denominator не проверяется. Unknown ticker пропускается до price read. Missing price &0.

## Потребители и другие реализации

Production caller search включает TUI SMA/momentum/dividends, managed live и futures_simple
для общего SMA. Сохранённые momentum читаются MomentumTS по точному datetime range и ratio,
Min/Max относятся к процентам. Dividend backtests используют CutOffDate в датах входа/выхода,
поэтому ошибка mapping влияет на экономический результат; ST-OFFLINE получает этот handoff.
Dividend GetBy sort strings без whitelist; изученные backtests задают константы, внешний путь
не установлен. Broker join без DISTINCT; schema/runtime cardinality не проверялась.
Отдельный cmd/momentum/classic→Store.GetMomentumKoefs→materialized momentum→prices_sma→daily_prices
не заменяется новой momentums таблицей. DDL legacy использует partial windows, проценты round2,
не имеет long0 guard. RefreshViews generic API существует в securities.go, но production caller
по git grep отсутствует (refresh-search.json). Это предел автоматической freshness, не запрет
ручного refresh. Query error в legacy GetMomentumKoefs может panic через defer rows.Close,
rows.Err не проверяется. Study future returns/map не владелец аналитических coefficients:
переданы ST-SCENARIOS. Main с рабочей БД не запускался.

## Итог отбора

8 REQ/AC,1 CON,8 ограничений;11 GAP сохраняют существенные CODE_DIFF/CODE_ONLY.
Прямая и обратная карта MIG-015 связывает все T-7/9/10 обязанности либо с кандидатом, либо
с UI/observability/offline/scenario владельцем. Package paths/имена типов не отдельные вечные
гарантии. T-9/10 historical stages содержат pending fixes, не новый final PASS. Проверка
исполнителем статическая; актуальность B..T остаётся ST-FINAL.
