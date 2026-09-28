package supervisor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestRestartBackoff_ExponentialGrowth — экспоненциальный рост шага от step до потолка max (AC-HAPPY.9).
func TestRestartBackoff_ExponentialGrowth(t *testing.T) {
	b := NewRestartBackoff(time.Second, 10*time.Second, 10)

	var got []time.Duration
	for {
		delay, allow := b.Next()
		if !allow {
			break
		}
		got = append(got, delay)
		if len(got) >= 6 {
			break
		}
	}

	// step=1s: 1s, 2s, 4s, 8s, next=16s→cap 10s, 10s.
	require.Equal(t, []time.Duration{
		time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		10 * time.Second, // 16s срезаны потолком max
		10 * time.Second,
	}, got)
}

// TestRestartBackoff_LimitExhausted — при исчерпании restart_backoff_limit Next() даёт allow=false:
// авто-рестарт прекращается, робот финализируется в Status=error (AC-HAPPY.10, AC-ERR.8).
func TestRestartBackoff_LimitExhausted(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 3)

	// limit=3 → ровно 3 рестарта разрешены.
	for i := 0; i < 3; i++ {
		delay, allow := b.Next()
		require.True(t, allow, "попытка %d должна быть разрешена", i+1)
		require.True(t, delay > 0)
	}
	require.Equal(t, 3, b.Consecutive())

	delay, allow := b.Next()
	require.False(t, allow, "4-й последовательный краш → рестарт запрещён")
	require.Zero(t, delay)
}

// TestRestartBackoff_LimitZero — limit=0 → ни одного авто-рестарта (сразу error).
func TestRestartBackoff_LimitZero(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 0)

	delay, allow := b.Next()
	require.False(t, allow)
	require.Zero(t, delay)
	require.Zero(t, b.Consecutive())
}

// TestRestartBackoff_Reset — после Reset счётчик обнуляется и шаг снова начинается со step (успешный старт).
func TestRestartBackoff_Reset(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 3)

	_, _ = b.Next()
	_, _ = b.Next()
	require.Equal(t, 2, b.Consecutive())

	b.Reset()
	require.Zero(t, b.Consecutive())

	delay, allow := b.Next()
	require.True(t, allow)
	require.Equal(t, time.Second, delay, "после Reset снова стартовый шаг")
}

// TestRestartBackoff_ResetConsecutive (t-37 R4, AC-HAPPY.4/AC-EDGE.1): дозаправка бюджета по истечении
// restart_stable_ttl. ResetConsecutive обнуляет счётчик (бюджет снова N), НЕ трогая шаг экспоненты:
// последующий одиночный транзиентный крах не паркует, а шаг продолжается с текущей экспоненты.
func TestRestartBackoff_ResetConsecutive(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 3)

	// расходуем бюджет до предела (3 разрешённых рестарта).
	for i := 0; i < 3; i++ {
		_, allow := b.Next()
		require.True(t, allow)
	}
	require.Equal(t, 3, b.Consecutive())

	// 4-й крах без дозаправки → парковка (bounded сохраняется).
	_, allow := b.Next()
	require.False(t, allow, "исчерпанный бюджет: 4-й крах паркует без дозаправки")

	// Дозаправка по T → бюджет восстановлен: следующий одиночный крах снова разрешён (AC-HAPPY.4/AC-EDGE.1).
	b.ResetConsecutive()
	require.Zero(t, b.Consecutive())
	delay, allow := b.Next()
	require.True(t, allow, "после дозаправки бюджет N восстановлен — одиночный крах не паркует")
	require.True(t, delay > 0)
}

// TestRestartBackoff_ResetConsecutive_KeepsStep — ResetConsecutive НЕ сбрасывает шаг (в отличие от Reset):
// экспонента продолжается (AC-HAPPY.4).
func TestRestartBackoff_ResetConsecutive_KeepsStep(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 10)
	_, _ = b.Next() // delay=1s, next=2s
	_, _ = b.Next() // delay=2s, next=4s

	b.ResetConsecutive()
	require.Zero(t, b.Consecutive(), "счётчик сброшен")

	delay, _ := b.Next()
	require.Equal(t, 4*time.Second, delay, "шаг не сбрасывается: продолжается экспонента (4s)")
}

// TestRestartBackoff_MaxLessThanStep_NoCap — при max < step потолок не сжимает первый шаг ниже step
// (защита от некорректного конфига; сам конфиг валидируется в SupervisorConfig.Validate).
func TestRestartBackoff_ConcurrencySafety(t *testing.T) {
	b := NewRestartBackoff(time.Second, time.Minute, 100)

	done := make(chan struct{})
	const n = 50
	for i := 0; i < n; i++ {
		go func() {
			b.Next()
			b.Reset()
			b.Consecutive()
			done <- struct{}{}
		}()
	}
	for i := 0; i < n; i++ {
		<-done
	}
	// Без data race (запуск с -race); финальное состояние произвольно из-за параллельных Reset.
}
