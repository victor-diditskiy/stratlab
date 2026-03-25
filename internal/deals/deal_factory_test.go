package deals

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewFactory(t *testing.T) {
	factory := NewFactory()
	require.NotNil(t, factory, "NewFactory() returned nil")

	// Verify all fields are nil
	assert.Nil(t, factory.commissionRate, "commissionRate should be nil")
	assert.Nil(t, factory.absoluteCommission, "absoluteCommission should be nil")
	assert.Nil(t, factory.inDate, "inDate should be nil")
	assert.Nil(t, factory.inPrice, "inPrice should be nil")
	assert.Nil(t, factory.outDate, "outDate should be nil")
	assert.Nil(t, factory.outPrice, "outPrice should be nil")
	assert.Nil(t, factory.size, "size should be nil")
}

func TestWithRelatedCommission(t *testing.T) {
	factory := NewFactory()
	rate := 0.05

	result := factory.WithRelatedCommission(rate)

	// Test return value for chaining
	assert.Equal(t, factory, result, "WithRelatedCommission() should return the factory for chaining")

	// Test value was set
	require.NotNil(t, factory.commissionRate, "commissionRate should not be nil")
	assert.Equal(t, rate, *factory.commissionRate, "commissionRate value mismatch")
}

func TestWithAbsoluteCommission(t *testing.T) {
	factory := NewFactory()
	commission := 10.50

	result := factory.WithAbsoluteCommission(commission)

	assert.Equal(t, factory, result, "WithAbsoluteCommission() should return the factory for chaining")

	require.NotNil(t, factory.absoluteCommission, "absoluteCommission should not be nil")
	assert.Equal(t, commission, *factory.absoluteCommission, "absoluteCommission value mismatch")
}

func TestWithInPrice(t *testing.T) {
	factory := NewFactory()
	date := time.Now()
	price := 100.50

	result := factory.WithInPrice(date, price)

	assert.Equal(t, factory, result, "WithInPrice() should return the factory for chaining")

	require.NotNil(t, factory.inDate, "inDate should not be nil")
	assert.True(t, factory.inDate.Equal(date), "inDate = %v, want %v", *factory.inDate, date)

	require.NotNil(t, factory.inPrice, "inPrice should not be nil")
	assert.Equal(t, price, *factory.inPrice, "inPrice value mismatch")
}

func TestWithOutPrice(t *testing.T) {
	factory := NewFactory()
	date := time.Now()
	price := 150.75

	result := factory.WithOutPrice(date, price)

	assert.Equal(t, factory, result, "WithOutPrice() should return the factory for chaining")

	require.NotNil(t, factory.outDate, "outDate should not be nil")
	assert.True(t, factory.outDate.Equal(date), "outDate = %v, want %v", *factory.outDate, date)

	require.NotNil(t, factory.outPrice, "outPrice should not be nil")
	assert.Equal(t, price, *factory.outPrice, "outPrice value mismatch")
}

func TestWithSize(t *testing.T) {
	factory := NewFactory()
	size := int64(1000)

	result := factory.WithSize(size)

	assert.Equal(t, factory, result, "WithSize() should return the factory for chaining")

	require.NotNil(t, factory.size, "size should not be nil")
	assert.Equal(t, size, *factory.size, "size value mismatch")
}

func TestMakeDeal_ValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*DealFactory)
		ticker      string
		dealType    DealType
		expectedErr string
	}{
		{
			name:        "empty ticker",
			setup:       func(f *DealFactory) {},
			ticker:      "",
			dealType:    LongType,
			expectedErr: "no ticker passed",
		},
		{
			name: "missing in date and price",
			setup: func(f *DealFactory) {
				f.WithOutPrice(time.Now(), 100.0)
				f.WithSize(1000)
				f.WithRelatedCommission(0.01)
			},
			ticker:      "AAPL",
			dealType:    LongType,
			expectedErr: "no in date or price passed",
		},
		{
			name: "missing out date and price",
			setup: func(f *DealFactory) {
				f.WithInPrice(time.Now(), 100.0)
				f.WithSize(1000)
				f.WithRelatedCommission(0.01)
			},
			ticker:      "AAPL",
			dealType:    LongType,
			expectedErr: "no out date or price passed",
		},
		{
			name: "missing size",
			setup: func(f *DealFactory) {
				f.WithInPrice(time.Now(), 100.0)
				f.WithOutPrice(time.Now(), 110.0)
				f.WithRelatedCommission(0.01)
			},
			ticker:      "AAPL",
			dealType:    LongType,
			expectedErr: "no size passed",
		},
		{
			name: "negative size",
			setup: func(f *DealFactory) {
				f.WithInPrice(time.Now(), 100.0)
				f.WithOutPrice(time.Now(), 110.0)
				f.WithSize(-100)
				f.WithRelatedCommission(0.01)
			},
			ticker:      "AAPL",
			dealType:    LongType,
			expectedErr: "size should be more 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := NewFactory()
			tt.setup(factory)

			deal, err := factory.MakeDeal(tt.ticker, tt.dealType)

			require.Error(t, err, "expected error")
			assert.Equal(t, tt.expectedErr, err.Error())
			assert.Nil(t, deal, "deal should be nil on error")
		})
	}
}

