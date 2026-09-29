// account_event.go — сущности account-streaming: журнал событий счёта и актуальный снепшот
// (spec/t-35. account-streaming, require 12; phase-1, task-1.2).
//
// Канон всех данных — Payload (JSONB): детерминированная сериализация доменного AccountState
// (см. internal/account_stream/state.go). Материализованные колонки Equity/UnrealizedProfit —
// только в AccountSnapshot (require 12), для удобства и индексации; источник истины — Payload.
package store

import (
	"time"

	"github.com/shopspring/decimal"
)

// AccountEvent — событие счёта: один изменённый срез состояния счёта в append-only журнале.
// Идентичные кадры не персистятся (reducer); seq — монотонный per-account, генерится в reducer.
type AccountEvent struct {
	ID         int64            // внутренний id (BIGSERIAL)
	AccountID  string           // FINAM_ACCOUNT_ID
	Seq        int64            // монотонный per-account
	OccurredAt time.Time        // время приёма кадра в reducer (time.Now(), proto среза времени не даёт)
	Payload    []byte           // полный нормализованный срез (канон)
	CreatedAt  time.Time        // created_at из БД
}

// AccountSnapshot — актуальный снепшот счёта (PK account_id). Seq — чекпоинт = seq последнего
// события; Payload — ЕДИНАЯ сериализация AccountState (снепшот == payload последнего события,
// AC-HAPPY.4; без пере-сериализации, см. constraints «Нормализация»).
type AccountSnapshot struct {
	AccountID        string          // FINAM_ACCOUNT_ID
	Seq              int64           // чекпоинт = seq последнего события
	EventID          int64           // id события-источника (FK на account_events)
	Equity           decimal.Decimal // материализованная (канон — Payload)
	UnrealizedProfit decimal.Decimal // материализованная (канон — Payload)
	Payload          []byte          // единая сериализация (== payload события)
	CalculatedAt     time.Time       // calculated_at (время пересчёта снепшота)
}
