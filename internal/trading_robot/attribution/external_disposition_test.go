package attribution

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Тесты external disposition (t-53, phase-3 task-3.3; REQ-011/CON-010, AC-HAPPY-003, AC-ERR-002):
// полное disposition на unresolved → external без book-эффекта; неполное → отказ store-уровня
// (валидация не дублируется сервисом), статус не меняется; идемпотентный повтор; конфликт ключа
// без замены сохранённого; disposition на attributed → conflict.

// fakeDispositionStore — in-memory audit-реестр dispositions. Валидация обязательных полей
// воспроизводит store (единственный владелец валидации — *store.RawTradeDispositionStore,
// покрытие — finam_raw_trade_store_test.go); фейк повторяет её для проверки pass-through пути
// AC-ERR-002 на уровне сервиса.
type fakeDispositionStore struct {
	mu         sync.Mutex
	byKey      map[string]*store.RawTradeDisposition
	insertErr  error
	validation bool
}

func newFakeDispositionStore() *fakeDispositionStore {
	return &fakeDispositionStore{byKey: map[string]*store.RawTradeDisposition{}}
}

func dispositionKeyOf(accountID, tradeID, key string) string {
	return accountID + "|" + tradeID + "|" + key
}

func (f *fakeDispositionStore) validate(d *store.RawTradeDisposition) error {
	if !f.validation {
		return nil
	}
	if d.DispositionKey == "" || d.Source == "" || d.Actor == "" || d.OccurredAt.IsZero() || d.Reason == "" {
		field := "source"
		switch {
		case d.DispositionKey == "":
			field = "disposition_key"
		case d.Actor == "":
			field = "actor"
		case d.OccurredAt.IsZero():
			field = "occurred_at"
		case d.Reason == "":
			field = "reason"
		}
		return &types.ScopeError{Field: field, Reason: "must not be empty"}
	}
	return nil
}

func (f *fakeDispositionStore) InsertDisposition(_ context.Context, accountID string, d *store.RawTradeDisposition) (store.RawDispositionInsertOutcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.validate(d); err != nil {
		return 0, err
	}
	if f.insertErr != nil {
		return 0, f.insertErr
	}
	key := dispositionKeyOf(accountID, d.BrokerTradeID, d.DispositionKey)
	if existing, ok := f.byKey[key]; ok {
		if existing.Source == d.Source && existing.Actor == d.Actor && existing.Reason == d.Reason &&
			existing.OccurredAt.Equal(d.OccurredAt) {
			return store.RawDispositionReplay, nil
		}
		return 0, &types.ContentConflictError{Entity: "raw trade disposition", Mismatches: []types.ContentConflictDetail{
			{Field: "actor", StoredValue: existing.Actor, IncomingValue: d.Actor},
		}}
	}
	stored := *d
	f.byKey[key] = &stored
	return store.RawDispositionInserted, nil
}

func (f *fakeDispositionStore) GetRawDisposition(_ context.Context, accountID, tradeID, key string) (*store.RawTradeDisposition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	d, ok := f.byKey[dispositionKeyOf(accountID, tradeID, key)]
	if !ok {
		return nil, errors.Wrapf(types.ErrNotFound, "disposition %s", key)
	}
	stored := *d
	return &stored, nil
}

func (f *fakeDispositionStore) GetDispositionsByAccount(_ context.Context, accountID string, filter store.RawDispositionFilter) ([]*store.RawTradeDisposition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.RawTradeDisposition
	for _, d := range f.byKey {
		if d.AccountID != accountID {
			continue
		}
		if filter.BrokerTradeID != nil && d.BrokerTradeID != *filter.BrokerTradeID {
			continue
		}
		stored := *d
		out = append(out, &stored)
	}
	return out, nil
}

func fullDispositionInput(key string) DispositionInput {
	return DispositionInput{
		Source:         "operator-console",
		Actor:          "operator-a",
		OccurredAt:     time.Date(2026, 10, 11, 12, 0, 0, 0, time.UTC),
		Reason:         "подтверждено отсутствие robot attribution по авторитетному source evidence",
		DispositionKey: key,
	}
}

func TestExternalDispositionService_AppliesExternalOnUnresolved(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-1"
	fake.addFact(newRawFact(accountID, tradeID))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)

	outcome, err := svc.ApplyDisposition(context.Background(), accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, ExternalApplied, outcome, "полный disposition → external (AC-HAPPY-003)")

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionExternal, fact.AttributionStatus)

	// История переходов фиксирует disposition-evidence (task-3.1).
	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	var ev Evidence
	require.NoError(t, json.Unmarshal(history[0].Evidence, &ev))
	assert.Equal(t, EvidenceSourceExternalDisposition, ev.Source)
	assert.Equal(t, "op-1", ev.DispositionKey)
	assert.Equal(t, "operator-a", ev.Actor)
}

// Book-эффекта у external нет по построению: сервис не имеет TradeApplier — external факт не
// меняет robot position (AC-HAPPY-003, CON-003). Проверка структурная: у ExternalDispositionService
// нет зависимостей apply-пути.

func TestExternalDispositionService_IdempotentReplay(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-2"
	fake.addFact(newRawFact(accountID, tradeID))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)
	ctx := context.Background()

	outcome, err := svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	require.Equal(t, ExternalApplied, outcome)

	// Идемпотентный повтор того же решения (тот же ключ) — ExternalReplay, статус не меняется.
	outcome, err = svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, ExternalReplay, outcome, "повтор с тем же ключом — идемпотентный возврат (CON-010)")

	fact, err := fake.GetRawTrade(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionExternal, fact.AttributionStatus)

	history, err := fake.GetAttributionHistory(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Len(t, history, 1, "повтор не создаёт новый переход статуса")
}

