// book_recovery_confirm_test.go — подавление повторного info-подтверждения held-позиции фоновой
// сверкой (t-42, баг №4, task-3.1, AC-EDGE.4/5): restoreKeptHeld пишет info только при изменении
// статуса ИЛИ filled_quantity; повтор того же состояния — тихо. Spy-core считает info-сообщения.
package position

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// countingInfoCore — spy zapcore.Core: счётчик info-сообщений по тексту (для юнит-проверки
// подавления повторного info-лога сверки, t-42 task-3.1).
type countingInfoCore struct {
	zapcore.LevelEnabler
	mu  sync.Mutex
	nfo map[string]int
}

func newCountingInfoCore() *countingInfoCore {
	return &countingInfoCore{LevelEnabler: zapcore.InfoLevel, nfo: map[string]int{}}
}

func (c *countingInfoCore) With([]zapcore.Field) zapcore.Core { return c }
func (c *countingInfoCore) Sync() error                       { return nil }
func (c *countingInfoCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}
func (c *countingInfoCore) Write(ent zapcore.Entry, _ []zapcore.Field) error {
	if ent.Level >= zapcore.InfoLevel {
		c.mu.Lock()
		c.nfo[ent.Message]++
		c.mu.Unlock()
	}
	return nil
}
func (c *countingInfoCore) count(msg string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.nfo[msg]
}

// newKeptHeldSpied собирает сегмент со spy-core на уровне info.
func newKeptHeldSpied(t *testing.T) (*bookSegment, *fakePositions, *fakeLocalOrders, *countingInfoCore) {
	t.Helper()
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	core := newCountingInfoCore()
	logger := zap.New(core)
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, logger)
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg, positions, lo, core
}

const keptHeldInfoMsg = "restore: open position kept held (no broker evidence of close)"

// TestRestoreKeptHeld_InfoSuppressedOnRepeat — AC-EDGE.5: повторное подтверждение того же состояния
// (status+filled не изменились) НЕ пишет info (баг №4: спам каждые 30с/1мин).
func TestRestoreKeptHeld_InfoSuppressedOnRepeat(t *testing.T) {
	seg, positions, lo, spy := newKeptHeldSpied(t)
	ctx := context.Background()
	p := createPosition(t, positions, seg, store.PositionStatusOpen)
	lo.addOrderFilled(p.ID, "o-open", "BUY", 5)

	require.NoError(t, seg.restoreKeptHeld(ctx, p)) // первый тик — подтверждение (info)
	require.NoError(t, seg.restoreKeptHeld(ctx, p)) // повтор того же состояния — без info

	require.Equal(t, 1, spy.count(keptHeldInfoMsg), "повтора того же статуса+filled info не пишет (AC-EDGE.5)")
}

// TestRestoreKeptHeld_InfoOnFilledChanged — AC-EDGE.4: изменение только заполненного объёма
// (status тот же) считается изменением → info выходит.
func TestRestoreKeptHeld_InfoOnFilledChanged(t *testing.T) {
	seg, positions, lo, spy := newKeptHeldSpied(t)
	ctx := context.Background()
	p := createPosition(t, positions, seg, store.PositionStatusOpen)
	lo.addOrderFilled(p.ID, "o-open", "BUY", 5)

	require.NoError(t, seg.restoreKeptHeld(ctx, p)) // info (filled=5)
	lo.addOrderFilled(p.ID, "o-open2", "BUY", 8)    // открывающая дозаполнена → filled изменился

	require.NoError(t, seg.restoreKeptHeld(ctx, p))

	require.Equal(t, 2, spy.count(keptHeldInfoMsg), "изменение filled_quantity даёт info (AC-EDGE.4)")
}
