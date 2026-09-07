package main

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"math"
)

const (
	executionID = "c9ea2ccd-d251-4815-aa07-e35d0c83e9d0"
)

// структура для хранения данных о цепочках
type sver struct {
	total        int64
	byDirection  int64
	probability  float64 // вероятность продолжения цепочки
	zScore       float64 // z-score для отклонения от базовой вероятности
	pValue       float64 // p-value для статистической значимости
	significance string  // уровень значимости
}

func main() {
	c, err := di.BuildContainer()
	if err != nil {
		panic(err)
	}

	ds := c.DealStore()

	ctx := context.Background()
	deals, err := ds.FindBy(ctx, store.DealFilter{ExecutionID: executionID})
	if err != nil {
		panic(err)
	}

	//rs := c.ReportStore()
	//reneralReport, err := rs.GetGeneralReport(ctx, executionID)
	if err != nil {
		panic(err)
	}

	// распределение по всех цепочки последовательных прибылей
	posDispersion := make(map[int64]*sver)
	// распределение по всех цепочки последовательных потерь
	negDispersion := make(map[int64]*sver)
	var posInc, negInc int64

	var posTotal, negTotal int64
	// true = position, false - negative
	var curDirection bool
	dlen := len(deals)
	for i, deal := range deals {
		if curDirection != (deal.Profit >= 0) {
			posInc = 0
			negInc = 0
		}

		curDirection = deal.Profit >= 0
		if curDirection {
			posTotal++
			_, ok := posDispersion[posInc]
			if !ok {
				posDispersion[posInc] = &sver{}
			}

			posDispersion[posInc].total++

			if i < dlen-1 {
				nextDeal := deals[i+1]

				if nextDeal.Profit > 0 {
					posDispersion[posInc].byDirection++
				}
			}

			posInc++
		} else {
			negTotal++
			_, ok := negDispersion[negInc]
			if !ok {
				negDispersion[negInc] = &sver{}
			}
			negDispersion[negInc].total++

			if i < dlen-1 {
				nextDeal := deals[i+1]

				if nextDeal.Profit < 0 {
					negDispersion[negInc].byDirection++
				}
			}

			negInc++
		}
	}

	// Базовые вероятности
	baseWinRate := float64(posTotal) / float64(dlen)  // P(успех) = 53.5%
	baseLossRate := float64(negTotal) / float64(dlen) // P(неудача) = 46.5%

	// Расчет вероятностей, z-score и p-value для прибыльных цепочек
	for i := 0; i < len(posDispersion); i++ {
		el := posDispersion[int64(i)]
		if el.total > 0 {
			el.probability = float64(el.byDirection) / float64(el.total)
			el.zScore, el.pValue = calculateZScore(el.probability, baseWinRate, float64(el.total))
			el.significance = getSignificance(el.pValue)
		}
	}

	// Расчет вероятностей, z-score и p-value для убыточных цепочек
	for i := 0; i < len(negDispersion); i++ {
		el := negDispersion[int64(i)]
		if el.total > 0 {
			el.probability = float64(el.byDirection) / float64(el.total)
			el.zScore, el.pValue = calculateZScore(el.probability, baseLossRate, float64(el.total))
			el.significance = getSignificance(el.pValue)
		}
	}

	// Вывод результатов
	println(fmt.Sprintf("Всего сделок %d", dlen))
	println(fmt.Sprintf("Всего прибыльных %d(wn %.2f%%), всего убыточных %d(lr %.2f%%)",
		posTotal, baseWinRate*100, negTotal, baseLossRate*100))

	println("\nРаспределение в прибыльных цепочках")
	println("Позиция | Всего | Продолжились | P(продолжения) | Z-score | P-value | Значимость")
	println("---------|-------|--------------|----------------|---------|---------|-----------")

	for i := 0; i < len(posDispersion); i++ {
		el := posDispersion[int64(i)]
		if el.total == 0 {
			continue
		}

		println(fmt.Sprintf("%d-я сделка | %d | %d | %.2f%% | %.3f | %.4f | %s",
			i+1,
			el.total,
			el.byDirection,
			el.probability*100,
			el.zScore,
			el.pValue,
			el.significance))
	}

	println("\nРаспределение в убыточных цепочках")
	println("Позиция | Всего | Продолжились | P(продолжения) | Z-score | P-value | Значимость")
	println("---------|-------|--------------|----------------|---------|---------|-----------")

	for i := 0; i < len(negDispersion); i++ {
		el := negDispersion[int64(i)]
		if el.total == 0 {
			continue
		}

		println(fmt.Sprintf("%d-я сделка | %d | %d | %.2f%% | %.3f | %.4f | %s",
			i+1,
			el.total,
			el.byDirection,
			el.probability*100,
			el.zScore,
			el.pValue,
			el.significance))
	}

	// Вывод рекомендаций
	println("\n=== РЕКОМЕНДАЦИИ ===")
	printRecommendations(posDispersion, negDispersion, baseWinRate, baseLossRate)
}

