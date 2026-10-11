package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	stderrors "errors"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Интеграционные тесты raw trade ledger (t-53, phase-1 task-1.1/1.2): account-scoped изоляция
// (AC-EDGE-003), арбитраж по IDENTITY-REQ-009 (совместимый повтор/несовместимое содержимое),
// CAS-переходы attribution_status (REQ-015), неизменяемость first_received_at (REQ-009/AC-EDGE-001),
// отсутствие частичного состояния при отказе вставки (AC-ERR-001 store-уровень), durable реестр
// source passes (REQ-019), идемпотентность/конфликт dispositions (REQ-011/CON-010, AC-ERR-002).
// Запуск: TEST_DATABASE_URL (только тестовая БД; testdb.URL fail-fast внутри isolatedRawSchema).

// setupRawTradeTestDB подключает integration-тест к тестовой БД и регистрирует cleanup новых
// t-53 таблиц по test account scope (child → parent: dispositions → trades → passes).
func setupRawTradeTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	t.Parallel()
	if testing.Short() {
		t.Skip("raw store integration requires test database")
	}
	db := isolatedRawSchema(t)
	return db, uuid.NewString()
}

// newRawTrade — минимальный валидный fixture raw-факта.
func newRawTrade(brokerTradeID string, firstReceivedAt time.Time) *RawTrade {
	return &RawTrade{
		BrokerTradeID:       brokerTradeID,
		Symbol:              "SBER@RTSX",
		Side:                "BUY",
		Quantity:            decimal.NewFromFloat(10.5),
		Price:               decimal.NewFromFloat(123.45),
		BrokerTransactionAt: firstReceivedAt.Add(-time.Second),
		FirstReceivedAt:     firstReceivedAt,
		SourceKind:          RawSourceKindLive,
		PayloadVersion:      1,
		NormalizedPayload:   json.RawMessage(`{"symbol":"SBER@RTSX","side":"BUY"}`),
	}
}

// TestRawTradeStore_InsertAndGet — REQ-001: факт durable-сохранён со всеми обязательными полями
// (identity, instrument, side, точные quantity/price, broker time, first durable receive time,
// provenance, версионированный payload) и дефолтным статусом unresolved (REQ-004).
func TestRawTradeStore_InsertAndGet(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	receivedAt := time.Now().UTC().Truncate(time.Microsecond)

	trade := newRawTrade("rt-1", receivedAt)
	trade.GenerationID = ptrString("gen-1")
	outcome, err := stores.InsertRawTrade(ctx, accountID, trade)
	require.NoError(t, err)
	assert.Equal(t, RawTradeInserted, outcome)

	got, err := stores.GetRawTrade(ctx, accountID, "rt-1")
	require.NoError(t, err)
	assert.Equal(t, "rt-1", got.BrokerTradeID)
	assert.Equal(t, accountID, got.AccountID)
	assert.Equal(t, "SBER@RTSX", got.Symbol)
	assert.Equal(t, "BUY", got.Side)
	assert.True(t, got.Quantity.Equal(decimal.NewFromFloat(10.5)), "дробный quantity сохранён без потери")
	assert.True(t, got.Price.Equal(decimal.NewFromFloat(123.45)))
	assert.Equal(t, receivedAt.Unix(), got.FirstReceivedAt.Unix())
	assert.Equal(t, RawSourceKindLive, got.SourceKind)
	require.NotNil(t, got.GenerationID)
	assert.Equal(t, "gen-1", *got.GenerationID)
	assert.Equal(t, RawAttributionUnresolved, got.AttributionStatus, "новый факт без evidence — unresolved (REQ-004)")
	assert.Equal(t, 1, got.PayloadVersion)
	assert.JSONEq(t, `{"symbol":"SBER@RTSX","side":"BUY"}`, string(got.NormalizedPayload))
	assert.False(t, got.CreatedAt.IsZero())
}

