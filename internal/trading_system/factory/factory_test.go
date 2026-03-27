package trading

import (
	"context"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	mock_trading_system "github.com/victor-diditskiy/finam-downloader/internal/trading_system/mocks"
)

// TestFactory_WithTradingSystem tests the WithTradingSystem method
func TestFactory_WithTradingSystem(t *testing.T) {
	ctrl := gomock.NewController(t)

	t.Run("sets active system when valid name provided", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("valid_system")).AnyTimes()

		factory := NewFactory(mockSystem)

		result, err := factory.WithTradingSystem("valid_system")

		require.NoError(t, err)
		assert.Equal(t, factory, result)
		assert.Equal(t, trading_system.TradingSystemName("valid_system"), factory.activeSystem)
	})

	t.Run("returns error when system name not found", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("existing_system")).AnyTimes()

		factory := NewFactory(mockSystem)

		result, err := factory.WithTradingSystem("non_existent_system")

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "trading system 'non_existent_system' not found")
		assert.Contains(t, err.Error(), "existing_system")
		assert.Empty(t, factory.activeSystem)
	})

	t.Run("returns error when no trading systems registered", func(t *testing.T) {
		factory := NewFactory()

		result, err := factory.WithTradingSystem("any_system")

		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "trading system 'any_system' not found")
	})
}

// TestFactory_Execute tests the Execute method
func TestFactory_Execute(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	baseTime := time.Now()

	t.Run("executes successfully with valid configuration", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		expectedDeals := []*deals.Deal{
			{
				Ticker: "AAPL",
				Profit: 100.0,
			},
		}

		mockSystem.EXPECT().
			Execute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, tickers []string, from, to time.Time, config *trading_system.TradingConfig) ([]*deals.Deal, error) {
				assert.Equal(t, []string{"AAPL"}, tickers)
				assert.Equal(t, baseTime, from)
				assert.Equal(t, baseTime.Add(time.Hour), to)
				return expectedDeals, nil
			})

		factory := NewFactory(mockSystem)
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		factory, err := factory.WithTradingSystem("test_system")
		require.NoError(t, err)
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, baseTime, baseTime.Add(time.Hour))

		require.NoError(t, err)
		assert.Equal(t, expectedDeals, deals)
	})

	t.Run("returns error when no trading systems registered", func(t *testing.T) {
		factory := NewFactory()
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "no trading systems registered: must provide at least one trading system when creating Factory", err.Error())
	})

	t.Run("returns error when no trading system selected", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "no trading system selected: call WithTradingSystem() first", err.Error())
	})

	t.Run("returns error when selected system not found", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("existing_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		// Manually set active system to bypass WithTradingSystem validation
		factory.activeSystem = "non_existent"
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Contains(t, err.Error(), "trading system 'non_existent' not found")
		assert.Contains(t, err.Error(), "existing_system")
	})

	t.Run("returns error when no config configured", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "no config configured: call WithConfig() first", err.Error())
	})

	t.Run("validates size must be greater than 0", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		config := trading_system.TradingConfig{
			Size:     0,
			DealType: deals.LongType,
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: size must be greater than 0", err.Error())
	})

	t.Run("validates commission must be specified", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		config := trading_system.TradingConfig{
			Size:     1000,
			DealType: deals.LongType,
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: commission must be specified (either rate or absolute)", err.Error())
	})

	t.Run("validates cannot specify both commission types", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		commissionRate := 0.001
		absoluteCommission := 10.0
		config := trading_system.TradingConfig{
			CommissionRate:     &commissionRate,
			AbsoluteCommission: &absoluteCommission,
			Size:               1000,
			DealType:           deals.LongType,
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: cannot specify both commission rate and absolute commission", err.Error())
	})

	t.Run("validates commission rate cannot be negative", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		commissionRate := -0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: commission rate cannot be negative", err.Error())
	})

	t.Run("validates absolute commission cannot be negative", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		absoluteCommission := -10.0
		config := trading_system.TradingConfig{
			AbsoluteCommission: &absoluteCommission,
			Size:               1000,
			DealType:           deals.LongType,
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: absolute commission cannot be negative", err.Error())
	})

	t.Run("validates deal type must be LongType or ShortType", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		factory := NewFactory(mockSystem)
		factory.activeSystem = "test_system"

		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       "test", // Invalid deal type
		}
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, "invalid config: deal type must be LongType or ShortType", err.Error())
	})

	t.Run("propagates errors from trading system execution", func(t *testing.T) {
		mockSystem := mock_trading_system.NewMockTradingSystem(ctrl)
		mockSystem.EXPECT().Name().Return(trading_system.TradingSystemName("test_system")).AnyTimes()

		expectedErr := assert.AnError
		mockSystem.EXPECT().
			Execute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return(nil, expectedErr)

		factory := NewFactory(mockSystem)
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		factory, err := factory.WithTradingSystem("test_system")
		require.NoError(t, err)
		factory.WithConfig(config)

		deals, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())

		require.Error(t, err)
		assert.Nil(t, deals)
		assert.Equal(t, expectedErr, err)
	})
}

