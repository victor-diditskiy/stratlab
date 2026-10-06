// account_stream_provider.go — AccountStreamProvider: поток счёта (t-35, require 4-6, AC-HAPPY.1/8,
// AC-ERR.1/5). Каркас по образцу order_stream_provider (t-32): один стрим на счёт на жизнь процесса,
// подписка через очередь+воркера, reconnect/backoff, onLost (процессный колбэк) и метрики
// StreamLost/StreamReconnected/StreamReconnectExhausted (атрибуция по account).
//
// Владелец реконнекта — ПРОВАЙДЕР (решение (а), как у цен/заявок): слой провайдера — страховка и
// метрики поверх авто-реконнекта вендора go-finam-grpc. Вендор переподключает транзиентные разрывы и
// НЕ закрывает канал данных; провайдер по закрытию канала (терминальный выход) переподключается с
// нарастающим backoff ≤ MaxAttempts; при исчерпании — onLost + метрики (AC-ERR.1). Стрим стартует в
// жизненном цикле процесса (Start при старте, Stop при остановке).
package account_stream

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"
)

// AccountConsumer — приёмник срезов счёта (процесс-синглтон: редуктор). Провайдер рассылает кадры
// через очередь/воркера; редуктор сам владеет единственной горутиной обработки и персистом.
type AccountConsumer interface {
	SendAccountState(ctx context.Context, st *AccountState)
}

type accountFrameConsumer interface {
	ApplyAccountFrame(ctx context.Context, frame *AccountFrame) (ApplyOutcome, error)
}

// AccountStreamMetrics — метрики потока счёта (t-35, AC-HAPPY.8): атрибуция accountID.
// StreamLost/Reconnected/Exhausted — живучесть стрима (провайдер); EventSaved/EventDeduped — эффективность
// дедупликации редуктора (сколько кадров записано в журнал / отброшено как идентичные).
// Реализация — monitoring.AccountStreamMetrics (проводка setter'ом); по умолчанию no-op.
type AccountStreamMetrics interface {
	StreamLost(accountID string)
	StreamReconnected(accountID string)
	StreamReconnectExhausted(accountID string)
	EventSaved(accountID string)
	EventDeduped(accountID string)
}

// nopAccountStreamMetrics — пустая реализация метрик по умолчанию.
type nopAccountStreamMetrics struct{}

func (nopAccountStreamMetrics) StreamLost(string)               {}
func (nopAccountStreamMetrics) StreamReconnected(string)        {}
func (nopAccountStreamMetrics) StreamReconnectExhausted(string) {}
func (nopAccountStreamMetrics) EventSaved(string)               {}
func (nopAccountStreamMetrics) EventDeduped(string)             {}

// defaultAccountReconnect — параметры переподключения потока счёта по умолчанию (constraints:
// ReconnectConfig{1s,30s,MaxAttempts=5}, AC-ERR.1).
var defaultAccountReconnect = ReconnectConfig{
	InitialBackoff: time.Second,
	MaxBackoff:     30 * time.Second,
	MaxAttempts:    5,
}

// ReconnectConfig — параметры переподключения потока счёта.
type ReconnectConfig struct {
	InitialBackoff time.Duration // стартовая пауза перед переподключением
	MaxBackoff     time.Duration // потолок экспоненциальной паузы
	MaxAttempts    int           // максимум попыток переподключения
}

// Option — функциональная опция конструктора NewAccountStreamProvider.
type Option func(*AccountStreamProvider)

// WithReconnect — задаёт ReconnectConfig (наследуется в account-стрим при Start).
func WithReconnect(cfg ReconnectConfig) Option {
	return func(p *AccountStreamProvider) { p.cfg = cfg }
}

// WithClock — инъектируемый таймер (форма time.After) для детерминированного reconnect-теста;
// nil-значение по умолчанию = time.After. Ожидание backoff отменяемо (select с ctx.Done).
func WithClock(after func(time.Duration) <-chan time.Time) Option {
	return func(p *AccountStreamProvider) { p.after = after }
}

// WithLogger — задаёт процессный zap-логгер (nil по умолчанию = zap.NewNop).
func WithLogger(l *zap.Logger) Option {
	return func(p *AccountStreamProvider) { p.logger = l }
}