// TestRawTradeStore_AccountIsolation — AC-EDGE-003: одинаковые broker trade IDs в разных accounts
// изолированы; scoped чтение не раскрывает факты другого account (IDENTITY-AC-009 на новом ledger).
func TestRawTradeStore_AccountIsolation(t *testing.T) {
	db, accountA := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	accountB := accountA + "-b"
	t.Cleanup(func() {
		for _, statement := range []string{
			`DELETE FROM finam_raw_trade_dispositions WHERE account_id=$1`,
			`DELETE FROM finam_raw_trades WHERE account_id=$1`,
		} {
			if _, err := db.Exec(statement, accountB); err != nil {
				t.Errorf("test database cleanup accountB: %v", err)
			}
		}
	})

	now := time.Now().UTC()
	// Один и тот же broker_trade_id в двух accounts — намеренная fixture изоляции.
	tradeA := newRawTrade("rt-shared", now)
	tradeA.Price = decimal.NewFromFloat(100)
	_, err := stores.InsertRawTrade(ctx, accountA, tradeA)
	require.NoError(t, err)
	tradeB := newRawTrade("rt-shared", now)
	tradeB.Price = decimal.NewFromFloat(200)
	_, err = stores.InsertRawTrade(ctx, accountB, tradeB)
	require.NoError(t, err)

	gotA, err := stores.GetRawTrade(ctx, accountA, "rt-shared")
	require.NoError(t, err)
	assert.True(t, gotA.Price.Equal(decimal.NewFromFloat(100)), "account A видит свой факт")
	gotB, err := stores.GetRawTrade(ctx, accountB, "rt-shared")
	require.NoError(t, err)
	assert.True(t, gotB.Price.Equal(decimal.NewFromFloat(200)), "account B видит свой факт")

	factsA, err := stores.GetRawTradesByAccount(ctx, accountA, RawTradeFilter{})
	require.NoError(t, err)
	for _, f := range factsA {
		assert.Equal(t, accountA, f.AccountID, "scoped чтение возвращает только факты своего счёта")
	}
	var found int
	for _, f := range factsA {
		if f.BrokerTradeID == "rt-shared" {
			found++
		}
	}
	assert.Equal(t, 1, found, "факт счёта B не виден в scoped чтении счёта A")
}

// TestRawTradeStore_CompatibleReplay_KeepsFirstFact — IDENTITY-REQ-009: совместимый повтор —
// идемпотентный возврат существующего факта; факт не изменяется (first_received_at REQ-009,
// replay не сбрасывает возраст, AC-EDGE-001). Различие source_kind/generation_id между попытками
// одного факта конфликтом не является (REQ-017, F-005).
func TestRawTradeStore_CompatibleReplay_KeepsFirstFact(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	firstReceived := time.Now().UTC().Truncate(time.Microsecond)

	first := newRawTrade("rt-replay", firstReceived)
	first.GenerationID = ptrString("gen-live")
	outcome, err := stores.InsertRawTrade(ctx, accountID, first)
	require.NoError(t, err)
	require.Equal(t, RawTradeInserted, outcome)

	replay := newRawTrade("rt-replay", firstReceived.Add(time.Minute))
	replay.BrokerTransactionAt = first.BrokerTransactionAt
	replay.SourceKind = RawSourceKindReplay
	replay.GenerationID = ptrString("gen-replay-2")
	outcome, err = stores.InsertRawTrade(ctx, accountID, replay)
	require.NoError(t, err)
	assert.Equal(t, RawTradeCompatibleReplay, outcome, "совместимый повтор — replay, не новая вставка")

	got, err := stores.GetRawTrade(ctx, accountID, "rt-replay")
	require.NoError(t, err)
	assert.Equal(t, RawSourceKindLive, got.SourceKind, "сохранённый факт не изменяется повтором")
	require.NotNil(t, got.GenerationID)
	assert.Equal(t, "gen-live", *got.GenerationID)
	assert.Equal(t, firstReceived.Unix(), got.FirstReceivedAt.Unix(), "replay не сбрасывает первый durable intake (REQ-009)")
}

