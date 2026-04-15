package provider

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider/mock"
	"go.uber.org/mock/gomock"
)

func TestValidateInput(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	t.Run("empty ticker returns error", func(t *testing.T) {
		err := validateInput("", from, to)
		assert.ErrorIs(t, err, ErrEmptyTicker)
	})

	t.Run("from equals to returns error", func(t *testing.T) {
		err := validateInput("SBER", from, from)
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("from after to returns error", func(t *testing.T) {
		err := validateInput("SBER", to, from)
		assert.ErrorIs(t, err, ErrInvalidDateRange)
	})

	t.Run("valid input returns nil error", func(t *testing.T) {
		err := validateInput("SBER", from, to)
		assert.NoError(t, err)
	})
}

// Unit тесты на retry логику с использованием gomock

func TestRetry_SuccessAfterRetries(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	// from=01.04, to=02.04 = 2 дня: 01.04 и 02.04
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// Ожидаем 3 вызова: день 1 (ошибка + успех), день 2 (успех)
	gomock.InOrder(
		// День 1, первая попытка - ошибка
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded),
		// День 1, вторая попытка - успех
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
		// День 2 - успех
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-02", 0).
			Return(&exporter.MoexCandlesResponse{
				Candles: struct{ Data []any }{Data: []any{}},
			}, nil),
	)

	provider := NewMoexProvider(mockClient, NewConverter())
	_, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)
	assert.NoError(t, err)
}

func TestRetry_AllRetriesFail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	ctx := context.Background()
	// from=01.04, to=02.04 = 2 дня
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	mockClient := mock.NewMockMoexClient(ctrl)

	// Все 10 попыток возвращают ошибку для первого дня
	for i := 0; i < maxRetries; i++ {
		mockClient.EXPECT().
			ExportData(exporter.Shares, "SBER", "2026-04-01", 0).
			Return(nil, context.DeadlineExceeded)
	}

	provider := NewMoexProvider(mockClient, NewConverter())
	_, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)
	assert.Error(t, err)
}
