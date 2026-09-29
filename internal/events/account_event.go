package events

// TopicAccountUpdated — топик события изменения среза счёта (account-streaming, t-35, require 17).
const TopicAccountUpdated = "account.state.updated"

// AccountEvent — событие изменения среза счёта (t-35, require 17): публикуется редуктором на
// in-memory шину ОПЦИОНАЛЬНО (для будущей риск-аллокации/мониторинга). Если потребителей шины на
// этот этап не требуется — публикация выносится в backlog, но тип остаётся в internal/events
// (образец PositionEvent: реализует Event.Topic()).
type AccountEvent struct {
	EventBase
	AccountID        string // FINAM_ACCOUNT_ID
	Equity           string // десятичное значение среза, строкой (без потери точности, AC-HAPPY.5)
	UnrealizedProfit string
	Seq              int64 // монотонный per-account seq события (для сопоставления с журналом)
}

// Topic возвращает топик события счёта.
func (a *AccountEvent) Topic() string { return TopicAccountUpdated }