// accountStream — состояние одного потока счёта (key = accountID).
type accountStream struct {
	provider  *AccountStreamProvider
	accountID string

	ctx    context.Context // дочерний; отмена = Stop/исчерпание → выход
	cancel context.CancelFunc

	stream AccountStreamHandle
	evChan <-chan *AccountFrame

	consumer AccountConsumer    // единый приёмник кадров (редуктор)
	queue    chan *AccountFrame // очередь/воркер до редуктора
	queueWG  sync.WaitGroup
	onLost   func()
	mu       sync.Mutex // лок стрима (consumer/reconnect-поля)

	// reconnect per-счёт
	cfg               ReconnectConfig
	backoff           time.Duration
	reconnectAttempts int
	streamClosed      bool
	stopped           bool
	after             func(time.Duration) <-chan time.Time
	hook              func() // process-wide колбэк успешного reconnect (re-arm readiness, AC-HAPPY.9)

	wg sync.WaitGroup // горутина runReader этого стрима
}

// AccountStreamProvider — общий слой потока счёта (t-35, require 4-6). Жизнь стрима = жизнь процесса:
// Start при старте, Stop при остановке. Один счёт на процесс (accountID из FINAM_ACCOUNT_ID), но
// держит карту accounts для общности (как order_stream).
type AccountStreamProvider struct {
	client AccountStreaming
	ctx    context.Context
	cancel context.CancelFunc // глобальный стоп ВСЕХ стримов (Stop())

	mu      sync.Mutex
	streams map[string]*accountStream // key = accountID

	cfg     ReconnectConfig
	after   func(time.Duration) <-chan time.Time
	logger  *zap.Logger
	metrics AccountStreamMetrics

	// onReconnected — единый process-wide колбэк успешного переподключения (t-35, AC-HAPPY.9): DI
	// провязывает SetAccountStreamOK(true). nil → no-op.
	onReconnected func()
}

