// health_test.go — тёплое здоровье супервизора (t-26, F.18–21, AC-HAPPY.5/8/12, AC-EDGE.2/3/6).
// Юниты: inSessionAt, sessionizer (кэш/деградация), stalenessSeconds (бутстрап/сессия), emitHealth (up/ready).
package supervisor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

var errBoom = errors.New("boom")

// ——— inSessionAt (F.18): OPEN-сессия покрывает now, CLOSED/вне интервала — нет (AC-EDGE.2/3) ———

func TestInSessionAt(t *testing.T) {
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC) // среда 12:00

	require.True(t, inSessionAt([]Session{
		{Type: "OPEN", Start: now.Add(-time.Hour), End: now.Add(time.Hour)},
	}, now))
	require.False(t, inSessionAt([]Session{
		{Type: "CLOSED", Start: now.Add(-time.Hour), End: now.Add(time.Hour)},
	}, now), "CLOSED-сессия не даёт сессию")
	require.False(t, inSessionAt([]Session{
		{Type: "OPEN", Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)},
	}, now), "вне интервала сессии")
	require.True(t, inSessionAt([]Session{
		{Type: "OPEN", Start: now.Add(-time.Hour)},
	}, now), "открытый конец покрывает")
}

// ——— sessionizer: кэш по TTL, деградация к wall-clock при ошибке (F.19) ———

type fakeSessionProvider func(context.Context, string) ([]Session, error)

func (f fakeSessionProvider) Sessions(ctx context.Context, symbol string) ([]Session, error) {
	return f(ctx, symbol)
}

func TestSessionizer_CacheAndErrorDegrade(t *testing.T) {
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	calls := 0
	prov := fakeSessionProvider(func(_ context.Context, symbol string) ([]Session, error) {
		calls++
		if symbol == "ERR" {
			return nil, errBoom
		}
		return []Session{{Type: "OPEN", Start: now.Add(-time.Hour), End: now.Add(time.Hour)}}, nil
	})
	s := newSessionizer(prov, 5*time.Minute, func() time.Time { return now })

	require.True(t, s.InSession(context.Background(), "CRU6@RTSX", now))
	require.Equal(t, 1, calls)
	require.True(t, s.InSession(context.Background(), "CRU6@RTSX", now))
	require.Equal(t, 1, calls, "в пределах TTL — из кэша, без фетча")

	require.True(t, s.InSession(context.Background(), "ERR", now), "ошибка расписания → деградация к wall-clock")
}

// ——— stalenessSeconds (F.18/20, AC-EDGE.6): бутстрап-окно, нулевой LastProcessedAt, сессия ———

func TestStalenessSeconds(t *testing.T) {
	cfg := config.DefaultHealthConfig()
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	runStart := now.Add(-time.Minute) // робот стартовал минуту назад

	require.Equal(t, 0.0, stalenessSeconds(time.Time{}, now, true, cfg.PriceStalenessThreshold, cfg.BootstrapWindow, runStart),
		"LastProcessedAt zero в bootstrap-окне → не sick (AC-EDGE.6)")
	require.Equal(t, 300.0, stalenessSeconds(time.Time{}, now.Add(4*time.Minute), true, cfg.PriceStalenessThreshold, cfg.BootstrapWindow, runStart),
		"бутстрап-окно истекло → время с run start")
	require.Equal(t, 0.0, stalenessSeconds(now.Add(-time.Hour), now, false, cfg.PriceStalenessThreshold, cfg.BootstrapWindow, runStart),
		"вне сессии → не sick (AC-EDGE.2/3)")
	require.Equal(t, 600.0, stalenessSeconds(now.Add(-10*time.Minute), now, true, cfg.PriceStalenessThreshold, cfg.BootstrapWindow, runStart),
		"в сессии, бар 10 мин назад → 600s")
}

// ——— emitHealth: up/ready различимы (AC-HAPPY.5/12); ready на свежести цен (F.21) ———

func TestEmitHealth_UpReadyDistinct(t *testing.T) {
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	reg := monitoring.NewMetrics(nil, nil, "account-1").NewHealthRegistry("account-1")

	e := newEnv(t, runningRobot("r1", "CRU6@RTSX"))
	e.now = now
	e.s.deps.Health = config.DefaultHealthConfig()
	e.s.deps.HealthRegistry = reg
	prov := fakeSessionProvider(func(_ context.Context, _ string) ([]Session, error) {
		return []Session{{Type: "OPEN", Start: now.Add(-time.Hour), End: now.Add(time.Hour)}}, nil
	})
	e.s.deps.Schedule = prov
	e.s.health = newSessionizer(prov, e.s.deps.Health.ScheduleCacheTTL, func() time.Time { return now })

	e.s.reconcile(e.ctx) // поднимает r1 в active (fakeRunner)
	runner := e.factory.last()
	require.NotNil(t, runner)

	// Свежий бар 30s назад в открытую сессию → up=1 и ready=1.
	runner.health = engine.HealthInfo{ErrChOpen: true, LastProcessedAt: now.Add(-30 * time.Second)}
	e.s.emitHealth(e.ctx)
	snap := reg.Snapshot()
	require.Len(t, snap, 1)
	assert.True(t, snap[0].Up)
	assert.True(t, snap[0].Ready)

	// «Слепой» робот: бар 10 мин назад (> порог 5m) в сессию → ready=0, up остаётся 1 (F.21).
	runner.health = engine.HealthInfo{ErrChOpen: true, LastProcessedAt: now.Add(-10 * time.Minute)}
	e.s.emitHealth(e.ctx)
	snap = reg.Snapshot()
	assert.True(t, snap[0].Up, "liveness не зависит от свежести цен")
	assert.False(t, snap[0].Ready, "staleness за порог в сессию → не ready")
}