// TestRawTradeStore_IncompatibleContent_Conflict — IDENTITY-REQ-009/AC-EDGE-002: несовместимое
// содержимое — typed ContentConflictError; факт не переписывается, статус и первый intake сохраняются.
func TestRawTradeStore_IncompatibleContent_Conflict(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	firstReceived := time.Now().UTC().Truncate(time.Microsecond)

	first := newRawTrade("rt-conflict", firstReceived)
	outcome, err := stores.InsertRawTrade(ctx, accountID, first)
	require.NoError(t, err)
	require.Equal(t, RawTradeInserted, outcome)

	contradictory := newRawTrade("rt-conflict", firstReceived.Add(time.Minute))
	contradictory.Price = decimal.NewFromFloat(999.99)
	outcome, err = stores.InsertRawTrade(ctx, accountID, contradictory)
	require.Error(t, err, "несовместимое содержимое должно быть отклонено")
	assert.Zero(t, outcome)
	var contentConflict *types.ContentConflictError
	require.True(t, stderrors.As(err, &contentConflict), "ошибка — typed content conflict, got %v", err)
	assert.Equal(t, "raw trade", contentConflict.Entity)
	require.NotEmpty(t, contentConflict.Mismatches, "конфликт сохраняет сравниваемые evidence")
	var fields []string
	for _, m := range contentConflict.Mismatches {
		fields = append(fields, m.Field)
	}
	assert.Contains(t, fields, "price")

	got, err := stores.GetRawTrade(ctx, accountID, "rt-conflict")
	require.NoError(t, err, "первый факт остаётся доступным")
	assert.True(t, got.Price.Equal(decimal.NewFromFloat(123.45)), "факт не переписывается")
	assert.Equal(t, RawAttributionConflict, got.AttributionStatus)
	assert.Equal(t, firstReceived.Unix(), got.FirstReceivedAt.Unix())
}

// TestRawTradeStore_CAS_StatusTransitions — REQ-015 (последовательная эмуляция конкурентного
// resolver'а): переход фиксируется только при совпадении ожидаемого статуса; повторный переход
// проигравшего с несоответствующим ожиданием — typed error с текущим (победившим) статусом.
func TestRawTradeStore_CAS_StatusTransitions(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)

	_, err := stores.InsertRawTrade(ctx, accountID, newRawTrade("rt-cas", time.Now().UTC()))
	require.NoError(t, err)

	// Победитель: unresolved → attributed.
	winner, err := stores.MarkAttributed(ctx, accountID, "rt-cas", RawAttributionUnresolved)
	require.NoError(t, err)
	assert.Equal(t, RawAttributionAttributed, winner.AttributionStatus)

	// Проигравший конкурент повторяет переход от устаревшего ожидания — typed conflict с текущим статусом.
	loser, err := stores.MarkAttributed(ctx, accountID, "rt-cas", RawAttributionUnresolved)
	require.Nil(t, loser)
	require.Error(t, err)
	var statusConflict *AttributionStatusConflictError
	require.True(t, stderrors.As(err, &statusConflict), "ошибка — typed attribution status conflict, got %v", err)
	assert.Equal(t, RawAttributionAttributed, statusConflict.Current, "проигравший перечитывает результат победителя")

	// Несовместимый конкурент → conflict (REQ-015).
	conflicted, err := stores.MarkConflict(ctx, accountID, "rt-cas", RawAttributionAttributed)
	require.NoError(t, err)
	assert.Equal(t, RawAttributionConflict, conflicted.AttributionStatus)

	// Из conflict в external напрямую нельзя (несоответствующее ожидание).
	_, err = stores.MarkExternal(ctx, accountID, "rt-cas", RawAttributionUnresolved)
	require.Error(t, err)
	require.True(t, stderrors.As(err, &statusConflict))
	assert.Equal(t, RawAttributionConflict, statusConflict.Current)

	// Неизвестный факт — not found, а не статусный конфликт.
	_, err = stores.MarkAttributed(ctx, accountID, "rt-missing", RawAttributionUnresolved)
	require.Error(t, err)
	assert.True(t, errors.Is(err, types.ErrNotFound), "неизвестный факт — not found, got %v", err)
}

