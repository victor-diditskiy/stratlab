// health_registry.go — общий HealthRegistry процесса (t-26, E.14–E.17, AC-HAPPY.5/6/12).
//
// Один на процесс. Слои публикуют состояние: супервизор — per-робот HealthRecord и process-агрегат
// (критические singleton'ы для /readyz); экспозиция через Prometheus (trading_robot_up/ready gauges)
// И HTTP (/healthz, /readyz, /health/robots — задача 8). Чистка лейблов при удалении робота (J.30).
package monitoring

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// HealthRecord — per-робот сводка для /health/robots (E.17) и готовности (F.21).
type HealthRecord struct {
	RobotID          string    `json:"robot_id"`
	Symbol           string    `json:"symbol"`
	Phase            string    `json:"phase"` // running / stopping (liveness-фаза реестра)
	Up               bool      `json:"up"`    // liveness: физически жив (в реестре)
	Ready            bool      `json:"ready"` // readiness: способен выполнять работу
	LastProcessedAt  time.Time `json:"last_processed_at"`
	StalenessSeconds float64   `json:"staleness_seconds"`
	InBackoff        bool      `json:"in_backoff"`
}

// ProcessHealth — готовность критических singleton'ов процесса для /readyz (E.17).
type ProcessHealth struct {
	DBUp            bool // trading_db_up / ping
	BrokerOK        bool // брокер-коннект (order_place_duration)
	AsyncAlive      bool // async-bus не closed, воркеры живы
	BookOK          bool // PositionBook доступен
	ProviderOK      bool // провайдер глобально не исчерпал реконнекты
	SupervisorAlive bool // reconcile-loop жив
	// t-34, task-6.4 (треб. 21 / Доработка 4): трейд-лента. TradeStreamOK=false при исчерпании
	// реконнектов потока сделок (trade_stream_exhausted); TradeLensOK=false при закрытых позициях,
	// не сведённых дольше grace (unconverged). Так как /readyz — ранний индикатор деградации трейд-ленты,
	// а liveness (/healthz) остаётся зелёной при живом процессе. Grace-граница — T-38/T-39.
	TradeStreamOK bool // поток сделок счёта не исчерпал реконнекты
	TradeLensOK   bool // трейд-лента сходится (нет застрявших unconverged-позиций дольше grace)
	// t-35, require 16/AC-HAPPY.9: поток счёта (account-stream). AccountStreamOK=false при исчерпании
	// реконнектов потока счёта (источника истины для риск-аллокации) → деградация /readyz; liveness
	// (/healthz) остаётся зелёной при живом процессе (как TradeStreamOK).
	AccountStreamOK bool // поток счёта не исчерпал реконнекты
}

// Ready возвращает true, только когда все критичные singleton'ы в норме.
func (p ProcessHealth) Ready() bool {
	return p.DBUp && p.BrokerOK && p.AsyncAlive && p.BookOK && p.ProviderOK && p.SupervisorAlive &&
		p.TradeStreamOK && p.TradeLensOK && p.AccountStreamOK
}

// HealthRegistry — общий реестр здоровья процесса (E.14). Потокобезопасен: слои публикуют из горутин.
type HealthRegistry struct {
	mu        sync.Mutex
	records   map[string]HealthRecord
	process   ProcessHealth
	accountID string

	up        *prometheus.GaugeVec // trading_robot_up{robot} (liveness)
	ready     *prometheus.GaugeVec // trading_robot_ready{robot} (readiness)
	staleness *prometheus.GaugeVec // trading_robot_price_staleness_seconds{robot,symbol} (F.18)
}

// NewHealthRegistry создаёт реестр с gauges в общий /metrics (один раз при старте).
func (m *Metrics) NewHealthRegistry(accountID string) *HealthRegistry {
	h := &HealthRegistry{
		records:   map[string]HealthRecord{},
		accountID: accountID,
		up: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_up",
			Help: "Liveness of a robot: 1 if physically alive (in supervisor registry), 0 otherwise",
		}, []string{"account", "robot"}),
		ready: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_ready",
			Help: "Readiness of a robot: 1 if able to perform trading work, 0 otherwise",
		}, []string{"account", "robot"}),
		staleness: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_price_staleness_seconds",
			Help: "Seconds since the last processed price bar (per trading session; 0/absent outside session)",
		}, []string{"account", "robot", "symbol"}),
	}
	m.reg.MustRegister(h.up, h.ready, h.staleness)
	return h
}

