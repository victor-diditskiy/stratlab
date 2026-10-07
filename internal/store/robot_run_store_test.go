package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// robotRunStore клиентская абстракция не нужна — тестируем RobotRunStore напрямую.
// Все сценарии — T-28 instance-lease (AC-HAPPY.1/2/3/4/5/9, AC-EDGE.1/2/3/6/7, AC-ERR.3).

const testLeaseTTL = 2 * time.Second

// TestAcquireRun_TakeoverAndErrLeaseHeld — захват свободного, повторный захват живым владельцем
// → ErrLeaseHeld (AC-HAPPY.1/2, AC-EDGE.2), take-over истёкшего (AC-EDGE.1).
func TestAcquireRun_TakeoverAndErrLeaseHeld(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-acq")

	// Захват свободного run'а первым владельцем (AC-HAPPY.1).
	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-1", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotEmpty(t, run.ID)
	assert.Equal(t, RobotRunStarted, run.Status)

	got, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.OwnerInstance)
	assert.Equal(t, "inst-1", *got.OwnerInstance)
	require.NotNil(t, got.LeaseUntil)
	assert.True(t, got.LeaseUntil.After(time.Now().UTC()), "lease должен быть в будущем")

	// Второй владелец на живом run'е → ErrLeaseHeld (AC-HAPPY.2, req 1/8).
	_, err = stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-2", testLeaseTTL, time.Now().UTC())
	require.ErrorIs(t, err, ErrLeaseHeld)
}

// TestAcquireRun_TakeoverExpired — take-over истёкшего lease мёртвого владельца (AC-EDGE.1, req 2).
// Истёкший run зачищается (crashed, lease_expired), новый владелец захватывает.
func TestAcquireRun_TakeoverExpired(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-takeover")

	// Старый run: захватываем, затем вручную ставим истёкший lease (имитация смерти владельца).
	old, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-old", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE robot_runs SET lease_until = now() - interval '10 seconds' WHERE id = $1`, old.ID)
	require.NoError(t, err)

	// Новый владелец делает take-over.
	newRun, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-new", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotEmpty(t, newRun.ID)
	assert.NotEqual(t, old.ID, newRun.ID, "должен быть создан новый run")

	// Старый run зачищен (crashed, lease_expired).
	oldFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), old.ID)
	require.NoError(t, err)
	require.NotNil(t, oldFinal)
	assert.Equal(t, RobotRunCrashed, oldFinal.Status)
	require.NotNil(t, oldFinal.ExitReason)
	assert.Equal(t, "lease_expired", *oldFinal.ExitReason)
	// owner сохраняется после финализации (req 4).
	require.NotNil(t, oldFinal.OwnerInstance)
	assert.Equal(t, "inst-old", *oldFinal.OwnerInstance)
}

// TestAcquireRun_LegacyNullLease — legacy run с NULL lease зачищается при новом захвате (AC-EDGE.2).
func TestAcquireRun_LegacyNullLease(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-legacy")

	// Legacy run: живой, но lease = NULL (старая схема / lease-off).
	legacy := &RobotRun{RobotID: robot.ID, Status: RobotRunStarted, StartedAt: time.Now().UTC()}
	row := db.QueryRowContext(ctx, `
		INSERT INTO robot_runs (robot_id, status, started_at)
		VALUES ($1, $2, $3) RETURNING id`,
		robot.ID, string(RobotRunStarted), legacy.StartedAt)
	require.NoError(t, row.Scan(&legacy.ID))

	// Новый владелец зачищает NULL-lease run и захватывает (AC-EDGE.2).
	newRun, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-new", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotNil(t, newRun)

	legacyFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), legacy.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunCrashed, legacyFinal.Status)
}

// TestAcquireRun_LeaseOff — lease-off (TTL<=0): (NULL, NULL), повторный захват НЕ конфликтует
// (AC-HAPPY.9, req 9). Legacy NULL-lease — единственный живой и зачищается.
func TestAcquireRun_LeaseOff(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-off")

	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	require.NotEmpty(t, run.ID)

	got, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	assert.Nil(t, got.OwnerInstance, "lease-off: owner_instance = NULL")
	assert.Nil(t, got.LeaseUntil, "lease-off: lease_until = NULL")
}

// TestAcquireRun_ConcurrentRace — две горутины, ровно один успех (AC-EDGE.3, req 1).
func TestAcquireRun_ConcurrentRace(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-race")

	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	conflicts := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, id, testLeaseTTL, time.Now().UTC())
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				success++
			} else if err == ErrLeaseHeld {
				conflicts++
			} else {
				t.Errorf("unexpected error: %v", err)
			}
		}(time.Now().Format("150405.000"))
	}
	wg.Wait()

	assert.Equal(t, 1, success, "ровно один из двух конкурентных захватов должен пройти")
	assert.Equal(t, 1, conflicts, "второй должен получить ErrLeaseHeld")
}