// calculateZScore вычисляет z-score и p-value для отклонения наблюдаемой вероятности от ожидаемой
func calculateZScore(observedProb, expectedProb float64, sampleSize float64) (float64, float64) {
	if sampleSize == 0 {
		return 0, 1
	}

	// Стандартная ошибка для биномиального распределения
	standardError := math.Sqrt(expectedProb * (1 - expectedProb) / sampleSize)

	if standardError == 0 {
		return 0, 1
	}

	// Z-score
	zScore := (observedProb - expectedProb) / standardError

	// P-value (двусторонний тест)
	pValue := 2 * (1 - normalCDF(math.Abs(zScore)))

	return zScore, pValue
}

// normalCDF вычисляет кумулятивную функцию нормального распределения
func normalCDF(x float64) float64 {
	// Аппроксимация Абрамовица и Стигана
	const (
		a1 = 0.254829592
		a2 = -0.284496736
		a3 = 1.421413741
		a4 = -1.453152027
		a5 = 1.061405429
		p  = 0.3275911
	)

	sign := 1.0
	if x < 0 {
		sign = -1.0
	}
	x = math.Abs(x) / math.Sqrt(2.0)

	t := 1.0 / (1.0 + p*x)
	y := 1.0 - (((((a5*t+a4)*t)+a3)*t+a2)*t+a1)*t*math.Exp(-x*x)

	return 0.5 * (1.0 + sign*y)
}

// getSignificance возвращает текстовое описание значимости
func getSignificance(pValue float64) string {
	switch {
	case pValue < 0.01:
		return "*** (очень значимо)"
	case pValue < 0.05:
		return "** (значимо)"
	case pValue < 0.10:
		return "* (на грани)"
	default:
		return "н.з. (не значимо)"
	}
}

// printRecommendations выводит практические рекомендации на основе анализа
func printRecommendations(posDispersion, negDispersion map[int64]*sver, baseWinRate, baseLossRate float64) {
	println("\nПрибыльные серии:")
	for i := 0; i < len(posDispersion); i++ {
		el := posDispersion[int64(i)]
		if el.total == 0 {
			continue
		}

		if el.pValue < 0.05 {
			if el.probability > baseWinRate {
				println(fmt.Sprintf("  %d-я позиция: СИЛЬНЫЙ СИГНАЛ (%.2f%% vs %.2f%%) - можно увеличивать позицию",
					i+1, el.probability*100, baseWinRate*100))
			} else {
				println(fmt.Sprintf("  %d-я позиция: СЛАБЫЙ СИГНАЛ (%.2f%% vs %.2f%%) - осторожно, возможен разворот",
					i+1, el.probability*100, baseWinRate*100))
			}
		} else if el.pValue < 0.10 {
			if el.probability > baseWinRate {
				println(fmt.Sprintf("  %d-я позиция: Умеренный сигнал (%.2f%% vs %.2f%%) - z=%.3f",
					i+1, el.probability*100, baseWinRate*100, el.zScore))
			}
		}
	}

	println("\nУбыточные серии:")
	for i := 0; i < len(negDispersion); i++ {
		el := negDispersion[int64(i)]
		if el.total == 0 {
			continue
		}

		if el.pValue < 0.05 {
			if el.probability > baseLossRate {
				println(fmt.Sprintf("  %d-я позиция: ОПАСНО! (%.2f%% vs %.2f%%) - высокая вероятность продолжения убытков",
					i+1, el.probability*100, baseLossRate*100))
			} else {
				println(fmt.Sprintf("  %d-я позиция: Хороший сигнал (%.2f%% vs %.2f%%) - вероятность разворота",
					i+1, el.probability*100, baseLossRate*100))
			}
		}
	}
}