// RegisterRobot создаёт нулевую запись робота в реестре (up/ready == false, gauge=0; J.30-совместимо).
func (h *HealthRegistry) RegisterRobot(robotID string) {
	if h == nil || robotID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.records[robotID]; ok {
		return
	}
	h.records[robotID] = HealthRecord{RobotID: robotID}
	h.up.WithLabelValues(h.accountID, robotID).Set(0)
	h.ready.WithLabelValues(h.accountID, robotID).Set(0)
}

// UpdateRobot публикует per-робот сводку: обновляет gauges up/ready и хранит запись для /health/robots.
func (h *HealthRegistry) UpdateRobot(rec HealthRecord) {
	if h == nil || rec.RobotID == "" {
		return
	}
	h.mu.Lock()
	h.records[rec.RobotID] = rec
	h.mu.Unlock()

	up, ready := 0.0, 0.0
	if rec.Up {
		up = 1
	}
	if rec.Ready {
		ready = 1
	}
	h.up.WithLabelValues(h.accountID, rec.RobotID).Set(up)
	h.ready.WithLabelValues(h.accountID, rec.RobotID).Set(ready)
	h.staleness.WithLabelValues(h.accountID, rec.RobotID, rec.Symbol).Set(rec.StalenessSeconds)
}

// ClearRobot удаляет робота из реестра и чистит его label-сеты (J.30: кардинальность ограничена живыми).
func (h *HealthRegistry) ClearRobot(robotID string) {
	if h == nil || robotID == "" {
		return
	}
	h.mu.Lock()
	symbol := ""
	if rec, ok := h.records[robotID]; ok {
		symbol = rec.Symbol
	}
	delete(h.records, robotID)
	h.mu.Unlock()
	h.up.DeleteLabelValues(h.accountID, robotID)
	h.ready.DeleteLabelValues(h.accountID, robotID)
	// staleness-вектор с {robot,symbol}: чистим полным набором лейблов (symbol из записи).
	h.staleness.DeleteLabelValues(h.accountID, robotID, symbol)
}

// SetProcess публикует готовность критических singleton'ов (для /readyz). Идемпотентно.
func (h *HealthRegistry) SetProcess(ph ProcessHealth) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.process = ph
}

// ProcessReady возвращает текущую готовность процесса (агрегат singleton'ов).
func (h *HealthRegistry) ProcessReady() bool {
	if h == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.process.Ready()
}

// ProcessSnapshot возвращает копию текущего process-агрегата (для /readyz и обновления отдельных флагов).
func (h *HealthRegistry) ProcessSnapshot() ProcessHealth {
	if h == nil {
		return ProcessHealth{}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.process
}

// SetSupervisorAlive атомарно обновляет liveness supervisor loop, не затирая флаги readiness,
// которые параллельно публикуют process-wide streams и другие singleton-компоненты.
func (h *HealthRegistry) SetSupervisorAlive(alive bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.process.SupervisorAlive = alive
	h.mu.Unlock()
}

// SetTradeStreamOK обновляет готовность трейд-ленты по состоянию потока сделок (t-34, task-6.4): false —
// поток исчерпал реконнекты (trade_stream_exhausted) → /readyz KO; true — восстановлен/в норме.
func (h *HealthRegistry) SetTradeStreamOK(ok bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.process.TradeStreamOK = ok
	h.mu.Unlock()
}

// SetTradeLensOK обновляет готовность трейд-ленты по сходимости (t-34, task-6.4): false — есть закрытые
// позиции, не сведённые дольше grace (unconverged) → /readyz KO; true — сходимость в норме.
func (h *HealthRegistry) SetTradeLensOK(ok bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.process.TradeLensOK = ok
	h.mu.Unlock()
}

// SetAccountStreamOK обновляет готовность потока счёта (t-35, require 16/AC-HAPPY.9): false — поток
// счёта исчерпал реконнекты (source_of_truth риск-аллокации потерян) → /readyz KO; true — успешный
// (пере)подключание/норма. По образцу SetTradeStreamOK (t-34).
func (h *HealthRegistry) SetAccountStreamOK(ok bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.process.AccountStreamOK = ok
	h.mu.Unlock()
}

// Snapshot возвращает копию per-робот сводок (для /health/robots).
func (h *HealthRegistry) Snapshot() []HealthRecord {
	if h == nil {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]HealthRecord, 0, len(h.records))
	for _, r := range h.records {
		out = append(out, r)
	}
	return out
}