func TestMakeDeal_CommissionCalculation(t *testing.T) {
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	tests := []struct {
		name               string
		setup              func(*DealFactory)
		expectedCommission float64
	}{
		{
			name: "absolute commission",
			setup: func(f *DealFactory) {
				f.WithInPrice(inDate, 100.0)
				f.WithOutPrice(outDate, 110.0)
				f.WithSize(1000)
				f.WithAbsoluteCommission(15.50)
			},
			expectedCommission: 15.50,
		},
		{
			name: "relative commission",
			setup: func(f *DealFactory) {
				f.WithInPrice(inDate, 100.0)
				f.WithOutPrice(outDate, 110.0)
				f.WithSize(1000)
				f.WithRelatedCommission(0.01) // 1%
			},
			// size * rate * (inPrice + outPrice) = 1000 * 0.01 * (100 + 110) = 2100
			expectedCommission: 2100.0,
		},
		{
			name: "zero commission rate",
			setup: func(f *DealFactory) {
				f.WithInPrice(inDate, 100.0)
				f.WithOutPrice(outDate, 110.0)
				f.WithSize(1000)
				f.WithRelatedCommission(0.0)
			},
			expectedCommission: 0.0,
		},
		{
			name: "large size with small commission",
			setup: func(f *DealFactory) {
				f.WithInPrice(inDate, 0.01)
				f.WithOutPrice(outDate, 0.02)
				f.WithSize(1000000)
				f.WithRelatedCommission(0.0001) // 0.01%
			},
			// 1,000,000 * 0.0001 * (0.01 + 0.02) = 3.0
			expectedCommission: 3.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := NewFactory()
			tt.setup(factory)

			deal, err := factory.MakeDeal("AAPL", LongType)
			require.NoError(t, err, "unexpected error")
			require.NotNil(t, deal)

			assert.Equal(t, tt.expectedCommission, deal.Commission, "Commission mismatch")
		})
	}
}

func TestMakeDeal_SuccessfulDealCreation(t *testing.T) {
	inDate := time.Now().UTC()
	outDate := inDate.Add(24 * time.Hour)
	inPrice := 100.50
	outPrice := 110.75
	size := int64(500)
	ticker := "AAPL"
	dealType := ShortType

	factory := NewFactory()
	factory.
		WithInPrice(inDate, inPrice).
		WithOutPrice(outDate, outPrice).
		WithSize(size).
		WithAbsoluteCommission(5.99)

	deal, err := factory.MakeDeal(ticker, dealType)

	require.NoError(t, err, "unexpected error")
	require.NotNil(t, deal, "deal should not be nil")

	// Verify all fields
	assert.Equal(t, ticker, deal.Ticker, "Ticker mismatch")
	assert.Equal(t, dealType, deal.Type, "Type mismatch")
	assert.True(t, deal.InDate.Equal(inDate), "InDate = %v, want %v", deal.InDate, inDate)
	assert.True(t, deal.OutDate.Equal(outDate), "OutDate = %v, want %v", deal.OutDate, outDate)
	assert.Equal(t, inPrice, deal.InPrice, "InPrice mismatch")
	assert.Equal(t, outPrice, deal.OutPrice, "OutPrice mismatch")
	assert.Equal(t, 5.99, deal.Commission, "Commission mismatch")
	assert.Equal(t, size, deal.Size, "Size mismatch")

	// Verify default values for calculated fields
	assert.Zero(t, deal.ProfitSingle, "ProfitSingle should be 0")
	assert.Zero(t, deal.Profit, "Profit should be 0")
	assert.Zero(t, deal.ProfitRel, "ProfitRel should be 0")
	assert.Zero(t, deal.MFE, "MFE should be 0")
	assert.Zero(t, deal.MFERel, "MFERel should be 0")
}

func TestMakeDeal_Chaining(t *testing.T) {
	// Test that methods can be chained and work correctly
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	deal, err := NewFactory().
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 110.0).
		WithSize(1000).
		WithAbsoluteCommission(10.0).
		MakeDeal("AAPL", LongType)

	require.NoError(t, err, "unexpected error")
	require.NotNil(t, deal)
	assert.Equal(t, 10.0, deal.Commission, "Commission mismatch")
}