// TestRawTradeStore_InsertFailure_NoPartialState — AC-ERR-001 (store-уровень): невозможность вставки
// не оставляет частичное состояние; последующий независимый fact получает отдельную успешную попытку.
func TestRawTradeStore_InsertFailure_NoPartialState(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)

	broken := newRawTrade("rt-fail", time.Now().UTC())
	broken.PayloadVersion = 0 // нарушение валидации REQ-001 (версия payload обязательна)
	outcome, err := stores.InsertRawTrade(ctx, accountID, broken)
	require.Error(t, err)
	assert.Zero(t, outcome)

	_, err = stores.GetRawTrade(ctx, accountID, "rt-fail")
	require.Error(t, err, "частичное состояние отсутствует")
	assert.True(t, errors.Is(err, types.ErrNotFound), "факт не представлен как durable, got %v", err)

	// Последующий независимый fact обрабатывается отдельно.
	next := newRawTrade("rt-next", time.Now().UTC())
	outcome, err = stores.InsertRawTrade(ctx, accountID, next)
	require.NoError(t, err)
	assert.Equal(t, RawTradeInserted, outcome, "ошибка одного fact не прекращает обработку независимых facts (REQ-006)")
}

// TestRawTradeStore_FirstReceivedAt_Immutable — REQ-009/CON-004/AC-EDGE-001: первый durable intake
// неизменяем при replay через store API; легитимный CAS-переход статуса возраст
// не меняет.
func TestRawTradeStore_FirstReceivedAt_Immutable(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	firstReceived := time.Now().UTC().Truncate(time.Microsecond)

	_, err := stores.InsertRawTrade(ctx, accountID, newRawTrade("rt-age", firstReceived))
	require.NoError(t, err)

	// Повтор через публичный store API не может заменить первое receive time.
	replay := newRawTrade("rt-age", firstReceived)
	replay.FirstReceivedAt = firstReceived.Add(time.Hour)
	outcome, err := stores.InsertRawTrade(ctx, accountID, replay)
	require.NoError(t, err)
	require.Equal(t, RawTradeCompatibleReplay, outcome)

	// Легитимный CAS-переход не меняет возраст.
	got, err := stores.MarkAttributed(ctx, accountID, "rt-age", RawAttributionUnresolved)
	require.NoError(t, err)
	assert.Equal(t, firstReceived.Unix(), got.FirstReceivedAt.Unix(), "переход статуса не сбрасывает возраст (CON-004)")
}

// TestRawTradeStore_GetByAccount_FilterAndOrder — REQ-009/REQ-010: выборка счёта упорядочена по
// first_received_at (возраст quarantine), фильтр attribution_status читает quarantine отдельно.
func TestRawTradeStore_GetByAccount_FilterAndOrder(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	base := time.Now().UTC().Truncate(time.Microsecond)

	for i, id := range []string{"rt-old", "rt-mid", "rt-new"} {
		trade := newRawTrade(id, base.Add(time.Duration(i)*time.Minute))
		_, err := stores.InsertRawTrade(ctx, accountID, trade)
		require.NoError(t, err)
	}

	// Переводим средний факт в attributed — фильтр unresolved его не возвращает.
	_, err := stores.MarkAttributed(ctx, accountID, "rt-mid", RawAttributionUnresolved)
	require.NoError(t, err)

	unresolvedStatus := RawAttributionUnresolved
	facts, err := stores.GetRawTradesByAccount(ctx, accountID, RawTradeFilter{AttributionStatus: &unresolvedStatus})
	require.NoError(t, err)
	require.Len(t, facts, 2, "фильтр по attribution_status отдаёт только quarantine-факты")
	assert.Equal(t, "rt-old", facts[0].BrokerTradeID, "упорядочивание по first_received_at ASC")
	assert.Equal(t, "rt-new", facts[1].BrokerTradeID)

	all, err := stores.GetRawTradesByAccount(ctx, accountID, RawTradeFilter{Limit: 2})
	require.NoError(t, err)
	require.Len(t, all, 2, "пагинация по образцу репозитория")
	assert.Equal(t, "rt-old", all[0].BrokerTradeID)
}

