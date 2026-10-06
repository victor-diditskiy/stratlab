package account_stream

import (
	"context"
	"time"
)

// GenerationIdentity — полная identity подписки, поколения которой создаёт владелец t-41.
type GenerationIdentity struct {
	AuthGeneration         uint64
	TransportGeneration    uint64
	SubscriptionGeneration uint64
}

// AccountFrame переносит canonical state и транспортные метаданные через очереди.
// Метаданные намеренно не входят в сериализуемый AccountState.
type AccountFrame struct {
	State      *AccountState
	Identity   GenerationIdentity
	ReceivedAt time.Time
	ctx        context.Context
	ack        chan ApplyOutcome
}

// ApplyOutcome описывает завершение канонической обработки кадра.
type ApplyOutcome uint8

const (
	ApplyRejected ApplyOutcome = iota
	ApplyPersisted
	ApplyDeduplicated
)

func newAccountFrame(state *AccountState) *AccountFrame {
	return &AccountFrame{State: state, ReceivedAt: time.Now().UTC()}
}

func cloneAccountState(s *AccountState) *AccountState {
	if s == nil {
		return &AccountState{Positions: []*Position{}, Cash: []*Money{}}
	}
	cp := &AccountState{
		Equity: s.Equity, UnrealizedProfit: s.UnrealizedProfit,
		Portfolio: s.Portfolio,
		Positions: make([]*Position, 0, len(s.Positions)),
		Cash:      make([]*Money, 0, len(s.Cash)),
	}
	if s.PortfolioMC != nil {
		v := *s.PortfolioMC
		cp.PortfolioMC = &v
	}
	if s.PortfolioFORTS != nil {
		v := *s.PortfolioFORTS
		cp.PortfolioFORTS = &v
	}
	for _, p := range s.Positions {
		if p != nil {
			v := *p
			cp.Positions = append(cp.Positions, &v)
		}
	}
	for _, m := range s.Cash {
		if m != nil {
			v := *m
			cp.Cash = append(cp.Cash, &v)
		}
	}
	return cp
}
