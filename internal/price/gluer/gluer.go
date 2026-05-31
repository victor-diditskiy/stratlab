package gluer

import (
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const overlapDays = 90

// Gluer определяет интерфейс для склеивания цен от разных фьючерсов.
//
//go:generate mockgen -destination=mocks/gluer_mock.go -package=mocks -source=$GOFILE
type Gluer interface {
	Glue(groups []PriceGroup) []store.PriceCandle
}

// PriceGroup представляет группу цен от одного фьючерса.
type PriceGroup struct {
	Security *store.Security
	Prices   []store.PriceCandle
}

// gluer склеивает цены от разных фьючерсов одного типа в единый отсортированный слайс.
// Каждая группа цен имеет валидный период. При пересечении периодов приоритет у более позднего фьючерса.
type gluer struct{}

// New создаёт новый экземпляр Gluer.
func New() *gluer {
	return &gluer{}
}

// NewGluer создаёт новый экземпляр Gluer, возвращающий интерфейс.
func NewGluer() Gluer {
	return New()
}

// Glue склеивает цены от разных фьючерсов, объединяя и убирая дубликаты по datetime.
// При наличии дубликата на одно время, используется цена от более позднего фьючерса.
//
// Валидный период для каждого фьючерса вычисляется на основе Security.LastDayOfAppeal:
// - Для первого (самого раннего LastDayOfAppeal) — все цены до его LastDayOfAppeal
// - Для последующих — от (предыдущий.LastDayOfAppeal - 90 дней) до текущий.LastDayOfAppeal
func (g *gluer) Glue(groups []PriceGroup) []store.PriceCandle {
	if len(groups) == 0 {
		return nil
	}

	// Сортируем группы по LastDayOfAppeal по возрастанию
	sorted := make([]PriceGroup, len(groups))
	copy(sorted, groups)
	sort.Slice(sorted, func(i, j int) bool {
		iTime := getLastDayOfAppeal(sorted[i].Security)
		jTime := getLastDayOfAppeal(sorted[j].Security)
		return iTime.Before(jTime)
	})

	// Вычисляем валидный период для каждой группы
	type groupWithPeriod struct {
		group      PriceGroup
		validFrom  int64
		validUntil int64
	}

	withPeriods := make([]groupWithPeriod, len(sorted))
	for i := range sorted {
		lastDay := getLastDayOfAppeal(sorted[i].Security)

		if i == 0 {
			// Первый фьючерс: все цены до его LastDayOfAppeal
			withPeriods[i] = groupWithPeriod{
				group:      sorted[i],
				validFrom:  0,
				validUntil: lastDay.Add(-24 * time.Hour).Unix(),
			}
		} else {
			// Последующие: от предыдущий.LastDayOfAppeal - 90 дней до текущий.LastDayOfAppeal
			prevLastDay := getLastDayOfAppeal(sorted[i-1].Security)
			withPeriods[i] = groupWithPeriod{
				group:      sorted[i],
				validFrom:  prevLastDay.Add(-24 * time.Hour).Unix(),
				validUntil: lastDay.Add(-24 * time.Hour).Unix(),
			}
		}
	}

	type priceWithFrom struct {
		price store.PriceCandle
		from  int64
	}

	// Группируем по datetime
	datetimeGroups := make(map[int64][]priceWithFrom) // timestamp -> prices

	for _, gp := range withPeriods {
		for _, price := range gp.group.Prices {
			ts := price.Datetime.Unix()
			// Проверяем валидность периода
			if ts < gp.validFrom || (gp.validUntil > 0 && ts > gp.validUntil) {
				continue
			}
			datetimeGroups[ts] = append(datetimeGroups[ts], priceWithFrom{
				price: price,
				from:  gp.validFrom,
			})
		}
	}

	if len(datetimeGroups) == 0 {
		return nil
	}

	// Для каждого datetime оставляем цену от более позднего фьючерса
	var result []store.PriceCandle
	for _, prices := range datetimeGroups {
		if len(prices) == 0 {
			continue
		}

		// Сортируем по дате истечения по убыванию (нужно создать копию, т.к. сортируем in-place)
		pricesCopy := make([]priceWithFrom, len(prices))
		copy(pricesCopy, prices)
		sort.Slice(pricesCopy, func(i, j int) bool {
			return pricesCopy[i].from > pricesCopy[j].from
		})

		result = append(result, pricesCopy[0].price)
	}

	// Сортируем результат по datetime
	sort.Slice(result, func(i, j int) bool {
		return result[i].Datetime.Before(result[j].Datetime)
	})

	return result
}

func getLastDayOfAppeal(s *store.Security) time.Time {
	if s.LastDayOfAppeal == nil {
		return time.Time{}
	}
	return *s.LastDayOfAppeal
}