func TestMakeDeal_EdgeCases(t *testing.T) {
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	t.Run("minimum positive size", func(t *testing.T) {
		factory := NewFactory()
		factory.WithInPrice(inDate, 100.0)
		factory.WithOutPrice(outDate, 110.0)
		factory.WithSize(1)
		factory.WithAbsoluteCommission(0.01)

		deal, err := factory.MakeDeal("AAPL", LongType)
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, deal)
		assert.Equal(t, int64(1), deal.Size, "Size mismatch")
	})

	t.Run("zero price", func(t *testing.T) {
		factory := NewFactory()
		factory.WithInPrice(inDate, 0.0)
		factory.WithOutPrice(outDate, 110.0)
		factory.WithSize(100)
		factory.WithAbsoluteCommission(5.0)

		deal, err := factory.MakeDeal("AAPL", LongType)
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, deal)
		assert.Equal(t, 0.0, deal.InPrice, "InPrice should be 0")
	})

	t.Run("future dates", func(t *testing.T) {
		futureDate := time.Now().Add(365 * 24 * time.Hour)
		factory := NewFactory()
		factory.WithInPrice(futureDate, 100.0)
		factory.WithOutPrice(futureDate.Add(time.Hour), 110.0)
		factory.WithSize(100)
		factory.WithAbsoluteCommission(5.0)

		deal, err := factory.MakeDeal("AAPL", LongType)
		require.NoError(t, err, "unexpected error")
		require.NotNil(t, deal)
		assert.True(t, deal.InDate.Equal(futureDate), "InDate mismatch")
	})
}

func TestMakeDeal_AllDealTypes(t *testing.T) {
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)
	dealTypes := []DealType{LongType, ShortType}

	for _, dealType := range dealTypes {
		t.Run(dealType.String(), func(t *testing.T) {
			factory := NewFactory()
			factory.WithInPrice(inDate, 100.0)
			factory.WithOutPrice(outDate, 110.0)
			factory.WithSize(1000)
			factory.WithAbsoluteCommission(10.0)

			deal, err := factory.MakeDeal("AAPL", dealType)
			require.NoError(t, err, "unexpected error")
			require.NotNil(t, deal)
			assert.Equal(t, dealType, deal.Type, "Type mismatch")
		})
	}
}

func TestMakeDeal_BothCommissionTypes(t *testing.T) {
	// Test that having both commission types doesn't cause issues
	// (original code doesn't prevent this)
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	factory := NewFactory()
	factory.WithInPrice(inDate, 100.0)
	factory.WithOutPrice(outDate, 110.0)
	factory.WithSize(1000)
	factory.WithAbsoluteCommission(10.0)
	factory.WithRelatedCommission(0.01)

	deal, err := factory.MakeDeal("AAPL", LongType)
	require.NoError(t, err, "unexpected error")
	require.NotNil(t, deal)

	// Original logic uses absolute commission if both are set
	assert.Equal(t, 10.0, deal.Commission, "Commission should use absolute when both are set")
}

func TestMakeDeal_NoCommission(t *testing.T) {
	// Test behavior when no commission is set
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	factory := NewFactory()
	factory.WithInPrice(inDate, 100.0)
	factory.WithOutPrice(outDate, 110.0)
	factory.WithSize(1000)
	// No commission set

	deal, err := factory.MakeDeal("AAPL", LongType)
	require.NoError(t, err, "unexpected error")
	require.NotNil(t, deal)

	// Original code defaults to 0 commission
	assert.Equal(t, 0.0, deal.Commission, "Commission should be 0 when not set")
}

func TestMakeDeal_LongTypeVsShortType(t *testing.T) {
	inDate := time.Now()
	outDate := inDate.Add(time.Hour)

	factory := NewFactory()
	factory.WithInPrice(inDate, 100.0)
	factory.WithOutPrice(outDate, 110.0)
	factory.WithSize(1000)
	factory.WithAbsoluteCommission(10.0)

	t.Run("LongType deal", func(t *testing.T) {
		deal, err := factory.MakeDeal("AAPL", LongType)
		require.NoError(t, err)
		require.NotNil(t, deal)
		assert.Equal(t, LongType, deal.Type)
	})

	t.Run("ShortType deal", func(t *testing.T) {
		deal, err := factory.MakeDeal("AAPL", ShortType)
		require.NoError(t, err)
		require.NotNil(t, deal)
		assert.Equal(t, ShortType, deal.Type)
	})
}