// NewAccountStreamProvider создаёт провайдер потока счёта поверх транспорта client.
func NewAccountStreamProvider(client AccountStreaming, opts ...Option) *AccountStreamProvider {
	ctx, cancel := context.WithCancel(context.Background())
	p := &AccountStreamProvider{
		client:  client,
		ctx:     ctx,
		cancel:  cancel,
		streams: make(map[string]*accountStream),
		cfg:     defaultAccountReconnect,
		logger:  zap.NewNop(),
		metrics: nopAccountStreamMetrics{},
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// SetAccountStreamMetrics подключает метрики потока счёта (t-35, AC-HAPPY.8). nil — no-op. Идемпотентно.
func (p *AccountStreamProvider) SetAccountStreamMetrics(m AccountStreamMetrics) {
	if m != nil {
		p.metrics = m
	}
}

// SetOnReconnected задаёт процессный колбэк успешного переподключения (t-35, AC-HAPPY.9): DI
// провязывает healthReg.SetAccountStreamOK(true) — иначе единожды деградировавший /readyz после
// восстановления потока остался бы KO навсегда. Применяется и к уже активным стримам. nil → no-op.
func (p *AccountStreamProvider) SetOnReconnected(f func()) {
	if f == nil {
		return
	}
	p.mu.Lock()
	p.onReconnected = f
	streams := make([]*accountStream, 0, len(p.streams))
	for _, s := range p.streams {
		if !s.stopped {
			streams = append(streams, s)
		}
	}
	p.mu.Unlock()
	for _, s := range streams {
		s.setReconnectedHook(f)
	}
}

// SetConsumer задаёт единый приёмник кадров счёта (редуктор) для вновь создаваемых стримов.
// Идемпотентно; nil → no-op. Существующие стримы обновляются сразу (мостом worker'а).
func (p *AccountStreamProvider) SetConsumer(c AccountConsumer) {
	if c == nil {
		return
	}
	p.mu.Lock()
	for _, s := range p.streams {
		if !s.stopped {
			s.mu.Lock()
			s.consumer = c
			s.mu.Unlock()
		}
	}
	p.mu.Unlock()
}

// SetGenerationProvider подключает владельца generation identity до получения live frames.
func (p *AccountStreamProvider) SetGenerationProvider(provider func(string) GenerationIdentity) {
	if provider == nil {
		return
	}
	if aware, ok := p.client.(interface {
		SetGenerationProvider(func(string) GenerationIdentity)
	}); ok {
		aware.SetGenerationProvider(provider)
	}
}

// SetLogger задаёт процессный логгер поздней проводки. Идемпотентно; nil → no-op.
func (p *AccountStreamProvider) SetLogger(l *zap.Logger) {
	if l == nil {
		l = zap.NewNop()
	}
	p.logger = l
}

// Start поднимает поток счёта accountID на ЖИЗНЬ ПРОЦЕССА (require 6: рядом с ордерным стримом).
// Идемпотентно для активного стрима (onLost/consumer обновляются). onLost — единый process-wide
// колбэк потери потока (исчерпание reconnect); consumer — редуктор (приёмник кадров).
func (p *AccountStreamProvider) Start(accountID string, consumer AccountConsumer, onLost func()) error {
	p.mu.Lock()
	if p.ctx.Err() != nil {
		p.mu.Unlock()
		return fmt.Errorf("account stream provider stopped")
	}
	if s, ok := p.streams[accountID]; ok && !s.stopped {
		s.mu.Lock()
		s.onLost = onLost
		if consumer != nil {
			s.consumer = consumer
		}
		s.mu.Unlock()
		p.mu.Unlock()
		return nil
	}
	p.mu.Unlock()

	sctx, scancel := context.WithCancel(p.ctx)
	s := &accountStream{
		provider:  p,
		accountID: accountID,
		ctx:       sctx,
		cancel:    scancel,
		cfg:       p.cfg,
		backoff:   p.cfg.InitialBackoff,
		after:     p.after,
		onLost:    onLost,
		consumer:  consumer,
		queue:     make(chan *AccountFrame, 100),
	}

	stream, evChan := p.client.NewAccountStream(sctx, accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	stream.Start()

	// Повторная проверка после создания: параллельный Start мог успеть создать стрим раньше.
	p.mu.Lock()
	if cur, ok := p.streams[accountID]; ok && !cur.stopped {
		cur.mu.Lock()
		cur.onLost = onLost
		cur.mu.Unlock()
		p.mu.Unlock()
		stream.Close()
		return nil
	}
	p.streams[accountID] = s
	s.wg.Add(1)
	go s.runReader()
	s.queueWG.Add(1)
	go s.dispatchWorker()
	p.mu.Unlock()
	s.setReconnectedHook(p.onReconnected) // колбэк успешно го reconnect (DI провязал SetOnReconnected)

	p.logger.Info("account stream started", zap.String("account", accountID))
	return nil
}

// dispatchWorker — очередь/воркер одного стрима до редуктора (порядок сохранён; backpressure-капа).
func (s *accountStream) dispatchWorker() {
	defer s.queueWG.Done()
	for {
		select {
		case <-s.ctx.Done():
			return
		case st, ok := <-s.queue:
			if !ok {
				return
			}
			s.mu.Lock()
			consumer := s.consumer
			s.mu.Unlock()
			if consumer != nil {
				if fc, ok := consumer.(accountFrameConsumer); ok {
					if _, err := fc.ApplyAccountFrame(s.ctx, st); err != nil && s.ctx.Err() == nil {
						s.provider.logger.Warn("не удалось подтвердить применение account frame", zap.String("account", s.accountID), zap.Error(err))
					}
				} else {
					consumer.SendAccountState(s.ctx, st.State)
				}
			}
		}
	}
}

// Stop останавливает один или все стримы (variadic). С аргументом — строгий порядок per-счёт:
// cancel → Close стрима → остановить воркер → дождаться wg → удалить из карты. Без аргументов — ВСЕ.
func (p *AccountStreamProvider) Stop(accounts ...string) error {
	if len(accounts) == 0 {
		p.cancel()
		p.mu.Lock()
		all := make([]string, 0, len(p.streams))
		for a := range p.streams {
			all = append(all, a)
		}
		p.mu.Unlock()
		for _, a := range all {
			_ = p.Stop(a)
		}
		return nil
	}
	for _, a := range accounts {
		if err := p.stopAccount(a); err != nil {
			return err
		}
	}
	return nil
}

// stopAccount — остановка одного стрима счёта в строгом порядке.
func (p *AccountStreamProvider) stopAccount(accountID string) error {
	p.mu.Lock()
	s, ok := p.streams[accountID]
	p.mu.Unlock()
	if !ok {
		return nil // идемпотентность
	}
	s.cancel()
	s.mu.Lock()
	if !s.streamClosed && s.stream != nil {
		s.stream.Close()
		s.streamClosed = true
	}
	s.stopped = true
	s.mu.Unlock()

	s.wg.Wait()      // runReader завершился
	s.queueWG.Wait() // dispatchWorker завершился

	p.mu.Lock()
	delete(p.streams, accountID)
	p.mu.Unlock()
	return nil
}

// IsRunning — есть ли активный (не остановленный) поток счёта для accountID.
func (p *AccountStreamProvider) IsRunning(accountID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	s, ok := p.streams[accountID]
	if !ok {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.stopped
}

// emitLost/emitReconnected/emitExhausted — рассылка метрик счёта (account-wide).
func (s *accountStream) emitLost()        { s.provider.metrics.StreamLost(s.accountID) }
func (s *accountStream) emitReconnected() { s.provider.metrics.StreamReconnected(s.accountID) }
func (s *accountStream) emitExhausted()   { s.provider.metrics.StreamReconnectExhausted(s.accountID) }

// runReader — читает кадры счёта из канала per-счёт.
func (s *accountStream) runReader() {
	defer s.wg.Done()
	for {
		select {
		case <-s.ctx.Done():
			s.provider.logger.Debug("остановка чтения стрима счёта", zap.String("account", s.accountID))
			return
		case st, ok := <-s.evChan:
			if !ok {
				// Канал закрыт — терминальный выход. Переподключаемся, если стрим ещё нужен.
				if !s.reconnect() {
					return
				}
				continue
			}
			// Кадр пришёл — соединение живо: сбрасываем счётчик попыток переподключения.
			s.mu.Lock()
			s.reconnectAttempts = 0
			s.mu.Unlock()
			s.dispatch(st)
		}
	}
}

// dispatch — ставит кадр в очередь до редуктора (не блокирует runReader при медленном редукторе).
func (s *accountStream) dispatch(st *AccountFrame) {
	select {
	case s.queue <- st:
	case <-s.ctx.Done():
	}
}

// reconnect — перезагрузка стрима per-счёт после разрыва (не более cfg.MaxAttempts; AC-ERR.1/AC-HAPPY.8).
func (s *accountStream) reconnect() bool {
	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	s.emitLost()

	s.reconnectAttempts++
	if s.reconnectAttempts > s.cfg.MaxAttempts {
		s.provider.logger.Error("исчерпаны попытки переподключения, поток счёта потерян",
			zap.String("account", s.accountID), zap.Int("max_attempts", s.cfg.MaxAttempts))
		s.stopped = true
		s.streamClosed = true
		s.cancel()
		onLost := s.onLost
		s.mu.Unlock()

		// Реальная потеря потока → process-wide эскалация (AC-ERR.1): onLost (readiness/риск-аллокация).
		if onLost != nil {
			onLost()
		}
		s.emitExhausted()
		s.provider.removeStream(s.accountID, s)
		return false
	}

	s.provider.logger.Warn("канал счёта закрыт, переподключение",
		zap.String("account", s.accountID), zap.Int("attempt", s.reconnectAttempts), zap.Int("max_attempts", s.cfg.MaxAttempts))
	s.streamClosed = true

	delay := s.backoff
	s.backoff = min(s.backoff*2, s.cfg.MaxBackoff)
	after := s.after
	if after == nil {
		after = time.After
	}
	s.mu.Unlock()

	select {
	case <-s.ctx.Done():
		return false
	case <-after(delay):
	}

	s.mu.Lock()
	if s.stopped || s.ctx.Err() != nil {
		s.mu.Unlock()
		return false
	}
	stream, evChan := s.provider.client.NewAccountStream(s.ctx, s.accountID)
	s.stream = stream
	s.evChan = evChan
	s.streamClosed = false
	s.backoff = s.cfg.InitialBackoff
	hook := s.hook // на успешный reconnect → re-arm readiness (SetAccountStreamOK(true))
	s.mu.Unlock()

	stream.Start()
	s.emitReconnected()
	s.provider.logger.Info("стрим счёта переподключён", zap.String("account", s.accountID))
	// consumer не меняется при reconnect — dispatchWorker продолжает работать (consume вне лока).
	if hook != nil {
		hook()
	}
	return true
}

// setReconnectedHook — установка колбэка успешного переподключения для одного стрима (AC-HAPPY.9).
func (s *accountStream) setReconnectedHook(f func()) {
	s.mu.Lock()
	s.hook = f
	s.mu.Unlock()
}

// removeStream — отцепление стрима из карты при исчерпании reconnect со сверкой идентичности.
func (p *AccountStreamProvider) removeStream(accountID string, s *accountStream) {
	p.mu.Lock()
	if cur, ok := p.streams[accountID]; ok && cur == s {
		delete(p.streams, accountID)
		s.cancel() // останавливаем dispatchWorker этого стрима
		s.queueWG.Wait()
	}
	p.mu.Unlock()
}
