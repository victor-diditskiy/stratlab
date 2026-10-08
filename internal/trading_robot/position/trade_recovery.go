// trade_recovery.go — восстановление исполнений счёта после рестарта (t-34, task-5.1/AC-HAPPY.9/10,
// AC-ERR.2; треб. 9, §9). Аналог fallback GetOrders (ReconcileFromOrders) для трейд-ленты: когда позиция
// открыта/закрыта, а исполнения не были обработаны (сделки пришли/потерялись между реконнектами), мы
// ОДИН раз на процесс (sync.Once) тянем трейды счёта (GetTrades) и применяем их ТОЙ ЖЕ идемпотентной
// логикой live-пути (ApplyTrade): атрибуция отсеивает сторонние, дедуп по trade_id не дублирует,
// агрегаты закрытых позиций пересчитываются на точке «сохранение трейда при закрытой позиции».
//
// Прод-провязка источника (адаптер над client.AccountService.GetTrades + конвертация AccountTrade →
// TradeEvent) — фаза 6 (DI); без неё метод — no-op (нефатально).
package position

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/brokerretry"
)

// Окно терпения восстановления исполнений: bounded-ретрай GetTrades ~4 попытки, base 300ms→×2, cap 8s
// (Доработка 3): recovery_retry_budget ≤ grace, где grace — бюджет догона позиционной сверки (T-38/T-39,
// ещё не реализован). Сейчас бюджет — константы-единственный-источник; при T-38/T-39 вынести в конфиг
// раздела recovery и связать с grace.
const (
	tradeRecoveryMaxAttempts = 4
	tradeRecoveryBackoffBase = 300 * time.Millisecond
	tradeRecoveryBackoffCap  = 8 * time.Second
)

// ReconcileFromTrades восстанавливает исполнения счёта (t-34, task-5.1, AC-HAPPY.9): одноразовый pull
// трейдов счёта (GetTrades, обёрнут в общий brokerretry.Retry — bounded-окно, AC-HAPPY.10), применение
// через ApplyTrade (отсев сторонних, дедуп по trade_id, пересчёт закрытых — тот же путь, что live),
// атрибуция ретраируемых попыток в торговую наблюдаемость (trading_trade_recovery_{retried_total,
// duration_seconds}, AC-HAPPY.10).
//
// Поведение при сбое НЕ фатально (AC-ERR.2): транзиентный флап ретраится в окне; после исчерпания окна
// метод возвращает последнюю ошибку — вызывающий ЛОГирует и продолжает live-обработку (деградация до
// частичных/NULL агрегатов через позиционную сверку T-38/T-39, робот НЕ останавливается). Ошибку
// применённого трейда (AC-ERR.1/6) возвращает как есть — выше по цепочке решается о критичности.
func (b *PositionBook) ReconcileFromTrades(ctx context.Context, accountID string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	reader, rec := b.tradesBrokerOrNil()
	if reader == nil {
		// Источник не провязан (фаза 6) — восстановление не запущено, нефатально.
		return nil
	}
	var err error
	b.tradeRecoveryOnce.Do(func() {
		err = b.reconcileFromTradesOnce(ctx, accountID, reader, rec)
	})
	return err
}

// ReconcileFromTradesForCatchUp выполняет один read/apply проход без legacy sync.Once.
// Координатор счёта владеет дедупликацией и общим generation key.
func (b *PositionBook) ReconcileFromTradesForCatchUp(ctx context.Context, accountID string) (bool, error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return false, &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	if accountID != b.accountID {
		return false, &ReconciliationError{Stage: ReconciliationApply,
			Err: errors.Errorf("trade catch-up account %q does not match position book account %q", accountID, b.accountID)}
	}
	reader, rec := b.tradesBrokerOrNil()
	if reader == nil {
		return false, &ReconciliationError{Stage: ReconciliationRead, Err: errors.New("trade recovery source is not configured")}
	}
	if err := b.reconcileFromTrades(ctx, accountID, reader, rec, false); err != nil {
		return false, err
	}
	return b.tradeCatchUpCoverage(ctx)
}

// tradeCatchUpCoverage сверяет уже применённые трейды с фактическими исполнениями
// каждой известной заявки удерживаемых позиций. Размер позиции здесь не заменяет fill:
// частичное исполнение открытия допустимо по t-34, но trades должны покрыть именно его.
func (b *PositionBook) tradeCatchUpCoverage(ctx context.Context) (bool, error) {
	positionReader, ok := b.positions.(accountHeldPositionsReader)
	if !ok {
		return false, errors.New("account-wide held-position reader is not configured")
	}
	tradeStore, err := b.tradeStore()
	if err != nil {
		return false, errors.Wrap(err, "read trade catch-up coverage")
	}
	positions, err := positionReader.GetHeldPositionsByAccount(ctx)
	if err != nil {
		return false, errors.Wrap(err, "list held positions for trade coverage")
	}
	for _, position := range positions {
		if position == nil || position.ID == "" {
			return false, nil
		}
		orders, err := b.localOrders.ListKnownOrders(ctx, position.ID)
		if err != nil {
			return false, errors.Wrapf(err, "list known orders for trade coverage position %s", position.ID)
		}
		if len(orders) == 0 {
			return false, nil
		}
		trades, err := tradeStore.FindByPositionID(ctx, position.ID)
		if err != nil {
			return false, errors.Wrapf(err, "list trades for trade coverage position %s", position.ID)
		}
		for _, order := range orders {
			filledKnown := order.ObservedFilledQuantity.Present
			if order.Payload != nil && order.Payload.FilledQuantityPresent {
				filledKnown = true
			}
			if !filledKnown {
				return false, nil
			}
			filled := knownOrderFill(order)
			identityID := order.Ref.IdentityID
			if identityID == uuid.Nil {
				return false, nil
			}
			var orderID *string
			if order.Ref.OrderID != "" {
				orderID = &order.Ref.OrderID
			}
			sum := decimal.Zero
			for _, trade := range trades {
				if tradeMatchesKnownOrder(trade, orderID, identityID) {
					sum = sum.Add(trade.Size)
				}
			}
			tolerance := filled.Mul(decimal.RequireFromString(syncTolerance))
			if sum.Sub(filled).Abs().GreaterThan(tolerance) {
				return false, nil
			}
		}
	}
	return true, nil
}

