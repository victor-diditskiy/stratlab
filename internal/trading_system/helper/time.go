package helper

import "github.com/victor-diditskiy/finam-downloader/internal/store"

func GetPriceTimeInMinutes(price *store.PriceCandle) int {
	priceHour := price.Datetime.Hour()
	priceMin := price.Datetime.Minute()
	timeInMinutes := priceHour*60 + priceMin
	return timeInMinutes
}
