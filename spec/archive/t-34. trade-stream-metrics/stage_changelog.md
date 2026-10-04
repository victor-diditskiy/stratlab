# stage_changelog — spec/t-34. trade-stream-metrics

Отслеживание прогресса по этапам (см. `.claude/promts/task_flow.md`).

| Шаг | Этап | Промпт | Статус | Примечание |
|---|---|---|---|---|
| 1 | Выбор задачи | — | done | задача t-34, proposal проработан и отрецензирован |
| 2.1 | Документация: proposal → requirements | 00-proposal-to-requirements.md | **done** | proposal приведён к «Ревизии 3»; requirements.md пересобран под неё (order_id/comment, ленивая классификация, только агрегат-проскальзывание) |
| 2.2 | Документация: requirements → AC | 01-requirements-to-acceptance-criteria.md | **done** | acceptance_criteria.md: AC-HAPPY (1-9), AC-EDGE (1-12), AC-ERR (1-5); тесты с реальной БД |
| 2.3 | Документация: архитектура/ограничения | 02-architect-constraints.md | **done** | constraints.md: дельта (атрибуция order_id/metka, 2 точки recalc, per-position мутекс, universal_classic, store без FK/без price) |
| 3 | Верификация | 03-verification.md | **done** | ГОТОВО К РЕАЛИЗАЦИИ; 0 блокеров, 1 важная (источник SubscribeTrades в локальном клиенте не подтверждён), 2 минора (знак slippage, механизм per-position мутекса). Подробности в verification.md |
| 4 | Построение плана | 04-task-list.md | **done** | plan.yaml: 6 фаз, 18 задач (миграция/store → трейд-лента → сигнал → ApplyTrade ядро → recovery → DI+e2e+docs+метрики) |
| 5 | Реализация | 05-task-execution.md | **in_progress** | Фазы 0 и 1 завершены: task-0.1, 0.2 (блоком), 0.3, 1.1, 1.2, 1.3 ✅. **Фаза 2 завершена**: task-2.1, 2.2, 2.3, 2.4 ✅ (TradeEvent, TradeStreamProvider, RealTradeStreaming, SubscribeTrades). Открытые пункты verification закрыты: стрим-метод существует; SubscribeTrades — OrdersService (не AccountsService, как в плане) — подтверждено по proto. checkpoint_phase-2.yaml создан. **Фаза 3 завершена**: task-3.1, 3.2 ✅ (close-цена свечи в сигнале universal_classic; signal_entry_price+size при создании позиции, signal_exit_price на принятом close-сигнале после гейтов, size>0 единственный вход). checkpoint_phase-3.yaml создан. **Фаза 4 завершена**: task-4.1..4.5 ✅ (ApplyTrade — атрибуция order_id→метка, вставка идемпотентно по trade_id, пер-позиционный пересчёт агрегатов, ClosePosition без метрик + эскалация рассинхрона на догоне, per-position сериализация двух лент). checkpoint_phase-4.yaml создан. **Фаза 5 завершена**: task-5.0, 5.1 ✅ (brokerretry — вынос общего ретрая; ReconcileFromTrades — bounded-ретрай GetTrades через brokerretry.Retry, применение тем же ApplyTrade путём, нефатальная деградация AC-ERR.2, метрики trading_trade_recovery_{retried_total,duration_seconds}). checkpoint_phase-5.yaml создан. **Фаза 6 завершена**: task-6.1..6.4 ✅ (DI-сборка TradeStreamProvider/провязка трейд-сторов книги + стартовый ReconcileFromTrades; сквозной e2e TestE2E_TradeLens_FullFlow на реальной БД — единый автор метрик, NULL-семантика, догон; docs/ под трейд-ленту; метрики торгового ленса trading_trade_lens_* + readiness TradeStreamOK/TradeLensOK). checkpoint_phase-6.yaml создан. **Фаза 7 завершена**: task-7.1..7.6 ✅ (last-day t-46: код потоков НЕ менялся; тесты-подтверждения D1/D4/D5 на реальной БД — финализация трейда после Stop воркера, сиг_exit_price форс-закрытия, no-op лент при lastDayGate; D2/D6 уже в спеке (треб.22/AC-LD.4); D3 — параметрическая проверка, grace → T-38/T-39). checkpoint_phase-7.yaml создан. **Фаза 8 (доработки) завершена**: task-8.1..8.7 ✅ (гибридная эскалация AC-ERR.1→стоп / AC-ERR.6→readiness, re-arm TradeStreamOK/TradeLensOK, bounded-ретрай персиста, gauge-Set-семантика unclassified/unconverged/partial_entry, trade_lag на применяющем пути, recovery-параметры в конфиг, housekeeping FindByOrderID). checkpoint_phase-8.yaml создан. **Фаза 9 (повторный аудит 2026-09-26) завершена**: закрыты IMPORTANT/MINOR повторного gap-аудита (unclassified→число, profit-бакеты, partial_transition, ctx.Done, тесты AC-EDGE.7/1/2/4/12, уточнение §8.3, задокументированы ограничения) — решение владельца «полный пакет»; checkpoint_phase-9.yaml создан; final-verification.md снабжён заметкой об актуальности. Далее — актуализированная финальная верификация (шаг 6 в task_flow) |
| 6 | Финальная верификация | 06-final-verification.md | pending | — |
| 7 | Доработки | 07-fixes-and-updates.md | **done** | закрыты все 4 расхождения финальной верификации: §7-имена метрик + robot/symbol-лейблы + recovery-счётчики + queue_depth; readiness-деградация TradeStreamOK/TradeLensOK (Доработка 4); эскалация AC-ERR.1/6 (SetOnCriticalTrade → readiness + CRITICAL); починен DB-тест TestDB_ApplyTrade_RecalcPersist (VWAP 100.6, доставка close_order_id). Сборка/тесты зелёные (кроме pre-existing флака LoadHeld) |

