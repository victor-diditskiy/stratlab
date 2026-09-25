package engine

import (
	"context"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Strategy — стратегия робота. НЕ владеет позицией (gap_1, треб. 14): движок подтягивает
// позицию из position.Manager и передаёт её в HandleCandle (треб. 18, AC-EDGE.4). position
// == nil — позиция отсутствует/в draft; != nil (status=open) — есть открытая позиция.
type Strategy interface {
	Name() string
	HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle, position *store.FinamPosition, cachedCandle bool) error
	// WarmUp прогревает вычислительный стейт стратегии (окна SMA, koef) из истории до прихода live-свечей.
	// Вызывается движком один раз на старте Run, после загрузки истории и получения брокерского времени.
	// now — брокерское время (для фильтра актуального дня). Ошибка нефатальна для движка: HandleCandle
	// пересчитает стейт на live-свечах (t-41, треб. 1/2).
	WarmUp(ctx context.Context, history *PriceHistory, now time.Time) error
}
