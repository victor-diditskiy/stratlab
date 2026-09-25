// convgate_test.go — юнит-тесты гейта фоновой сверки по времени (t-47//overnight): пропуск вне окна
// 00:00–07:00 MSK, независимость от таймзоны хоста, учёт предиката в раннере (nil → всегда true).
package supervisor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestOvernightConvergeGate_Window — предикат возвращает false (пропуск) в ночном окне [0,7) ч MSK
// и true (сверяемся) в остальное время.
func TestOvernightConvergeGate_Window(t *testing.T) {
	gate := OvernightConvergeGate()
	day := time.Date(2026, 9, 25, 0, 0, 0, 0, mskTZ) // опорный момент в MSK

	// Ночное окно — пропуск.
	for _, h := range []int{0, 3, 6} {
		require.Falsef(t, gate(day.Add(time.Duration(h)*time.Hour)), "MSK %d:00 должен пропускаться (сверка не уместна)", h)
	}
	// Дневное окно — сверка.
	for _, h := range []int{7, 12, 23} {
		require.Truef(t, gate(day.Add(time.Duration(h)*time.Hour)), "MSK %d:00 должен сверяться", h)
	}
}

// TestOvernightConvergeGate_HostTZIndependent — решение не зависит от таймзоны хоста: now задан в UTC.
func TestOvernightConvergeGate_HostTZIndependent(t *testing.T) {
	gate := OvernightConvergeGate()
	// UTC = MSK−3: 00:00 UTC == 03:00 MSK (ночь, пропуск); 04:00 UTC == 07:00 MSK (сверка).
	base := time.Date(2026, 9, 25, 0, 0, 0, 0, time.UTC)
	require.False(t, gate(base), "00:00 UTC = 03:00 MSK — ночь, пропуск")
	require.True(t, gate(base.Add(4*time.Hour)), "04:00 UTC = 07:00 MSK — сверка")
}

// TestRunner_ShouldConverge — учёт предиката в раннере: nil → всегда true; предикат false → false.
func TestRunner_ShouldConverge(t *testing.T) {
	now := time.Date(2026, 9, 25, 3, 0, 0, 0, mskTZ)

	t.Run("nil predicated — always true", func(t *testing.T) {
		r := &Runner{deps: RunnerDeps{}} // ShouldConverge == nil
		require.True(t, r.shouldConverge(now), "nil предикат не ограничивает сверку")
	})

	t.Run("overnight gate applies", func(t *testing.T) {
		gate := OvernightConvergeGate()
		r := &Runner{deps: RunnerDeps{ShouldConverge: gate}}
		require.False(t, r.shouldConverge(now), "3:00 MSK — ночь, сверка пропущена")
		day := time.Date(2026, 9, 25, 9, 0, 0, 0, mskTZ)
		require.True(t, r.shouldConverge(day), "9:00 MSK — сверка")
	})
}