func TestExternalDispositionService_IncompleteDispositionRejected(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-3"
	fake.addFact(newRawFact(accountID, tradeID))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), &fakeDispositionStore{validation: true}, nil)

	in := fullDispositionInput("op-1")
	in.Actor = "" // нарушение минимального контракта (AC-ERR-002)
	outcome, err := svc.ApplyDisposition(context.Background(), accountID, tradeID, in)
	require.Error(t, err, "disposition без actor отклоняется")
	assert.Zero(t, outcome)
	var scopeErr *types.ScopeError
	require.True(t, errors.As(err, &scopeErr), "typed-ошибка валидации обязательных полей, got %v", err)
	assert.Equal(t, "actor", scopeErr.Field)

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionUnresolved, fact.AttributionStatus, "статус не меняется (AC-ERR-002)")
}

func TestExternalDispositionService_SameKeyDifferentContentConflictNoReplace(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-4"
	fake.addFact(newRawFact(accountID, tradeID))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)
	ctx := context.Background()

	outcome, err := svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	require.Equal(t, ExternalApplied, outcome)

	// Другое решение под тем же ключом: store отклоняет (CON-010), статус/решение не меняются.
	contradictory := fullDispositionInput("op-1")
	contradictory.Actor = "operator-b"
	contradictory.Reason = "другое решение"
	outcome, err = svc.ApplyDisposition(ctx, accountID, tradeID, contradictory)
	require.Error(t, err, "конфликтующее disposition отклонено")
	assert.Zero(t, outcome)
	var contentConflict *types.ContentConflictError
	require.True(t, errors.As(err, &contentConflict), "typed content conflict, got %v", err)

	fact, err := fake.GetRawTrade(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionExternal, fact.AttributionStatus)
}

func TestExternalDispositionService_AlreadyExternalDifferentKeyConflict(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-5"
	fake.addFact(newRawFact(accountID, tradeID))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)
	ctx := context.Background()

	outcome, err := svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	require.Equal(t, ExternalApplied, outcome)

	// Повторный external по тому же факту с другим ключом — конфликтующее решение не заменяет
	// сохранённое (CON-010): typed error, статус не меняется.
	outcome, err = svc.ApplyDisposition(ctx, accountID, tradeID, fullDispositionInput("op-2"))
	require.Error(t, err)
	assert.Zero(t, outcome)
	var conflictErr *ExternalDispositionConflictError
	require.True(t, errors.As(err, &conflictErr), "typed-ошибка конфликта ключа, got %v", err)
	assert.Equal(t, "op-1", conflictErr.ExistingKey, "diagnostics указывает сохранённое решение")
	assert.Equal(t, "op-2", conflictErr.IncomingKey)

	fact, err := fake.GetRawTrade(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionExternal, fact.AttributionStatus, "сохранённое решение не заменяется")
}

func TestExternalDispositionService_OnAttributedMarksConflict(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-6"
	fact := newRawFact(accountID, tradeID)
	fake.addFact(fact)
	// Факт уже attributed (доказанная robot attribution).
	_, err := fake.MarkAttributedWithEvidence(context.Background(), accountID, tradeID,
		store.RawAttributionUnresolved, mustMarshal(orderEvidence("ord-1", "i", "p", "r")))
	require.NoError(t, err)

	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)

	outcome, err := svc.ApplyDisposition(context.Background(), accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, ExternalConflictRecorded, outcome, "disposition на attributed — несовместимое позднее evidence → conflict (REQ-011)")

	got, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, got.AttributionStatus)

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 2, "сохранённая attribution и conflict-переход обе в истории (CON-010)")
	assert.Equal(t, store.RawAttributionAttributed, history[0].ToStatus)
	assert.Equal(t, store.RawAttributionConflict, history[1].ToStatus)
	var conflictEv Evidence
	require.NoError(t, json.Unmarshal(history[1].Evidence, &conflictEv))
	assert.Equal(t, "op-1", conflictEv.DispositionKey, "disposition-evidence связан с audit-записью")
}

func TestExternalDispositionService_OnConflictAppendsAuditWithoutStatusChange(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-ext-7"
	fact := newRawFact(accountID, tradeID)
	fact.AttributionStatus = store.RawAttributionConflict
	fake.addFact(fact)
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)

	outcome, err := svc.ApplyDisposition(context.Background(), accountID, tradeID, fullDispositionInput("op-1"))
	require.NoError(t, err)
	assert.Equal(t, ExternalConflictRecorded, outcome, "разрешение конфликта — вне scope T-53; disposition дописывается в audit")

	got, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, got.AttributionStatus, "статус не меняется (conflict→conflict)")

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Len(t, history, 1, "запись conflict-переходов не блокируется (task-3.1)")
}

func TestExternalDispositionService_MissingFactNotFound(t *testing.T) {
	fake := newFakeAttributionStore()
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)

	outcome, err := svc.ApplyDisposition(context.Background(), "acc-1", "rt-missing", fullDispositionInput("op-1"))
	// Audit-запись для несуществующего факта невозможна (FK): typed not found, статус-путь не выполняется.
	require.Error(t, err)
	assert.Zero(t, outcome)
	assert.True(t, errors.Is(err, types.ErrNotFound), "неизвестный факт — not found, got %v", err)
}
