package attribution

import (
	"context"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
)

// Ключ недоступен вызывающим: разрешение выдаёт только победитель attribution CAS.
type guardedApplyKey struct{}

// IsGuardedApply разрешает ровно переданное resolver событие, без рекурсивного CAS.
func IsGuardedApply(ctx context.Context, event *events.TradeEvent) bool {
	approved, ok := ctx.Value(guardedApplyKey{}).(*events.TradeEvent)
	return ok && approved != nil && approved == event
}
