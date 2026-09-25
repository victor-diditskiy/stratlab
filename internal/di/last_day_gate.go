package di

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// lastDayNoOpenGate — реализация книжного предохранителя «не открывать в последний день обращения»
// (t-46, position.lastDayGate). По символу (напр. "CRU6@RTSX") достаёт Security по TradeCode и
// сравнивает календарную дату LastDayOfAppeal (MSK) с now. Fail-open: security не найден /
// LastDayOfAppeal не заполнен / ошибка стора → false (открытие НЕ блокируем из-за предохранителя).
type lastDayNoOpenGate struct {
	securities *store.SecuritiesStore
	logger     *zap.Logger
}

func (g *lastDayNoOpenGate) IsLastDayOfAppeal(symbol string, now time.Time) (bool, error) {
	// Символ книги — "CRU6@RTSX"; securities ищутся по чистому TradeCode ("CRU6", как в стратегии).
	tradeCode := symbol
	if idx := strings.IndexByte(symbol, '@'); idx >= 0 {
		tradeCode = symbol[:idx]
	}

	securities, err := g.securities.FindBy(context.Background(), store.SecurityFilter{TradeCode: tradeCode})
	if err != nil {
		return false, err
	}

	candleDay := now.UTC().Truncate(24 * time.Hour)
	for _, sec := range securities {
		if sec.LastDayOfAppeal == nil {
			continue
		}
		if sec.LastDayOfAppeal.UTC().Truncate(24 * time.Hour).Equal(candleDay) {
			return true, nil
		}
	}
	return false, nil
}
