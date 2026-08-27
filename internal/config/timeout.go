// Package config — общие константы/настройки приложения.
package config

import "time"

// Таймауты, вынесенные в единое место, чтобы не разъезжались по коду.
const (
	// GracefulShutdownTimeout — максимальное время ожидания штатного завершения движка
	// после сигнала остановки (SIGINT/SIGTERM). По истечении движок не успел закрыть
	// errChan (например, завис в HandleCandle) — выполняется принудительный выход.
	GracefulShutdownTimeout = 5 * time.Second

	// OrderPlaceTimeout — максимальное время на размещение ордера у брокера.
	// Защищает стратегию от бесконечного зависания в ожидании ответа (AC-ERR).
	OrderPlaceTimeout = 10 * time.Second
)
