package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
	"time"
)

// executeClassicPrices — общий алгоритм старого входа Classic и daily_window/1.
// strict задаёт отказ адаптера на неполном TP/SL-окне вместо исторического panic.
func executeClassicPrices(ctx context.Context, config FuturesUniversalClassicConfig, gluedPrices []*store.PriceCandle, securityMap map[string]*store.Security, localDealFactory deals.DealFactory, key string, strict bool) ([]*store.Deal, string, error) {
	dealsList := make([]*deals.Deal, 0)
	// map[price.Datetime.Format(RFC3339)]*store.PriceCandle*
	// var priceMap map[string]*store.PriceCandle
	// TODO creating map

	var startWindowSMA, endWindowSMA *float64
	var startWindowSMASampleCount int
	var startWindowPriceIdx, closeWindowPriceIdx int
	var pendingSignal *futuresUniversalClassicSignal

	execution := &futuresDealExecution{factory: localDealFactory, capital: config.StartCapital}
	var position *FuturesUniversalClassicPosition
	var maxMFE, maxMAE float64
	var maxMFEDate, maxMAEDate time.Time
	for i, price := range gluedPrices {
		if strict {
			if err := ctx.Err(); err != nil {
				return nil, "", err
			}
		}
		// Время истории смещено на 1 мениту в будущее, поэтому время свечи в реале 13:31 это 13:32 в истории
		//timeInMinutes := price.Datetime.Hour()*60 + price.Datetime.Minute() - 1
		timeInMinutes := price.Datetime.Hour()*60 + price.Datetime.Minute()

		if timeInMinutes == config.StartWindowTime {
			startWindowSMA = indicators.CalculateSMA(gluedPrices, i, futuresUniversalClassicSMAPeriod)
			startWindowSMASampleCount = futuresUniversalClassicSMASampleSize(i)
			startWindowPriceIdx = i
		}

		if timeInMinutes == config.EndWindowTime {
			endWindowSMA = indicators.CalculateSMA(gluedPrices, i, futuresUniversalClassicSMAPeriod)
			closeWindowPriceIdx = i

			if startWindowSMA != nil && endWindowSMA != nil && *startWindowSMA > 0 {
				koef := (*endWindowSMA - *startWindowSMA) / *startWindowSMA
				pendingSignal = &futuresUniversalClassicSignal{
					SignalAt:            price.Datetime,
					StartWindowSMA:      *startWindowSMA,
					EndWindowSMA:        *endWindowSMA,
					Koef:                koef,
					StartWindowPriceIdx: startWindowPriceIdx,
					CloseWindowPriceIdx: closeWindowPriceIdx,
					SMASampleCount: futuresUniversalClassicSMASampleCount{
						StartWindow: startWindowSMASampleCount,
						EndWindow:   futuresUniversalClassicSMASampleSize(i),
					},
				}
				startWindowSMA = nil
			}
		}

		if pendingSignal != nil && timeInMinutes == config.OpenDealTime {
			// Берём 30 свечей вперёд от текущей позиции
			endIdx := i + PriceSliceLen
			if endIdx > len(gluedPrices) {
				endIdx = len(gluedPrices)
			}

			// TODO: подумать над удалением startWindowPriceIdx и closeWindowPriceIdx
			position = consumeFuturesUniversalClassicSignal(&pendingSignal, config.ShortThreshold, config.LongThreshold)
			position.EntryPriceIdx = i
			position.EntryPrices = gluedPrices[i:endIdx]

			// Initialize MFE/MAE tracking
			maxMFE = 0
			maxMAE = 0

		}

		if position != nil {
			if position.IsSkipped() {
				//println(fmt.Sprintf("%s, koef %.5f, short tr %.4f, long tr %.4f, skip deal",
				//	gluedPrices[i].Datetime.Format(time.DateOnly), position.Koef, config.ShortThreshold, config.LongThreshold))

				position = nil
				continue
			}

			// Calculate MFE/MAE while position is open
			if position.IsOpened() && !position.IsCompleted() {
				switch position.Type {
				case deals.LongType:
					// MFE: max price increase from entry
					mfe := price.High - position.EntryPrices[0].Close
					if mfe > maxMFE {
						maxMFE = mfe
					}
					// MAE: max price decrease from entry
					mae := position.EntryPrices[0].Close - price.Low
					if mae > maxMAE {
						maxMAE = mae
					}
				case deals.ShortType:
					// MFE: max price decrease from entry (profit)
					mfe := position.EntryPrices[0].Close - price.Low
					if mfe > maxMFE {
						maxMFE = mfe
						maxMFEDate = price.Datetime
					}
					// MAE: max price increase from entry (loss)
					mae := position.EntryPrices[0].Close - price.High
					if mae < maxMAE {
						maxMAE = mae
						maxMAEDate = price.Datetime
					}
				}
			}

			{
				var rawProfit float64
				switch position.Type {
				case deals.ShortType:
					rawProfit = (position.EntryPrices[0].Close - price.Close) / position.EntryPrices[0].Close
				case deals.LongType:
					rawProfit = (price.Close - position.EntryPrices[0].Close) / position.EntryPrices[0].Close
				}

				if config.TakeProfit != nil {
					if rawProfit >= *config.TakeProfit {
						endIdx := i + PriceSliceLen
						if strict && endIdx > len(gluedPrices) {
							return nil, "", fmt.Errorf("daily_window: incomplete TP/SL exit window at %s", price.Datetime)
						}
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s take profit procs %.2f", position.EntryPrices[0].Datetime.Format(time.DateOnly), rawProfit))
					}
				}

				if config.StopLoss != nil {
					if rawProfit <= *config.StopLoss {
						endIdx := i + PriceSliceLen
						if strict && endIdx > len(gluedPrices) {
							return nil, "", fmt.Errorf("daily_window: incomplete TP/SL exit window at %s", price.Datetime)
						}
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s stop loss procs %.2f", position.EntryPrices[0].Datetime.Format(time.DateOnly), rawProfit))
					}
				}
			}

			if !position.IsCompleted() && config.CloseBeforeWeekend {
				if i+eveningClosingPriceIdx >= len(gluedPrices)-1 {
					continue
				}

				tomorrowDate := price.Datetime.Add(24 * time.Hour).Format(time.DateOnly)
				lastDayPrice := gluedPrices[i+eveningClosingPriceIdx-1]
				tomorrowPrice := gluedPrices[i+eveningClosingPriceIdx]
				// Ищем последнюю цену дня и первую цену следующего дня
				if price.Date == lastDayPrice.Date && price.Date != tomorrowPrice.Date {
					// Если цена след дня не выпадает на следующий день текущей цены по календарю
					if tomorrowPrice.Date != tomorrowDate {
						endIdx := i + PriceSliceLen
						if strict && endIdx > len(gluedPrices) {
							return nil, "", fmt.Errorf("daily_window: incomplete TP/SL exit window at %s", price.Datetime)
						}
						position.ExitPriceIdx = i
						position.ExitPrices = gluedPrices[i:endIdx]
						//println(fmt.Sprintf("%s set closing before weekend", position.EntryPrices[0].Datetime.Format(time.DateOnly)))
					}
				}
			}

			if !position.IsCompleted() && timeInMinutes == config.CloseDealTime {
				// Берём 30 свечей вперёд от текущей позиции
				endIdx := i + PriceSliceLen
				if endIdx > len(gluedPrices) {
					endIdx = len(gluedPrices)
				}
				position.ExitPriceIdx = i
				position.ExitPrices = gluedPrices[i:endIdx]
			}

			if position.IsCompleted() {
				if position.EntryPrices[0].Ticker != position.ExitPrices[0].Ticker {
					// Если тикеры цены входа и цены выхода не равны, значит произошла смена контракта и сделку открывать нельзя
					position = nil

					continue
				}

				ticker := position.EntryPrices[0].Ticker

				capitalPerPosition := execution.capital * config.AllocationPerPosition

				security := securityMap[price.Ticker]

				if security.PriceStep == nil {
					return nil, "", fmt.Errorf("price step should be set")
				}
				priceStep := *security.PriceStep

				if capitalPerPosition < (position.EntryPrices[0].Close / priceStep) {
					// Капитал меньше цены 1 фьюча
					break
				}
				size := int64(capitalPerPosition / (position.EntryPrices[0].Close / priceStep))
				var history []*store.PriceCandle
				if len(gluedPrices) < position.EntryPriceIdx+position.ExitPriceIdx {
					history = gluedPrices[position.EntryPriceIdx:]
				} else {
					history = gluedPrices[position.EntryPriceIdx:(position.EntryPriceIdx + position.ExitPriceIdx)]
				}

				// make deal
				// Создаем сделку
				// Convert MFE/MAE to total (for all contracts)
				metadata, err := position.Signal.metadata(config)
				if err != nil {
					return nil, "", err
				}

				deal, err := execution.apply(futuresDealRequest{
					ticker: ticker, direction: position.Type, entry: position.EntryPrices,
					exit: position.ExitPrices, history: history, size: size, security: security,
					metadata: metadata, excursions: true, mfe: maxMFE, mae: maxMAE,
					mfeDate: maxMFEDate, maeDate: maxMAEDate,
				})

				if err != nil {
					return nil, "", fmt.Errorf("failed to make deal: %w", err)
				}

				dealsList = append(dealsList, deal)

				position = nil
			}
		}
	}

	if strict {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
	}
	return dealsList, key, nil
}

// dailyWindowV1 сохраняет алгоритм Classic, включая Location свечи и pendingSignal.
type dailyWindowV1 struct{}

func (dailyWindowV1) calendar() bool { return false }
func (dailyWindowV1) execute(ctx context.Context, cfg *FuturesSimpleConfig, prices []*store.PriceCandle, securities map[string]*store.Security, key string, factory deals.DealFactory) ([]*store.Deal, string, error) {
	classic := cfg.classicConfig()
	f := factory.Clone().Reset()
	if cfg.AbsoluteCommission != 0 {
		f.WithAbsoluteCommission(cfg.AbsoluteCommission)
	}
	return executeClassicPrices(ctx, classic, prices, securities, f, key, true)
}
