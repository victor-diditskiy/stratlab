package supervisor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

// TestStrategyFactory_DefaultEmpty — дефолтная фабрика ПУСТА: типы регистрируются на этапе проводки
// (wireStrategyFactory) и в тестах; unknown-тип по умолчанию → ошибка (AC-ERR.8).
func TestStrategyFactory_DefaultEmpty(t *testing.T) {
	require.True(t, trading_robot.IsSupportedStrategyType(string(StrategyFuturesUniversalClassic)))
	f := newStrategyFactory()

	require.Empty(t, f.Types(), "дефолтная фабрика не содержит конструкторов до регистрации в проводке")
	_, err := f.Create(StrategyFuturesUniversalClassic, &store.Robot{ID: "r1"}, "run-1")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown or unregistered strategy type")
}

// TestStrategyFactory_CreateUnknown — неизвестный тип → ошибка (fail-fast), НЕ паника (AC-ERR.8).
func TestStrategyFactory_CreateUnknown(t *testing.T) {
	f := newStrategyFactory()

	_, err := f.Create(StrategyType("NonExistent"), &store.Robot{ID: "r1"}, "run-1")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown or unregistered strategy type")
}

// TestStrategyFactory_CreateKnown — зарегистрированный тип создаёт стратегию, получая per-run контекст
// (robot + runID): реальная проводка (wireStrategyFactory) и фейковая регистрация одинаково передают
// контекст конструктору.
func TestStrategyFactory_CreateKnown(t *testing.T) {
	f := newStrategyFactory()
	robot := &store.Robot{ID: "r1"}
	runID := "run-1"

	var gotRobot *store.Robot
	var gotRunID string
	fake := &fakeStrategy{}
	require.NoError(t, f.Register(StrategyFuturesUniversalClassic, func(r *store.Robot, id string) (engine.Strategy, error) {
		gotRobot, gotRunID = r, id
		return fake, nil
	}))

	got, err := f.Create(StrategyFuturesUniversalClassic, robot, runID)
	require.NoError(t, err)
	require.Same(t, fake, got)
	require.Same(t, robot, gotRobot, "конструктор получает робота")
	require.Equal(t, runID, gotRunID, "конструктор получает runID")
}

// TestStrategyFactory_RegisterDup — повторная регистрация того же типа — ошибка, а не тихая перезапись.
func TestStrategyFactory_RegisterDup(t *testing.T) {
	f := newStrategyFactory()
	require.NoError(t, f.Register(StrategyFuturesUniversalClassic, func(*store.Robot, string) (engine.Strategy, error) { return nil, nil }))
	require.Error(t, f.Register(StrategyFuturesUniversalClassic, func(*store.Robot, string) (engine.Strategy, error) { return nil, nil }))
}

// TestStrategyFactory_RegisterAndCreate — механика маппинга: Register нового типа + Create отдаёт
// стратегию (конструктор-заглушка без зависимостей).
func TestStrategyFactory_RegisterAndCreate(t *testing.T) {
	f := newStrategyFactory()

	fake := &fakeStrategy{}
	require.NoError(t, f.Register(StrategyType("Fake"), func(*store.Robot, string) (engine.Strategy, error) { return fake, nil }))

	got, err := f.Create(StrategyType("Fake"), &store.Robot{ID: "r1"}, "run-1")
	require.NoError(t, err)
	require.Same(t, fake, got)
	require.ElementsMatch(t, []StrategyType{StrategyType("Fake")}, f.Types())
}

// fakeStrategy — минимальная реализация engine.Strategy для проверки маппинга (без зависимостей).
type fakeStrategy struct{}

func (fakeStrategy) Name() string { return "fake" }

func (fakeStrategy) WarmUp(context.Context, *engine.PriceHistory, time.Time) error {
	return nil
}

func (fakeStrategy) HandleCandle(context.Context, *engine.PriceHistory, *store.PriceCandle, *store.FinamPosition, bool) error {
	return nil
}

var _ engine.Strategy = fakeStrategy{}
