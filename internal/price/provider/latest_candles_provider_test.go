package provider

import (
	"context"
	"testing"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/golang/mock/gomock"
	"google.golang.org/genproto/googleapis/type/decimal"

	clientmock "github.com/victor-diditskiy/finam-downloader/internal/finam/client/mock"
	finam "github.com/victor-diditskiy/go-finam-grpc"
)

func TestLatestCandlesProvider_ForLastDays(t *testing.T) {
	// Подготавливаем тестовые данные в формате marketdata.Bar
	testBars := []*marketdata.Bar{
		{
			Open:   &decimal.Decimal{Value: "100.0"},
			High:   &decimal.Decimal{Value: "101.5"},
			Low:    &decimal.Decimal{Value: "99.5"},
			Close:  &decimal.Decimal{Value: "101.0"},
			Volume: &decimal.Decimal{Value: "1000"},
		},
		{
			Open:   &decimal.Decimal{Value: "101.0"},
			High:   &decimal.Decimal{Value: "102.0"},
			Low:    &decimal.Decimal{Value: "100.5"},
			Close:  &decimal.Decimal{Value: "101.5"},
			Volume: &decimal.Decimal{Value: "1200"},
		},
		{
			Open:   &decimal.Decimal{Value: "101.5"},
			High:   &decimal.Decimal{Value: "103.0"},
			Low:    &decimal.Decimal{Value: "101.0"},
			Close:  &decimal.Decimal{Value: "102.5"},
			Volume: &decimal.Decimal{Value: "1500"},
		},
	}

	tests := []struct {
		name      string
		ticker    string
		timeframe marketdata.TimeFrame
		days      int64
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "тикер без @ — ошибка валидации",
			ticker:    "SBER",
			timeframe: marketdata.TimeFrame_TIME_FRAME_M5,
			days:      2,
			wantErr:   true,
			errMsg:    "symbol должен содержать MISX или RTSX",
		},
		{
			name:      "валидный тикер с @MISX",
			ticker:    "VTBR@MISX",
			timeframe: marketdata.TimeFrame_TIME_FRAME_M1,
			days:      1,
			wantErr:   false,
		},
		{
			name:      "нулевое количество дней",
			ticker:    "SBER",
			timeframe: marketdata.TimeFrame_TIME_FRAME_H1,
			days:      0,
			wantErr:   false,
		},
		{
			name:      "отрицательное количество дней",
			ticker:    "SBER",
			timeframe: marketdata.TimeFrame_TIME_FRAME_D,
			days:      -5,
			wantErr:   false,
		},
		{
			name:      "пустой тикер — ошибка валидации",
			ticker:    "",
			timeframe: marketdata.TimeFrame_TIME_FRAME_M5,
			days:      2,
			wantErr:   true,
			errMsg:    "symbol должен содержать MISX или RTSX",
		},
		{
			name:      "тикер только с пробелами — ошибка валидации",
			ticker:    "   ",
			timeframe: marketdata.TimeFrame_TIME_FRAME_M5,
			days:      2,
			wantErr:   true,
			errMsg:    "symbol должен содержать MISX или RTSX",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockMarketData := clientmock.NewMockMarketDataService(ctrl)
			if tt.days > 0 && !tt.wantErr {
				mockMarketData.EXPECT().
					GetHistoryBars(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(&marketdata.BarsResponse{Bars: testBars}, nil)
			}

			adapter := &RealClientAdapter{
				client:                  &finam.Client{},
				marketDataServiceClient: mockMarketData,
			}

			provider := NewLatestCandlesProvider(adapter)
			ctx := context.Background()

			bars, err := provider.ForLastDays(ctx, tt.ticker, tt.timeframe, tt.days)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ожидалась ошибка, получен nil")
				}
				if err != nil && err.Error() != tt.errMsg {
					t.Errorf("ожидалась ошибка '%s', получена '%s'", tt.errMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Errorf("неожиданная ошибка: %v", err)
				return
			}

			if tt.days <= 0 && len(bars) != 0 {
				t.Errorf("для days <= 0 ожидался пустой срез, получено %d баров", len(bars))
			}

			if tt.days > 0 && len(bars) == 0 {
				t.Error("для days > 0 ожидались бары, получен пустой срез")
			}
		})
	}
}

func TestLatestCandlesProvider_New(t *testing.T) {
	adapter := &RealClientAdapter{client: nil}
	provider := NewLatestCandlesProvider(adapter)

	// NewLatestCandlesProvider возвращает интерфейс client.LatestCandlesProvider;
	// для проверки внутреннего поля приводим к конкретной реализации.
	concrete, ok := provider.(*latestCandlesProvider)
	if !ok {
		t.Fatalf("ожидалась конкретная реализация latestCandlesProvider, получено %T", provider)
	}

	if concrete.adapter != adapter {
		t.Error("адаптер не соответствует ожидаемому")
	}
}

// Тест с ошибкой от адаптера
func TestLatestCandlesProvider_ForLastDays_WithError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockMarketData := clientmock.NewMockMarketDataService(ctrl)
	mockMarketData.EXPECT().
		GetHistoryBars(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, context.DeadlineExceeded)

	adapter := &RealClientAdapter{
		client:                  &finam.Client{},
		marketDataServiceClient: mockMarketData,
	}

	provider := NewLatestCandlesProvider(adapter)
	ctx := context.Background()

	// Полный symbol (с биржей), чтобы пройти валидацию и дойти до вызова адаптера.
	bars, err := provider.ForLastDays(ctx, "SBER@MISX", marketdata.TimeFrame_TIME_FRAME_M5, 2)
	if err == nil {
		t.Error("ожидалась ошибка, получен nil")
	}

	if bars != nil {
		t.Errorf("при ошибке ожидался nil, получено %d баров", len(bars))
	}
}