// TestRawTradeStore_SourcePasses_Lifecycle — REQ-019: durable реестр source passes —
// открытие (running), завершение с outcome, идемпотентный повтор finish, конфликт исходов, unknown pass.
func TestRawTradeStore_SourcePasses_Lifecycle(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawSourcePassStore(db)
	started := time.Now().UTC().Truncate(time.Microsecond)

	pass := &RawSourcePass{
		AccountID:    accountID,
		SourceKind:   RawSourceKindCatchUp,
		GenerationID: ptrString("gen-pass-1"),
		StartedAt:    started,
	}
	require.NoError(t, stores.InsertSourcePass(ctx, pass))
	require.Greater(t, pass.ID, int64(0), "проход сохранён durable с идентификатором")
	assert.Equal(t, RawPassRunning, pass.Outcome)

	require.NoError(t, stores.FinishSourcePass(ctx, accountID, pass.ID, RawPassCompleted, started.Add(time.Minute)))

	// Повторный finish с тем же исходом — идемпотентный no-op (повтор после сбоя записи).
	require.NoError(t, stores.FinishSourcePass(ctx, accountID, pass.ID, RawPassCompleted, started.Add(2*time.Minute)))

	// Другой исход не заменяет сохранённый (CON-011).
	err := stores.FinishSourcePass(ctx, accountID, pass.ID, RawPassFailed, started.Add(3*time.Minute))
	require.Error(t, err)
	var contentConflict *types.ContentConflictError
	require.True(t, stderrors.As(err, &contentConflict), "несовместимый исход — typed conflict, got %v", err)

	// Неизвестный проход — not found.
	err = stores.FinishSourcePass(ctx, accountID, 999999, RawPassCompleted, started)
	require.Error(t, err)
	assert.True(t, errors.Is(err, types.ErrNotFound), "unknown pass — not found, got %v", err)
}

