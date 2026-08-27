package engine

import (
	"context"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// PositionRestorer — стратегия, поддерживающая восстановление открытой позиции (R3.4, AC-HAPPY.10/11).
// Движок/оркестратор внедряет восстановленное открытое состояние до старта торговли,
// чтобы повторное открытие (openOrder == nil) не происходило.
type PositionRestorer interface {
	// RestorePosition внедряет восстановленную открытую позицию в стратегию.
	RestorePosition(ctx context.Context, order *orders.Order, state *orders.OrderState) error
}

// RestoreOpenPositions загружает открытые позиции робота из БД и внедряет их в стратегию через
// PositionRestorer. Возвращает число восстановленных позиций.
// Чистый старт без открытых позиций → 0, nil (AC-EDGE.1). Ошибку загрузки/инжекции пробрасывает
// как фатальную (AC-ERR.4): решение об остановке принимает вызывающий (оркестратор).
func RestoreOpenPositions(ctx context.Context, positions *store.PositionStore, robotID string, strategy Strategy) (int, error) {
	restorer, ok := strategy.(PositionRestorer)
	if !ok {
		// Стратегия не поддерживает восстановление — ничего не делаем.
		return 0, nil
	}

	open, err := positions.GetOpenPositionsByRobot(ctx, robotID)
	if err != nil {
		return 0, errors.Wrap(err, "failed to load open positions for recovery")
	}

	restored := 0
	for _, p := range open {
		order, state := posToOrder(p)
		if err := restorer.RestorePosition(ctx, order, state); err != nil {
			return 0, errors.Wrapf(err, "failed to restore position for symbol %s", p.Symbol)
		}
		restored++
	}
	return restored, nil
}

// posToOrder восстанавливает вид ордера/состояния из сохранённой позиции (R3.4).
// Достаточно для возобновления внутреннего состояния стратегии (сторона, id, время).
func posToOrder(p *store.FinamPosition) (*orders.Order, *orders.OrderState) {
	var side v1.Side
	switch p.Side {
	case "BUY":
		side = v1.Side_SIDE_BUY
	case "SELL":
		side = v1.Side_SIDE_SELL
	}
	order := &orders.Order{Side: side, Symbol: p.Symbol}

	state := &orders.OrderState{TransactAt: timestamppb.New(p.OpenedAt)}
	if p.OpenOrderID != nil {
		state.OrderId = *p.OpenOrderID
	}
	return order, state
}
