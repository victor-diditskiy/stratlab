# Восстановление позиции через поиск заявки у брокера

1. grpc.tradeapi.v1.orders.OrdersService/PlaceOrder поддерживает строковое поле comment.
2. При размещении заявки необходимо устанавливать значение robotID:positionID:side
3. При восстановлении позиции в GetPosition нужно проверить наличие связанной заявки через grpc.tradeapi.v1.orders.OrdersService/GetOrders
4. Если заявка есть - обновить статус позиции
5. Если заявки нет, то идти в брокер искать заявки по счету,
6. Парсить комментарий из каждой заявки и сравнивать с position.robot_id и position.id в статусе draft

## Статус (Шаг 6, этап «Планирование»)

Документация обновлена и одобрена: `requirements.md` (`12g`, `26a` переписано, `26g` + enum
`draft/pending/open/closed/failed`), `acceptance_criteria.md` (`AC-HAPPY.17`, `AC-EDGE.15–20`),
`constraints.md` (дельта по всем подсекциям), `verification.md` (Приложение A — включает дополнение
про статус `pending`).

Зафиксированные решения:
- Q1: comment **формируется в Executor** (из `ExecutionRequest`); `OrderPlacer` дополняется методом
  `GetOrders` (сигнатура `PlaceOrder` не меняется; регенерируется mock + `GetOrders`-стаб в
  `filtered_trend_v1` — узкий скоуп-риппл).
- Q2: `opened_at` при restore — из `OrderState.TransactAt`/`AcceptAt`, иначе `now`.
- Q3: пустой `GetOrders` / нет совпадения → откат `draft → failed (restart_aborted)`.
- ВАЖНАЯ-1: терминальные неисполненные статусы заявки → откат `draft → failed` (AC-EDGE.17);
  активная неисполненная (`NEW`/`PARTIALLY_FILLED`) → **статус `pending`** (AC-EDGE.16), стратегия
  по `pending` не открывает и не закрывает новую (AC-EDGE.20).
- ВАЖНАЯ-2: сбой `GetOrders` на старте — критично, стоп робота (AC-EDGE.19).

Следующий этап: **«Изменение плана»** — добавить фазу-доработку в `plan.yaml`.

## Статус (Шаг 6, этап «Выполнение», фаза-10)

Выполнена фаза-10 «Восстановление позиции через поиск заявки у брокера (comment)» (задачи
10.1–10.6, `checkpoint_phase-10.yaml`). Реализовано:

- **task-10.1** — `order_management.OrderPlacer` расширен `PlaceOrderWithComment` и `GetOrders`;
  `executor` формирует comment `robotID:positionID:side` и использует `PlaceOrderWithComment`;
  mock регенерирован; `filtered_trend_v1` дополнен GetOrders-стабом (узкий скоуп-риппл, 12g).
- **task-10.2** — добавлен `PositionStatusPending`; `PositionStore.MarkPending(id, openOrderID)`
  (draft→pending, транзакционно с аудитом); без миграции (VARCHAR без CHECK).
- **task-10.3** — `PM.Restore` переписан на восстановление draft с **локальной заявки по позиции**
  и брокерским подтверждением. Добавлен `OrderStore.GetOrdersByPositionID` (локальные заявки
  `finam_orders`). Для каждой draft СНАЧАЛА `tryRestoreFromLocalOrder` (26a-i, **корнер-кейс**:
  заявка ушла брокеру и сохранена в БД, но `MarkOpen` не успел обновить `status`/`open_order_id` —
  при совпадении направления `FinamOrder.Side == position.Side` позиция поднимается в `open` БЕЗ
  обращения к брокеру, AC-EDGE.21), затем — брокерская сверка: `GetOrders(account)`, разбор comment,
  классификация `classifyOrder` (FILLED/EXECUTED равнозначны «исполнено» — МИНОР-3;
  NEW/PARTIALLY_FILLED→pending; терминальные неисполненные→откат; нет заявки→откат;
  сбой GetOrders→критично, стоп). `GetPosition` возвращает восстановленную pending-позицию
  (не-nil), `onOpenSignal` блокирует повторное открытие по `pending` (26g).
- **task-10.4** — `universal_classic` закрытие только для `position.Status == open` (26g).
- **task-10.5** — `main.go` передаёт адаптер `brokerOrderReader` над `OrderPlacer` + accountID.
- **task-10.6** — тесты: восстановление FILLED→open / NEW→pending (+гейт открытия) /
  CANCELED→откат / нет заявки→откат / сбой GetOrders→стоп / чужой comment→откат; стратегия
  NoCloseForPending/NoCloseForDraft.

Верификация: `go build ./internal/trading_robot/... ./cmd/trading_robot/...` — зелёная;
`go test -race ./internal/trading_robot/...` — ok без гонок; `go vet`/`gofmt` — чисто.
Полный `go build ./...` падает только в untracked pre-existing WIP-пакетах (вне T-21).

Следующий этап: ожидание подтверждения пользователя; при подтверждении — обновить
`stage_changelog.md` записью фазы-10 и, при необходимости, `proposal.md` итоговым статусом.