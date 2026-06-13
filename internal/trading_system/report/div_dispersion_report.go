package report

import (
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"math"
	"sort"
)

type DivDispersionReportConfig struct {
	StartCapital float64
	Dividends    []*store.Dividend
	DivToDelMap  map[int64]*deals.Deal
}

func (g *ReportGenerator) GenerateDividendProfitDispersionReport(
	config *DivDispersionReportConfig,
) (*store.DivDispersionReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	divProfitDispersion := make(map[float64]int)
	dealProfitDispersion := make(map[float64]float64)
	mfeProfitDispersion := make(map[float64]float64)
	cnt := 0
	for _, dividend := range config.Dividends {
		if dividend.Profit == nil {
			continue
		}

		cnt++

		// Считаем распределение кол-ва дивов по див доходности
		roundedDivProfit := math.Round(*dividend.Profit)
		v, ok := divProfitDispersion[roundedDivProfit]
		if !ok {
			divProfitDispersion[roundedDivProfit] = 1
		} else {
			v += 1
			divProfitDispersion[roundedDivProfit] = v
		}

		deal, ok := config.DivToDelMap[dividend.ID]
		if !ok {
			continue
		}

		// Считаем распределение доходности сделок по див доходности
		// Прим:
		//		1% див дох = -0,8% от общего доходности
		// 		2% див дох = +1,1% от общего доходности
		_, ok = dealProfitDispersion[roundedDivProfit]
		if !ok {
			dealProfitDispersion[roundedDivProfit] = deal.Profit
		} else {
			dealProfitDispersion[roundedDivProfit] += deal.Profit
		}

		_, ok = mfeProfitDispersion[roundedDivProfit]
		if !ok {
			mfeProfitDispersion[roundedDivProfit] = deal.MFE
		} else {
			mfeProfitDispersion[roundedDivProfit] += deal.MFE
		}
	}

	// Создаем слайс для сортиворки див доходности по возростанию
	dispersionRelSl := make([]float64, 0, len(divProfitDispersion))
	for k, _ := range divProfitDispersion {
		dispersionRelSl = append(dispersionRelSl, k)
	}

	sort.Float64s(dispersionRelSl)

	items := make([]store.DivDispersionItem, 0, len(dispersionRelSl))
	for _, divProfit := range dispersionRelSl {
		divCnt := divProfitDispersion[divProfit]
		divCntRel := fmt.Sprintf("%.2f%%", float64(divCnt)/float64(cnt)*100)

		dealProfit, _ := dealProfitDispersion[divProfit]
		dealProfitRel := fmt.Sprintf("%.2f%%", dealProfit/config.StartCapital*100)

		maeProfit, _ := mfeProfitDispersion[divProfit]
		maeProfitRel := fmt.Sprintf("%.2f%%", maeProfit/config.StartCapital*100)

		item := store.DivDispersionItem{
			DivProfitPercent:  fmt.Sprintf("%f", divProfit),
			DivCountPercent:   divCntRel,
			DealProfitPercent: dealProfitRel,
			MFEPercent:        maeProfitRel,
		}
		items = append(items, item)
	}

	return &store.DivDispersionReportData{Items: items}, nil
}