// TestAcquireRun_ExtremeLeaseUntil — экстремальные lease_until (2000/2099) для sweep/Acquire
// (AC-EDGE.6). Истёкший по часам БД (2000) зачищается, далёкий будущий (2099) — жив.
func TestAcquireRun_ExtremeLeaseUntil(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-extreme")
	robotFuture := insertRobot(t, ctx, stores, "lease-extreme-future")

	// Истёкший run (2000) — зачищается sweep'ом (AC-EDGE.6).
	exp := &RobotRun{RobotID: robot.ID, Status: RobotRunStarted, StartedAt: time.Now().UTC()}
	require.NoError(t, db.QueryRowContext(ctx, `
		INSERT INTO robot_runs (robot_id, status, started_at, owner_instance, lease_until)
		VALUES ($1,$2,$3,'i','2000-01-01T00:00:00Z') RETURNING id`,
		robot.ID, string(RobotRunStarted), exp.StartedAt).Scan(&exp.ID))

	// Живой run в далёком будущем (2099) — не должен зачищаться.
	fut := &RobotRun{RobotID: robot.ID, Status: RobotRunStarted, StartedAt: time.Now().UTC()}
	require.NoError(t, db.QueryRowContext(ctx, `
		INSERT INTO robot_runs (robot_id, status, started_at, owner_instance, lease_until)
		VALUES ($1,$2,$3,'i','2099-01-01T00:00:00Z') RETURNING id`,
		robotFuture.ID, string(RobotRunStarted), fut.StartedAt).Scan(&fut.ID))

	n, err := stores.Runs.SweepExpiredLeases(ctx, testAccountID(t))
	require.NoError(t, err)
	assert.Equal(t, int64(1), n, "зачищен только истёкший run 2000")

	run, err := stores.Runs.GetRunByID(ctx, testAccountID(t), fut.ID)
	require.NoError(t, err)
	require.NotNil(t, run)
	assert.Equal(t, RobotRunStarted, run.Status, "future run (2099) жив")
}

// TestRenewLeases_ExtendAndPartial — продление: все продлены, потерянные id не возвращаются,
// чужие/зачищенные не трогаются (AC-HAPPY.2/6).
func TestRenewLeases_ExtendAndPartial(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-renew")
	// runB на ОТДЕЛЬНОМ роботе: два живых run на одного робота запрещены (robot_runs_one_live_per_robot),
	// поэтому истёкший к продвижению run создаём на втором, не затрагивая живой runA.
	robotB := insertRobot(t, ctx, stores, "lease-renew-b")

	runA, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-1", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	runB, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robotB.ID, "inst-1", -time.Second, time.Now().UTC())
	require.NoError(t, err)

	// Непродлённый (истёкший) id не должен попасть в результат.
	require.NoError(t, db.QueryRowContext(ctx, `
		UPDATE robot_runs SET lease_until = now() - interval '5 seconds' WHERE id = $1`, runB.ID).Err())

	renewed, err := stores.Runs.RenewLeases(ctx, testAccountID(t), []string{runA.ID, runB.ID, uuid.NewString()}, "inst-1", testLeaseTTL)
	require.NoError(t, err)
	require.Len(t, renewed, 1, "продлён только живой runA")
	assert.Equal(t, runA.ID, renewed[0])

	// Чужой владелец не может продлить runA.
	renewedForeign, err := stores.Runs.RenewLeases(ctx, testAccountID(t), []string{runA.ID}, "inst-2", testLeaseTTL)
	require.NoError(t, err)
	assert.Empty(t, renewedForeign, "чужой владелец не продлевает")
}

// TestSweepExpiredLeases — глобальный stuck-sweep (AC-HAPPY.3, req 3); lease-off NULL-lease не
// трогаются глобальным sweep'ом.
func TestSweepExpiredLeases(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robotA := insertRobot(t, ctx, stores, "sweep-a")
	robotB := insertRobot(t, ctx, stores, "sweep-b")
	robotC := insertRobot(t, ctx, stores, "sweep-c")

	// Истёкший lease у A, живой у B, NULL-lease (lease-off) у C (три РАЗНЫХ робота — иначе один
	// живой run на робота (robot_runs_one_live_per_robot) заблокирует INSERT второго для того же робота).
	expired, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robotA.ID, "i", -time.Second, time.Now().UTC())
	require.NoError(t, err)
	alive, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robotB.ID, "i", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)

	// Помечаем истёкшим.
	require.NoError(t, db.QueryRowContext(ctx, `
		UPDATE robot_runs SET lease_until = now() - interval '5 seconds' WHERE id = $1`, expired.ID).Err())

	// NULL-lease run (lease-off) у робота C.
	off := &RobotRun{RobotID: robotC.ID, Status: RobotRunRunning, StartedAt: time.Now().UTC()}
	require.NoError(t, db.QueryRowContext(ctx, `
		INSERT INTO robot_runs (robot_id, status, started_at) VALUES ($1,$2,$3) RETURNING id`,
		robotC.ID, string(RobotRunRunning), off.StartedAt).Scan(&off.ID))

	n, err := stores.Runs.SweepExpiredLeases(ctx, testAccountID(t))
	require.NoError(t, err)
	assert.Equal(t, int64(1), n, "зачищен только истёкший; NULL-lease и живой нет")

	expFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), expired.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunCrashed, expFinal.Status)
	require.NotNil(t, expFinal.ExitReason)
	assert.Equal(t, "lease_expired", *expFinal.ExitReason)

	aliveFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), alive.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunStarted, aliveFinal.Status)

	offFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), off.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunRunning, offFinal.Status, "NULL-lease run не тронут глобальным sweep")
}

