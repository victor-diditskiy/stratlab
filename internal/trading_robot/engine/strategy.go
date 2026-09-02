package engine

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Strategy — стратегия робота. НЕ владеет позицией (gap_1, треб. 14): движок подтягивает
// позицию из position.Manager и передаёт её в HandleCandle (треб. 18, AC-EDGE.4). position
// == nil — позиция отсутствует/в draft; != nil (status=open) — есть открытая позиция.
type Strategy interface {
	Name() string
	HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle, position *store.FinamPosition, cachedCandle bool) error
}