// TestFactory_ListTradingSystems tests listing trading systems
func TestFactory_ListTradingSystems(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("returns empty map when no systems registered", func(t *testing.T) {
		factory := NewFactory()

		systems := factory.ListTradingSystems()

		assert.Empty(t, systems)
	})

	t.Run("returns all registered trading systems", func(t *testing.T) {
		mock1 := mock_trading_system.NewMockTradingSystem(ctrl)
		mock1.EXPECT().Name().Return(trading_system.TradingSystemName("system1")).AnyTimes()

		mock2 := mock_trading_system.NewMockTradingSystem(ctrl)
		mock2.EXPECT().Name().Return(trading_system.TradingSystemName("system2")).AnyTimes()

		mock3 := mock_trading_system.NewMockTradingSystem(ctrl)
		mock3.EXPECT().Name().Return(trading_system.TradingSystemName("system3")).AnyTimes()

		factory := NewFactory(mock1, mock2, mock3)

		systems := factory.ListTradingSystems()

		assert.Len(t, systems, 3)
		assert.Contains(t, systems, trading_system.TradingSystemName("system1"))
		assert.Contains(t, systems, trading_system.TradingSystemName("system2"))
		assert.Contains(t, systems, trading_system.TradingSystemName("system3"))
		assert.Equal(t, "system1", systems[trading_system.TradingSystemName("system1")])
		assert.Equal(t, "system2", systems[trading_system.TradingSystemName("system2")])
		assert.Equal(t, "system3", systems[trading_system.TradingSystemName("system3")])
	})
}

// TestFactory_Execute_Integration tests multiple system execution
func TestFactory_Execute_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("executes multiple systems with same factory", func(t *testing.T) {
		system1 := mock_trading_system.NewMockTradingSystem(ctrl)
		system1.EXPECT().Name().Return(trading_system.TradingSystemName("system1")).AnyTimes()
		system1.EXPECT().
			Execute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]*deals.Deal{{Ticker: "SYSTEM1", Profit: 100.0}}, nil)

		system2 := mock_trading_system.NewMockTradingSystem(ctrl)
		system2.EXPECT().Name().Return(trading_system.TradingSystemName("system2")).AnyTimes()
		system2.EXPECT().
			Execute(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
			Return([]*deals.Deal{{Ticker: "SYSTEM2", Profit: 200.0}}, nil)

		factory := NewFactory(system1, system2)
		commissionRate := 0.001
		config := trading_system.TradingConfig{
			CommissionRate: &commissionRate,
			Size:           1000,
			DealType:       deals.LongType,
		}

		// Execute system1
		factory, err := factory.WithTradingSystem("system1")
		require.NoError(t, err)
		factory.WithConfig(config)

		deals1, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())
		require.NoError(t, err)
		assert.Len(t, deals1, 1)
		assert.Equal(t, "SYSTEM1", deals1[0].Ticker)

		// Execute system2
		factory, err = factory.WithTradingSystem("system2")
		require.NoError(t, err)

		deals2, err := factory.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now())
		require.NoError(t, err)
		assert.Len(t, deals2, 1)
		assert.Equal(t, "SYSTEM2", deals2[0].Ticker)
	})
}
