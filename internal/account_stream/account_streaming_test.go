package account_stream

import (
	"context"
	"testing"
	"time"

	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type testAccountStreamHandle struct{}

func (testAccountStreamHandle) Start() {}
func (testAccountStreamHandle) Close() {}

func TestRealAccountStreamingBindsIdentityToStreamHandle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	responses := make(chan *accounts_service.GetAccountResponse, 1)
	active := GenerationIdentity{AuthGeneration: 2, TransportGeneration: 5, SubscriptionGeneration: 8}
	providerCalls := 0
	streaming := &RealAccountStreaming{
		logger: zap.NewNop(),
		generation: func(string) GenerationIdentity {
			providerCalls++
			return active
		},
		streamFactory: func(context.Context, string) (AccountStreamHandle, <-chan *accounts_service.GetAccountResponse) {
			return testAccountStreamHandle{}, responses
		},
	}

	_, frames := streaming.NewAccountStream(ctx, "account-1")
	active = GenerationIdentity{AuthGeneration: 2, TransportGeneration: 5, SubscriptionGeneration: 9}
	responses <- &accounts_service.GetAccountResponse{}

	select {
	case frame := <-frames:
		require.Equal(t, GenerationIdentity{AuthGeneration: 2, TransportGeneration: 5, SubscriptionGeneration: 8}, frame.Identity,
			"late response from the old handle must retain the identity captured when that handle opened")
		require.False(t, frame.ReceivedAt.IsZero())
		require.Equal(t, 1, providerCalls, "generation provider is sampled once per stream, not once per frame")
	case <-time.After(time.Second):
		t.Fatal("account frame was not forwarded")
	}
}