## Контекст (из ревью/решений пользователя)

- Единый автор метрик — трейд-лента; `ClosePosition` метрик НЕ пишет (убрать close_price/commission/pnl из
  записи и сигнатуры). Проверено: иных SQL-писателей pnl/close_price/commission нет.
- `size` — положительная магнитуда (направление по `Side`), определяется до `draft`, сохраняется при
  создании позиции.
- `profit` домножается на фактически исполненный объём выхода (`qty_filled`), не на `size`; при частичном
  закрытии «отстаёт» (норма).
- slippage = 0 при лимитке==исполн.==сигнал — норма.
- `signal_exit_price` при `RevertClosing` не очищается — расхождение само по себе сигнал.
- `close_price` убирается из `finam_positions`; `pnl→profit` аддитивная миграция (pnl сразу НЕ удалять).
- Лог «чужих» сделок — намеренный сигнал, out of scope.
- Зависимость восстановления исполнений от **T-38/T-39** (позиционная сверка), §13.4/§14.
- Открытые проверки у брокера: окно `AccountsService.Trades` (D1), `AccountTrade.OrderId`/`Comment` (D2).
- **(Ревизия 3, эта сессия)** Атрибуция: приоритет `order_id` (локальная `finam_orders`), фолбэк — метка `Comment`;
  каскад, не «или—или». Классификация вход/выход — по связи `order_id` ↔ `open/close_order_id`; `Side` в
  атрибуции/классификации не участвует.
- **(Ревизия 3)** Ленивая **производная** классификация (не хранится, вычисляется на пересчёте). Пока связи с
  заявкой нет — трейд **неклассифицирован**: только сохраняется, в метрики **и в позиционную сверку** не входит.
- **(Ревизия 3)** Проскальзывание — **только на уровне позиции** (entry/exit VWAP vs сигнал); per-trade данные в
  `finam_trades` для справки, per-trade проскальзывание не рассчитывается.
- **(Ревизия 3)** Цена сигнала = **close-цена свечи, на которой стратегия отправила сигнал** (вход/выход).
  Заявки рыночные → цена сигнала **в заявку не передаётся**; `finam_orders.price` не заполняется. Охват — только
  `universal_classic`.
- **(Ревизия 3)** **Две точки пересчёта**: (а) сохранение трейда при уже закрытой позиции (догон), (б) переход
  в `closed` (`ClosePosition`). Пока позиция не закрыта, агрегаты не поддерживаются (NULL — норма,
  NULL-семантика задана; `draft→failed` без филлов — корректный вход).
- **(Ревизия 3)** `size` ↔ объём открывающей заявки (`ComputePositionSize`), `size<=0` — отказ открытия.
  Индекс по `position_id` в `finam_trades`. Восстановление `AccountsService.Trades`: параметры/пагинацию проверить.
- **(Ревизия 3)** Рассинхрон объёмов при терминальном закрытии: на точке (б) `ClosePosition` сверять по трейдам
  `Σ size(открывающей) == Σ size(закрывающей)` (эквивалент `open_order.filled == close_order.quantity`);
  рассинхрон → ERROR + критическая эскалация (не тихий реверт в open / молчаливое закрытие). Треб. 19, §13.3.
  Неэскалировать, пока трейды закрывающей не доехали (две независимые ленты) → корнер вынесен в отложенную
  задачу (proposal §15; связь с T-38/T-39).
- **(Ревизия 3)** Вариант (а): простановка связи (`MarkOpen`/`MarkClosing`/`SetCloseOrderID`/`SetPositionID`) —
  **классификационный проход БЕЗ записи агрегатов**; агрегаты пишутся только на точках пересчёта → §7, AC-EDGE.1.
- **(Ревизия 3)** Эскалация при рассинхроне объёмов **заменяет** тихий реверт-в-open частичного закрытия
  (вход != выход → ERROR + критическая эскалация); вход != size (част. вход) — WARN, не эскалация. AC-EDGE.5/AC-ERR.6.
- **(Ревизия 3)** `size` (позиция) и `finam_orders.quantity` (заявка) — разное назначение, не дубликаты: объём
  открывающей из `size`, закрывающая может иметь иной `quantity`. Отложено: при отправке close-ордера отменять
  частично исполненную открывающую заявку (proposal §15 / requirements «Отложенные задачи»).