func tradeMatchesKnownOrder(trade *store.FinamTrade, orderID *string, identityID uuid.UUID) bool {
	if trade == nil {
		return false
	}
	if trade.OrderIdentityID != nil {
		return *trade.OrderIdentityID == identityID
	}
	return orderID != nil && trade.OrderID == *orderID
}

// reconcileFromTradesOnce — реализация одноразового восстановления (см. ReconcileFromTrades).
func (b *PositionBook) reconcileFromTradesOnce(ctx context.Context, accountID string, reader tradesReader, rec tradeRecoveryMetrics) error {
	return b.reconcileFromTrades(ctx, accountID, reader, rec, true)
}

func (b *PositionBook) reconcileFromTrades(ctx context.Context, accountID string, reader tradesReader, rec tradeRecoveryMetrics, retry bool) error {
	logger := b.logger
	if logger == nil {
		logger = zap.NewNop()
	}

	// Ретрай GetTrades в bounded-окне (AC-HAPPY.10). Счётчик попыток — для метрики retried_total
	// (ретраируемые попытки = вызовы сверх первого, выполненные после транзиентного сбоя).
	// (t-34/8.6): бюджет из конфига recovery (SetTradeRecoveryBudget), дефолты пакета при 0.
	attempts, base, cap := b.tradeRecoveryBudgetOrDef()
	start := time.Now()
	var calls int32
	var trades []*events.TradeEvent
	var err error
	if retry {
		trades, err = brokerretry.Retry(ctx, logger, nil, "reconcile trades", attempts, base, cap,
			func(c context.Context) ([]*events.TradeEvent, error) {
				atomic.AddInt32(&calls, 1)
				return reader.GetTrades(c, accountID)
			})
	} else {
		atomic.AddInt32(&calls, 1)
		trades, err = reader.GetTrades(ctx, accountID)
	}
	rec.TradeRecoveryObserve(time.Since(start).Seconds())
	if retried := int(atomic.LoadInt32(&calls)) - 1; retried > 0 {
		rec.TradeRecoveryRetried(retried)
	}
	if err != nil {
		// AC-ERR.2: персистентный флап после bounded-ретрая — нефатальная деградация (ERROR, НЕ критическая
		// остановка). Ошибка возвращается вызывающему для лога; live-обработка продолжается. Фиксируем
		// failed-проход (trading_trade_recovery_errors_total, §7).
		rec.TradeRecoveryFailed()
		logger.Error("trade recovery failed after retry budget; degraded until position convergence (T-38/T-39)",
			zap.String("account_id", accountID), zap.Error(err))
		return &ReconciliationError{Stage: ReconciliationRead, Err: err}
	}

	// Применение тем же путём, что live-стрим сделок (AC-HAPPY.9): атрибуция отсеивает трейды не наших
	// позиций, идемпотентность по trade_id исключает дубли, агрегаты закрытых позиций пересчитываются
	// внутри ApplyTrade (точка «сохранение трейда при закрытой позиции»). Никакой отдельной записи/агрегации
	// при recovery нет — результат сходится к live-эквиваленту. Каждый применённый трейд здесь — «догон
	// после рестарта» (trading_trade_recovery_replayed_total, §7).
	applied := 0
	var refusal error
	for _, ev := range trades {
		if ev == nil {
			if refusal == nil {
				refusal = errors.New("recovered trade event is missing")
			}
			continue
		}
		if ev.AccountID == "" || ev.AccountID != b.accountID {
			rec.TradeRecoveryFailed()
			return &ReconciliationError{Stage: ReconciliationApply, Err: errors.Errorf("recovered trade account %q does not match book account %q", ev.AccountID, b.accountID)}
		}
		inserted, unattributed, aerr := b.applyTradeOutcomeClassified(ctx, ev)
		if unattributed {
			if refusal == nil {
				refusal = errors.Errorf("recovered trade %q could not be attributed to a known position", ev.TradeID)
			}
			continue
		}
		if aerr != nil {
			if isIdentityRefusal(aerr) {
				if refusal == nil {
					refusal = aerr
				}
				logger.Warn("trade recovery identity refused", zap.String("account_id", accountID), zap.Error(aerr))
				continue
			}
			rec.TradeRecoveryFailed()
			return &ReconciliationError{Stage: ReconciliationApply, Err: aerr} // критический персист трейда (AC-ERR.1) / рассинхрон после сходимости (AC-ERR.6)
		}
		if inserted {
			applied++
			rec.TradeRecoveryReplayed()
		}
	}
	logger.Info("trade recovery applied", zap.String("account_id", accountID),
		zap.Int("fetched", len(trades)), zap.Int("applied", applied))
	if refusal != nil {
		rec.TradeRecoveryFailed()
		return &ReconciliationError{Stage: ReconciliationApply, Err: refusal}
	}
	rec.TradeRecoveryFinished()
	return nil
}
