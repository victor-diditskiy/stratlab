// health.go — тёплое здоровье супервизора: торговое расписание (F.18/19) и per-робот staleness/ready
// (t-26, E.15/16, F.20/21, AC-HAPPY.5/8/12, AC-EDGE.2/3/6).
//
// sessionizer кэширует сессии символа на ScheduleCacheTTL (не на каждый тик/скрейп). Недоступность
// расписания → деградация к wall-clock (считаем сессию открытой), НЕ к молчанию (F.19).
package supervisor

import (
	"context"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
)

// sessionizer — кэширующее определение «идёт ли торговая сессия символа» (F.18/19).
type sessionizer struct {
	provider scheduleProvider
	ttl      time.Duration
	now      func() time.Time

	mu    sync.Mutex
	cache map[string]*sessionEnt
}

// sessionEnt — закэшированный результат расписания символа.
type sessionEnt struct {
	inSession bool // есть ли OPEN-сессия, покрывающая момент запроса
	fetched   time.Time
}

func newSessionizer(p scheduleProvider, ttl time.Duration, now func() time.Time) *sessionizer {
	if p == nil {
		p = nopScheduleProvider{}
	}
	if now == nil {
		now = time.Now
	}
	return &sessionizer{provider: p, ttl: ttl, now: now, cache: map[string]*sessionEnt{}}
}

// InSession возвращает true, если для symbol идёт (по кэшу) торговая сессия в момент now.
// При ошибке расписания — деградация к wall-clock (true, staleness считается; F.19 «не к молчанию»).
func (s *sessionizer) InSession(ctx context.Context, symbol string, now time.Time) bool {
	if symbol == "" {
		return true
	}
	s.mu.Lock()
	e, ok := s.cache[symbol]
	if ok && now.Sub(e.fetched) < s.ttl {
		in := e.inSession
		s.mu.Unlock()
		return in
	}
	s.mu.Unlock()

	sessions, err := s.provider.Sessions(ctx, symbol)
	ent := &sessionEnt{fetched: now}
	if err != nil {
		// Деградация к wall-clock: сессию считаем открытой (staleness считается); кэш обновлён —
		// следующая попытка будет по истечении TTL (провайдер мог починиться).
		ent.inSession = true
	} else {
		ent.inSession = inSessionAt(sessions, now)
	}
	s.mu.Lock()
	s.cache[symbol] = ent
	s.mu.Unlock()
	return ent.inSession
}

// inSessionAt — есть ли OPEN-сессия, покрывающая now (CLOSED/вне интервала — не сессия).
func inSessionAt(sessions []Session, now time.Time) bool {
	for _, s := range sessions {
		if s.Type == "CLOSED" {
			continue
		}
		if !s.Start.IsZero() && now.Before(s.Start) {
			continue
		}
		if !s.End.IsZero() && now.After(s.End) {
			continue
		}
		return true // Start <= now <= End (открытый конец покрывает)
	}
	return false
}

// emitHealth публикует per-робот сводки up/ready/staleness в HealthRegistry (E.15/16, F.21).
// Вызывается из горутины цикла Run — гонок нет по построению. Process-readiness (/readyz singleton'ы)
// здесь НЕ трогается, чтобы не затирать флаги, выставленные процессом (di/main).
func (s *Supervisor) emitHealth(ctx context.Context) {
	if s.deps.HealthRegistry == nil {
		return
	}
	now := s.deps.Now()
	cfg := s.deps.Health
	threshold := float64(cfg.PriceStalenessThreshold.Seconds())
	for robotID, h := range s.active {
		snap := h.runner.HealthSnapshot()

		backoff := s.backoffFor(robotID).Consecutive() > 0 || s.errored[robotID]

		rec := monitoring.HealthRecord{
			RobotID:   h.robotID,
			Symbol:    h.symbol,
			Phase:     "running",
			Up:        true, // liveness: робот в реестре (running/stopping), E.15
			InBackoff: backoff,
		}
		if h.state == stateStopping {
			rec.Phase = "stopping"
		}
		if !snap.LastProcessedAt.IsZero() {
			rec.LastProcessedAt = snap.LastProcessedAt
		}

		// Staleness (F.18–21): секунды с последнего бара; вне сессии или в бутстрап-окне — не sick (0).
		rec.StalenessSeconds = stalenessSeconds(
			snap.LastProcessedAt, now,
			s.health.InSession(ctx, h.symbol, now),
			cfg.PriceStalenessThreshold, cfg.BootstrapWindow, h.startedAt,
		)

		// Readiness (E.16/F.21): фаза running + движок жив (ErrChOpen) + без backoff/errored + цены свежи.
		rec.Ready = h.state == stateRunning &&
			snap.ErrChOpen &&
			!s.errored[robotID] &&
			s.backoffFor(robotID).Consecutive() == 0 &&
			rec.StalenessSeconds < threshold

		s.deps.HealthRegistry.UpdateRobot(rec)
	}
}

// stalenessSeconds — секунды с последнего обработанного бара (F.18). Вне сессии — 0 (не sick; AC-EDGE.2/3).
// При LastProcessedAt==zero (прогрев/history-replay) — время с run start; «слепит» только за
// bootstrap-окном (F.20, AC-EDGE.6). threshold используется лишь для контракта сигнатуры/читаемости.
func stalenessSeconds(last, now time.Time, inSession bool, threshold, bootstrap time.Duration, runStart time.Time) float64 {
	if last.IsZero() {
		// Бутстрап: внутри BootstrapWindow робот не «слепнет» по времени (F.20, AC-EDGE.6).
		if !runStart.IsZero() && now.Sub(runStart) < bootstrap {
			return 0
		}
		if !runStart.IsZero() {
			return now.Sub(runStart).Seconds()
		}
		return 0
	}
	if !inSession {
		// Вне торговой сессии задержка баров ожидаема — не sick.
		return 0
	}
	d := now.Sub(last)
	if d < 0 {
		return 0
	}
	return d.Seconds()
}