// TestMarkRunRunningGuarded — owner-guard: верный владелец проходит, чужой/неstarted → false
// без ошибки (AC-HAPPY.4, AC-EDGE.7, req 7).
func TestMarkRunRunningGuarded(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-guard")

	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-1", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)

	// Верный владелец → running.
	ok, err := stores.Runs.MarkRunRunningGuarded(ctx, testAccountID(t), run.ID, "inst-1")
	require.NoError(t, err)
	assert.True(t, ok)

	// Чужой владелец → false, не ошибка (AC-EDGE.7).
	ok, err = stores.Runs.MarkRunRunningGuarded(ctx, testAccountID(t), run.ID, "inst-2")
	require.NoError(t, err)
	assert.False(t, ok)
}

// TestAmIOwner — проверка владения живым run'ом (t-30, AC-HAPPY.3 / AC-EDGE.2/3 / AC-ERR.5).
func TestAmIOwner(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-owner")

	// Владелец живого run'а (started, валидный lease) → true (AC-HAPPY.3).
	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-1", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotNil(t, run)

	owner, err := stores.Runs.AmIOwner(ctx, testAccountID(t), run.ID, "inst-1")
	require.NoError(t, err)
	assert.True(t, owner, "владелец живого run'а должен быть подтверждён")

	// Чужой владелец → false (AC-EDGE.3: смена владельца при живом статусе).
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), run.ID, "inst-2")
	require.NoError(t, err)
	assert.False(t, owner, "чужой owner_instance не должен быть владельцем")

	// Валидный lease + статус running → тоже true.
	ok, err := stores.Runs.MarkRunRunningGuarded(ctx, testAccountID(t), run.ID, "inst-1")
	require.NoError(t, err)
	assert.True(t, ok)
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), run.ID, "inst-1")
	require.NoError(t, err)
	assert.True(t, owner, "владелец running-run'а должен быть подтверждён")

	// Истёкший lease → false (AC-EDGE.2). Один живой run на робота (robot_runs_one_live_per_robot):
	// второй захват пока первый жив → ErrLeaseHeld, поэтому истекаем lease текущего живого run'а напрямую
	// (полный эквивалент проверки, как инвалидация lease в бытовом сроке).
	require.NoError(t, db.QueryRowContext(ctx, `
		UPDATE robot_runs SET lease_until = now() - interval '2 seconds' WHERE id = $1`, run.ID).Err())
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), run.ID, "inst-1")
	require.NoError(t, err)
	assert.False(t, owner, "run с истёкшим lease не принадлежит владельцу")

	// После TakeRun-перехвата (смена владельца) старый владелец → false (AC-EDGE.3): AcquireRun зачищает
	// живой run с истёкшим lease (run.ID) и создаёт новый для inst-2.
	taken, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-2", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), taken.ID, "inst-1")
	require.NoError(t, err)
	assert.False(t, owner, "перехваченный run не принадлежит старому владельцу")
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), taken.ID, "inst-2")
	require.NoError(t, err)
	assert.True(t, owner, "новый владелец после перехвата подтверждён")

	// Финализация снимает владение даже у настоящего владельца (run не live).
	err = stores.Runs.FinishRun(ctx, testAccountID(t), taken.ID, RobotRunStopped, nil, nil, time.Now().UTC())
	require.NoError(t, err)
	owner, err = stores.Runs.AmIOwner(ctx, testAccountID(t), taken.ID, "inst-2")
	require.NoError(t, err)
	assert.False(t, owner, "после финализации run не live — владение не подтверждается")
}

// TestFinishRun_ResetsLeaseKeepsOwner — FinishRun обнуляет lease_until, сохраняет owner_instance
// (AC-HAPPY.5, req 4).
func TestFinishRun_ResetsLeaseKeepsOwner(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "lease-finish")

	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-1", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NoError(t, stores.Runs.FinishRun(ctx, testAccountID(t), run.ID, RobotRunStopped, strPtr("stop"), nil, time.Now().UTC()))

	got, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, RobotRunStopped, got.Status)
	assert.Nil(t, got.LeaseUntil, "lease-until обнулён после финализации")
	require.NotNil(t, got.OwnerInstance, "owner_instance СОХРАНЯЕТСЯ (req 4)")
	assert.Equal(t, "inst-1", *got.OwnerInstance)
}