// TestRawTradeDispositionStore_IdempotentInsertAndConflict — REQ-011/CON-010 (AC-ERR-002 store-уровень,
// AC-HAPPY-003 store-часть): полное disposition сохраняется идемпотентно; неполное отклоняется;
// конфликтующее не заменяет сохранённое; вставка disposition сама по себе не меняет attribution_status
// (book-эффекты — путь phase-3).
func TestRawTradeDispositionStore_IdempotentInsertAndConflict(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	tradeStore := NewRawTradeStore(db)
	dispositions := NewRawTradeDispositionStore(db)
	receivedAt := time.Now().UTC().Truncate(time.Microsecond)

	_, err := tradeStore.InsertRawTrade(ctx, accountID, newRawTrade("rt-disp", receivedAt))
	require.NoError(t, err)

	decisionAt := receivedAt.Add(5 * time.Minute)
	disposition := &RawTradeDisposition{
		AccountID:      accountID,
		BrokerTradeID:  "rt-disp",
		DispositionKey: "operator-2026-10-10-1",
		Disposition:    RawDispositionExternal,
		Source:         "operator-console",
		Actor:          "operator-a",
		OccurredAt:     decisionAt,
		Reason:         "подтверждено отсутствие robot attribution по авторитетному source evidence",
	}
	outcome, err := dispositions.InsertDisposition(ctx, accountID, disposition)
	require.NoError(t, err)
	assert.Equal(t, RawDispositionInserted, outcome)
	require.Greater(t, disposition.ID, int64(0))

	// Идемпотентный повтор с тем же ключом и содержимым — возврат сохранённого решения.
	replay := &RawTradeDisposition{
		AccountID:      accountID,
		BrokerTradeID:  "rt-disp",
		DispositionKey: "operator-2026-10-10-1",
		Disposition:    RawDispositionExternal,
		Source:         "operator-console",
		Actor:          "operator-a",
		OccurredAt:     decisionAt,
		Reason:         "подтверждено отсутствие robot attribution по авторитетному source evidence",
	}
	outcome, err = dispositions.InsertDisposition(ctx, accountID, replay)
	require.NoError(t, err)
	assert.Equal(t, RawDispositionReplay, outcome, "повтор с тем же ключом — идемпотентный возврат")
	stored, err := dispositions.GetRawDisposition(ctx, accountID, "rt-disp", "operator-2026-10-10-1")
	require.NoError(t, err)
	assert.Equal(t, disposition.ID, stored.ID, "сохранённая запись не дублируется и не заменяется")
	assert.Equal(t, disposition.CreatedAt.Unix(), stored.CreatedAt.Unix())

	// Конфликтующее решение с тем же ключом не заменяет сохранённое (CON-010).
	contradictory := &RawTradeDisposition{
		AccountID:      accountID,
		BrokerTradeID:  "rt-disp",
		DispositionKey: "operator-2026-10-10-1",
		Disposition:    RawDispositionExternal,
		Source:         "operator-console",
		Actor:          "operator-b",
		OccurredAt:     decisionAt.Add(time.Minute),
		Reason:         "другое решение",
	}
	outcome, err = dispositions.InsertDisposition(ctx, accountID, contradictory)
	require.Error(t, err, "конфликтующее disposition отклонено")
	assert.Zero(t, outcome)
	var contentConflict *types.ContentConflictError
	require.True(t, stderrors.As(err, &contentConflict), "ошибка — typed content conflict, got %v", err)
	stored, err = dispositions.GetRawDisposition(ctx, accountID, "rt-disp", "operator-2026-10-10-1")
	require.NoError(t, err)
	assert.Equal(t, "operator-a", stored.Actor, "сохранённое решение не заменяется")

	// Неполное disposition отклоняется (AC-ERR-002): обязательные source/actor/time/reason.
	incomplete := &RawTradeDisposition{
		AccountID:      accountID,
		BrokerTradeID:  "rt-disp",
		DispositionKey: "operator-2026-10-10-2",
		Disposition:    RawDispositionExternal,
		Source:         "operator-console",
		OccurredAt:     decisionAt,
		Reason:         "нет actor",
	}
	outcome, err = dispositions.InsertDisposition(ctx, accountID, incomplete)
	require.Error(t, err, "disposition без actor отклоняется")
	assert.Zero(t, outcome)
	var scopeErr *types.ScopeError
	require.True(t, stderrors.As(err, &scopeErr), "ошибка валидации обязательных полей, got %v", err)
	assert.Equal(t, "actor", scopeErr.Field)

	// Вставка disposition не меняет attribution_status (нет book-эффектов на store-уровне).
	got, err := tradeStore.GetRawTrade(ctx, accountID, "rt-disp")
	require.NoError(t, err)
	assert.Equal(t, RawAttributionUnresolved, got.AttributionStatus,
		"external устанавливается только явным CAS (MarkExternal) на пути phase-3 (REQ-011)")

	// Чтение аудита — account-scoped.
	list, err := dispositions.GetDispositionsByAccount(ctx, accountID, RawDispositionFilter{})
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "operator-2026-10-10-1", list[0].DispositionKey)
}

func ptrString(v string) *string { return &v }
