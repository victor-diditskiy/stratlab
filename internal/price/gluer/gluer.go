package gluer

import (
	"container/heap"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const overlapDays = 90

// filteredGroup представляет группу цен с вычисленным валидным периодом.
type filteredGroup struct {
	prices    []store.PriceCandle
	validFrom int64
	validTo   int64
}

// Gluer определяет интерфейс для склеивания цен от разных фьючерсов.
//
//go:generate mockgen -destination=mocks/gluer_mock.go -package=mocks -source=$GOFILE
type Gluer interface {
	Glue(groups []PriceGroup) []*store.PriceCandle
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
//
// Оптимизированная версия: использует k-way merge вместо map + сортировка.
// Входные данные предполагаются отсортированными по datetime, результат тоже отсортирован.
func (g *gluer) Glue(groups []PriceGroup) []*store.PriceCandle {
	if len(groups) == 0 {
		return nil
	}

	// Сортируем группы по LastDayOfAppeal по возрастанию
	sorted := make([]PriceGroup, len(groups))
	copy(sorted, groups)
	for i := 1; i < len(sorted); i++ {
		key := sorted[i]
		j := i - 1
		keyTime := getLastDayOfAppeal(key.Security)
		for ; j >= 0 && getLastDayOfAppeal(sorted[j].Security).After(keyTime); j-- {
			sorted[j+1] = sorted[j]
		}
		sorted[j+1] = key
	}

	// Вычисляем валидный период для каждой группы и фильтруем цены
	filtered := make([]filteredGroup, 0, len(sorted))
	for i := range sorted {
		lastDay := getLastDayOfAppeal(sorted[i].Security)

		var validFrom, validTo int64
		if i == 0 {
			validFrom = 0
			validTo = lastDay.Add(-24 * time.Hour).Unix()
		} else {
			prevLastDay := getLastDayOfAppeal(sorted[i-1].Security)
			validFrom = prevLastDay.Add(-24 * time.Hour).Unix()
			validTo = lastDay.Add(-24 * time.Hour).Unix()
		}

		// Фильтруем цены по валидному периоду
		prices := sorted[i].Prices
		if validFrom == 0 && validTo == 0 {
			filtered = append(filtered, filteredGroup{
				prices:    prices,
				validFrom: validFrom,
				validTo:   validTo,
			})
			continue
		}

		filteredPrices := make([]store.PriceCandle, 0, len(prices))
		for _, p := range prices {
			ts := p.Datetime.Unix()
			if ts < validFrom || (validTo > 0 && ts > validTo) {
				continue
			}
			filteredPrices = append(filteredPrices, p)
		}
		filtered = append(filtered, filteredGroup{
			prices:    filteredPrices,
			validFrom: validFrom,
			validTo:   validTo,
		})
	}

	// Если все группы пустые — возвращаем nil
	hasData := false
	for _, fg := range filtered {
		if len(fg.prices) > 0 {
			hasData = true
			break
		}
	}
	if !hasData {
		return nil
	}

	// Сортируем каждую группу по datetime (входные данные могут быть не отсортированы)
	for i := range filtered {
		sort.Slice(filtered[i].prices, func(j, k int) bool {
			return filtered[i].prices[j].Datetime.Before(filtered[i].prices[k].Datetime)
		})
	}

	// Используем k-way merge для объединения отсортированных массивов
	// Результат сразу получается отсортированным
	result := kWayMerge(filtered)

	return result
}

// kWayMerge объединяет несколько отсортированных слайсов в один отсортированный результат.
// При пересечении периодов (одинаковый datetime) выбирается более поздний фьючерс (больший validFrom).
func kWayMerge(groups []filteredGroup) []*store.PriceCandle {
	// Подсчитываем общее количество элементов
	total := 0
	for _, g := range groups {
		total += len(g.prices)
	}
	if total == 0 {
		return nil
	}

	// Инициализируем heap с итераторами для каждой группы
	h := &priceHeap{
		items: make([]heapItem, 0, len(groups)),
	}
	for i, g := range groups {
		if len(g.prices) > 0 {
			heap.Push(h, heapItem{
				price:      &g.prices[0],
				groupIdx:   i,
				pos:        0,
				validFrom:  g.validFrom,
			})
		}
	}

	result := make([]*store.PriceCandle, 0, total)
	var lastDatetime int64

	for h.Len() > 0 {
		// Извлекаем минимальный элемент из heap
		item := heap.Pop(h).(heapItem)
		itemTs := item.price.Datetime.Unix()

		// Пропускаем дубликаты — оставляем только более поздний фьючерс
		if itemTs == lastDatetime {
			continue
		}
		lastDatetime = itemTs

		result = append(result, item.price)

		// Продвигаем итератор в этой группе
		nextPos := item.pos + 1
		if nextPos < len(groups[item.groupIdx].prices) {
			heap.Push(h, heapItem{
				price:      &groups[item.groupIdx].prices[nextPos],
				groupIdx:   item.groupIdx,
				pos:        nextPos,
				validFrom:  groups[item.groupIdx].validFrom,
			})
		}
	}

	return result
}

// heapItem представляет элемент в heap для k-way merge.
type heapItem struct {
	price     *store.PriceCandle
	groupIdx  int
	pos       int
	validFrom int64 // для определения приоритета при дубликатах
}

// priceHeap реализует heap.Interface для объединения отсортированных массивов.
type priceHeap struct {
	items []heapItem
}

func (h *priceHeap) Len() int { return len(h.items) }

func (h *priceHeap) Less(i, j int) bool {
	// Сравниваем по datetime
	if h.items[i].price.Datetime.Unix() != h.items[j].price.Datetime.Unix() {
		return h.items[i].price.Datetime.Before(h.items[j].price.Datetime)
	}
	// При одинаковом datetime выбираем больший validFrom (более поздний фьючерс)
	return h.items[i].validFrom > h.items[j].validFrom
}

func (h *priceHeap) Swap(i, j int) {
	h.items[i], h.items[j] = h.items[j], h.items[i]
}

func (h *priceHeap) Push(x interface{}) {
	h.items = append(h.items, x.(heapItem))
}

func (h *priceHeap) Pop() interface{} {
	old := h.items
	n := len(old)
	item := old[n-1]
	h.items = old[0 : n-1]
	return item
}

func getLastDayOfAppeal(s *store.Security) time.Time {
	if s.LastDayOfAppeal == nil {
		return time.Time{}
	}
	return *s.LastDayOfAppeal
}