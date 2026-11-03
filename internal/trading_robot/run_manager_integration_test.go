package trading_robot

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// t-30 ф.5 (AC-HAPPY.1/2, AC-EDGE.7/8, AC-EDGE.2/3): интеграционное подтверждение инвариантов
// владения на РЕАЛЬНОЙ БД через RunManager — два независимых «рантайма» (два RunManager) на общей БД.
// Хранение-уровневые атомарности AcquireRun/уникального индекса уже покрыты в internal/store
// (TestAcquireRun_ConcurrentRace → EDGE.1, TakeoverAndErrLeaseHeld → EDGE.7, TakeoverExpired → EDGE.8,
// AmIOwner → HAPPY.3/EDGE.2/3); здесь проверяется их сквозное проявление через RunManager.AmIOwner.
//
// AC-EDGE.10 (lease-off не в мульти-рантайм проде) документировано в requirements/constraints (t-30)
// и защищено тем, что прод-модель всегда использует валидный lease (lease-on); семантика NULL-lease
// для одноинстансных прогонов уже покрыта в store (TestAcquireRun_LeaseOff / LegacyNullLease).
// AC-HAPPY.7 (стейл-run не торгует: teardown Stop(ReasonLeaseLost) без MarkError/backoff) покрыто
// юнит-тестами супервизора (supervisor_lease_test: dropRenew → onTerm lease_lost; путь старта EDGE.9).
func TestRunManager_MultiInstance_OwnershipOnSharedDB(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	svc := NewRobotService("account-1", st.Robots)
	ctx := context.Background()

	r1 := ensureIntegrationRobot(t, svc, ctx, "mr-robot-1")
	r2 := ensureIntegrationRobot(t, svc, ctx, "mr-robot-2")

	instA := NewRunManager("account-1", st.Runs)
	instB := NewRunManager("account-1", st.Runs)

	now := time.Now().UTC()
	ttl := 200 * time.Millisecond

	// A захватывает r1.
	runA, err := instA.StartRun(ctx, r1.ID, "inst-a", ttl, now)
	require.NoError(t, err)

	// A владеет своим run (HAPPY.3, кросс-инстансно через AmIOwner).
	owner, err := instA.AmIOwner(ctx, runA.ID, "inst-a")
	require.NoError(t, err)
	assert.True(t, owner, "A владеет своим run r1")

	// B пытается забрать r1 при живом A → ErrLeaseHeld (EDGE.7), владения не получает.
	_, err = instB.StartRun(ctx, r1.ID, "inst-b", ttl, now)
	require.ErrorIs(t, err, store.ErrLeaseHeld, "живой владелец A не отдаёт r1")
	ownerB, err := instB.AmIOwner(ctx, runA.ID, "inst-b")
	require.NoError(t, err)
	assert.False(t, ownerB, "B не владеет чужим run r1")

	// B независимо владеет r2 (HAPPY.1/2 — два рантайма, разные роботы, без блокировки).
	runB, err := instB.StartRun(ctx, r2.ID, "inst-b", ttl, now)
	require.NoError(t, err)
	owner, err = instB.AmIOwner(ctx, runB.ID, "inst-b")
	require.NoError(t, err)
	assert.True(t, owner, "B владеет своим роботом r2")

	// Истечение lease A → A теряет владение r1, B перехватывает r1 (EDGE.8).
	time.Sleep(400 * time.Millisecond)
	owner, err = instA.AmIOwner(ctx, runA.ID, "inst-a")
	require.NoError(t, err)
	assert.False(t, owner, "по истечении lease A не владеет r1")

	runA2, err := instB.StartRun(ctx, r1.ID, "inst-b", ttl, now)
	require.NoError(t, err)
	require.NotEmpty(t, runA2.ID, "B перехватывает r1 после истечения lease A")
	owner, err = instB.AmIOwner(ctx, runA2.ID, "inst-b")
	require.NoError(t, err)
	assert.True(t, owner, "B теперь владеет перехваченным r1")
}

// ensureIntegrationRobot регистрирует робота (find-or-create) с заданным именем.
func ensureIntegrationRobot(t *testing.T, svc *RobotService, ctx context.Context, name string) *store.Robot {
	t.Helper()
	rc := &RobotConfig{
		AccountID:    "account-1",
		Name:         name,
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Config:       &trading_system.FuturesUniversalClassicConfig{Version: "1", InstrumentType: "CNY", StartCapital: 100, LongThreshold: 0.5, ShortThreshold: -0.5},
	}
	r, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	return r
}
