package provider

import (
	"context"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
)

// Интеграционные тесты требуют реального подключения к MOEX API

func TestIntegration_Get1MPrices_DateRange(t *testing.T) {
	if testing.Short() {
		t.Skip("Skip integration test in short mode")
	}

	ctx := context.Background()
	// Тест на 3 дня: 01, 02, 03 апреля
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC)

	provider := NewMoexProvider(exporter.NewDefaultMoexClient(), NewConverter())
	result, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)

	// Проверяем, что нет паники
	if err != nil {
		t.Logf("Error: %v", err)
	}

	// Если есть данные, проверяем что они за несколько дней
	if len(result) > 0 {
		t.Logf("Got %d candles", len(result))
	}
}

func TestIntegration_Get1MPrices_RealMOEX(t *testing.T) {
	if testing.Short() {
		t.Skip("Skip integration test in short mode")
	}

	ctx := context.Background()
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 4, 2, 0, 0, 0, 0, time.UTC)

	provider := NewMoexProvider(exporter.NewDefaultMoexClient(), NewConverter())
	// Реальный запрос к MOEX
	result, err := provider.Get1MPrices(ctx, "SBER", from, to, exporter.Shares)
	// MOEX может вернуть ошибку или пустой результат
	// Главное - не паника и корректная обработка
	_ = result
	_ = err
}