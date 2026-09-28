package supervisor

import (
	"sync"
	"time"
)

// RestartBackoff — in-memory экспоненциальный backoff авто-рестарта робота (R7.31, AC-HAPPY.9/10, AC-ERR.8).
//
// Состояние НЕ персистится: сбрасывается при рестарте процесса (`restart_backoff_limit` — «последовательных
// crash-рестартов», т.е. не навечного состояния, хранимого в БД — constraints backoff.go). Один экземпляр
// на робота: супервизор держит отдельный `RestartBackoff` в `runnerHandle` (Задача 3).
//
// Логика: после каждого краша `Next()` выдаёт задержку до следующей попытки, удваивая шаг от
// `step` до потолка `max`; счётчик последовательных рестартов растёт. При достижении `limit`
// последовательных crash-рестартов `Next()` возвращает `allow=false` — авто-рестарт прекращается,
// робот финализируется в `Status=error` (AC-HAPPY.10, AC-ERR.8) до явного вмешательства (backoffice/БД).
// `Reset()` вызывается при УСПЕШНОМ старте робота (или штатном/бизнес-стопе) — сбрасывает счётчик и шаг.
type RestartBackoff struct {
	step  time.Duration // restart_backoff_step — начальный шаг
	max   time.Duration // restart_backoff_max — потолок задержки
	limit int           // restart_backoff_limit — макс. последовательных crash-рестартов

	mu          sync.Mutex
	consecutive int           // последовательных crash-рестартов подряд с последнего Reset
	nextDelay   time.Duration // следующая вычисленная задержка (step → *2 → max)
}

// NewRestartBackoff создаёт backoff с конфигурируемыми параметрами (из SupervisorConfig).
func NewRestartBackoff(step, max time.Duration, limit int) *RestartBackoff {
	return &RestartBackoff{step: step, max: max, limit: limit}
}

// Next вызывается сразу после краша робота для планирования авто-рестарта.
// Возвращает (delay, true) — рестарт разрешён, выполнить его через delay; либо (0, false) —
// лимит последовательных crash-рестартов исчерпан, авто-рестарт НЕ выполняется (Status=error).
func (b *RestartBackoff) Next() (time.Duration, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.limit >= 0 && b.consecutive >= b.limit {
		return 0, false
	}

	b.consecutive++
	if b.nextDelay == 0 {
		b.nextDelay = b.step
	}
	delay := b.nextDelay

	// Экспоненциальный рост с потолком max (не переполняя time.Duration в разумных пределах).
	next := b.nextDelay * 2
	if b.max > 0 && next > b.max {
		next = b.max
	}
	b.nextDelay = next

	return delay, true
}

// Reset сбрасывает счётчик и шаг после УСПЕШНОГО старта робота (или штатного/бизнес-стопа).
func (b *RestartBackoff) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.consecutive = 0
	b.nextDelay = 0
}

// ResetConsecutive — дозаправка бюджета авто-рестарта до N по истечении restart_stable_ttl без крахов
// (t-37, R4, AC-HAPPY.4/AC-EDGE.1): обнуляет счётчик последовательных crash-рестартов, НЕ трогая шаг/limit.
// В отличие от Reset (успешный старт/штатный стоп), шаг nextDelay сохраняется — робот, доработавший T
// стабильно, не «забывает» экспоненту, но получает полный бюджет N заново (одиночный транзиентный крах
// после стабильности не паркует). Точка вызова — супервизор при T-стабильности (часы deps.Now).
func (b *RestartBackoff) ResetConsecutive() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.consecutive = 0
}

// Consecutive возвращает число последовательных crash-рестартов с последнего Reset (для тестов/логов).
func (b *RestartBackoff) Consecutive() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.consecutive
}

// Remaining возвращает число авто-рестартов, оставшихся до парковки (t-37 R7, AC-HAPPY.7): limit - consecutive,
// обрезанное снизу нулём. Используется для gauge `trading_robot_retry_budget_remaining`. При limit < 0
// (неограниченный) — 0 (не используется в проде; limit всегда >= 0 из Validate).
func (b *RestartBackoff) Remaining() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.limit < 0 {
		return 0
	}
	r := b.limit - b.consecutive
	if r < 0 {
		return 0
	}
	return r
}
