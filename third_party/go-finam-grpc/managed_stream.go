package finam

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrStreamClosed = errors.New("stream is closed")
var ErrStreamOverflow = errors.New("stream event buffer overflow")

type StreamState string

const (
	StreamNew      StreamState = "NEW"
	StreamRunning  StreamState = "RUNNING"
	StreamTerminal StreamState = "TERMINAL"
	StreamDraining StreamState = "DRAINING"
	StreamClosed   StreamState = "CLOSED"
)

type StreamIdentity struct {
	AccountID              string
	AuthGeneration         uint64
	TransportGeneration    uint64
	SubscriptionGeneration uint64
}

type StreamEvent[T any] struct {
	Payload    T
	ReceivedAt time.Time
	Identity   StreamIdentity
}

type StreamTerminalReason string

const (
	StreamSubscribeError StreamTerminalReason = "subscribe_error"
	StreamRemoteEOF      StreamTerminalReason = "remote_eof"
	StreamRemoteError    StreamTerminalReason = "remote_error"
	StreamCallerCancel   StreamTerminalReason = "caller_cancellation"
	StreamCutover        StreamTerminalReason = "cutover"
	StreamShutdown       StreamTerminalReason = "shutdown"
	StreamOverflow       StreamTerminalReason = "overflow"
)

type StreamOutcome struct {
	Source   string
	Reason   StreamTerminalReason
	Err      error
	Code     codes.Code
	At       time.Time
	Identity StreamIdentity
}

type StreamRecv[T any] func(context.Context) (T, error)
type StreamSubscribe[T any] func(context.Context) (StreamRecv[T], error)

type ManagedStreamConfig[T any] struct {
	Source    string
	Identity  StreamIdentity
	Buffer    int
	Now       func() time.Time
	Subscribe StreamSubscribe[T]
}

// ManagedStream executes one subscribe/receive attempt and publishes one terminal outcome.
// Retry and application health policy belong to callers, not this transport primitive.
type ManagedStream[T any] struct {
	mu          sync.Mutex
	state       StreamState
	ctx         context.Context
	cancel      context.CancelFunc
	config      ManagedStreamConfig[T]
	events      chan StreamEvent[T]
	done        chan StreamOutcome
	closed      chan struct{}
	startOnce   bool
	finishOnce  sync.Once
	closeReason StreamTerminalReason
	closeErr    error
}

type ManagedStreamHandle[T any] struct{ stream *ManagedStream[T] }

func NewManagedStreamHandle[T any](stream *ManagedStream[T]) ManagedStreamHandle[T] {
	return ManagedStreamHandle[T]{stream: stream}
}

func (h ManagedStreamHandle[T]) Start() { _ = h.stream.Start() }
func (h ManagedStreamHandle[T]) Close() { _ = h.stream.Close(context.Background()) }

func NewManagedStream[T any](parent context.Context, config ManagedStreamConfig[T]) *ManagedStream[T] {
	if parent == nil {
		parent = context.Background()
	}
	if config.Buffer < 0 {
		config.Buffer = 0
	}
	if config.Now == nil {
		config.Now = time.Now
	}
	ctx, cancel := context.WithCancel(parent)
	return &ManagedStream[T]{
		state:  StreamNew,
		ctx:    ctx,
		cancel: cancel,
		config: config,
		events: make(chan StreamEvent[T], config.Buffer),
		done:   make(chan StreamOutcome, 1),
		closed: make(chan struct{}),
	}
}

func (s *ManagedStream[T]) Events() <-chan StreamEvent[T] { return s.events }
func (s *ManagedStream[T]) Done() <-chan StreamOutcome    { return s.done }

func (s *ManagedStream[T]) State() StreamState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

func (s *ManagedStream[T]) Start() error {
	s.mu.Lock()
	if s.state == StreamRunning {
		s.mu.Unlock()
		return nil
	}
	if s.state != StreamNew || s.startOnce {
		s.mu.Unlock()
		return ErrStreamClosed
	}
	s.startOnce = true
	s.state = StreamRunning
	s.mu.Unlock()
	go s.run()
	return nil
}

func (s *ManagedStream[T]) Close(ctx context.Context) error {
	return s.CloseWithOutcome(ctx, StreamShutdown, nil)
}

func (s *ManagedStream[T]) CloseWithOutcome(ctx context.Context, reason StreamTerminalReason, cause error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if reason != StreamShutdown && reason != StreamCutover {
		return errors.New("managed stream close reason must be shutdown or cutover")
	}
	s.mu.Lock()
	switch s.state {
	case StreamClosed:
		s.mu.Unlock()
		return nil
	case StreamNew:
		s.state = StreamDraining
		s.closeReason = reason
		s.closeErr = cause
		s.mu.Unlock()
		s.cancel()
		s.finish(reason, cause)
		s.setClosed()
		return nil
	case StreamTerminal:
		s.state = StreamClosed
		s.mu.Unlock()
		s.cancel()
		select {
		case <-s.closed:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	case StreamRunning:
		s.state = StreamDraining
		s.closeReason = reason
		s.closeErr = cause
		s.mu.Unlock()
		s.cancel()
	case StreamDraining:
		s.mu.Unlock()
	}
	select {
	case <-s.closed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *ManagedStream[T]) run() {
	if s.config.Subscribe == nil {
		s.finish(StreamSubscribeError, errors.New("stream subscribe function is nil"))
		return
	}
	recv, err := s.config.Subscribe(s.ctx)
	if err != nil {
		s.finish(StreamSubscribeError, err)
		return
	}
	if recv == nil {
		s.finish(StreamSubscribeError, errors.New("stream subscribe returned nil receiver"))
		return
	}
	for {
		payload, recvErr := recv(s.ctx)
		if recvErr != nil {
			s.finish(classifyStreamError(s.ctx, recvErr), recvErr)
			return
		}
		event := StreamEvent[T]{Payload: payload, ReceivedAt: s.config.Now(), Identity: s.config.Identity}
		select {
		case s.events <- event:
		case <-s.ctx.Done():
			s.finish(StreamCallerCancel, context.Cause(s.ctx))
			return
		default:
			s.finish(StreamOverflow, ErrStreamOverflow)
			return
		}
	}
}

func (s *ManagedStream[T]) finish(reason StreamTerminalReason, err error) {
	s.finishOnce.Do(func() {
		s.cancel()
		s.mu.Lock()
		if s.closeReason != "" {
			reason = s.closeReason
			err = s.closeErr
		}
		if s.state == StreamDraining && s.closeReason != "" {
			s.state = StreamClosed
		} else if s.state != StreamClosed {
			s.state = StreamTerminal
		}
		s.mu.Unlock()
		close(s.events)
		s.done <- StreamOutcome{Source: s.config.Source, Reason: reason, Err: err,
			Code: status.Code(err), At: s.config.Now(), Identity: s.config.Identity}
		close(s.done)
		close(s.closed)
	})
}

func (s *ManagedStream[T]) setClosed() {
	s.mu.Lock()
	if s.state == StreamDraining || s.state == StreamTerminal {
		s.state = StreamClosed
	}
	s.mu.Unlock()
}

func classifyStreamError(ctx context.Context, err error) StreamTerminalReason {
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return StreamCallerCancel
	}
	if errors.Is(err, io.EOF) {
		return StreamRemoteEOF
	}
	return StreamRemoteError
}
