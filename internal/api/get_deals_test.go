package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestT67DealAPIProjectionPreservesOrdinalAndFraction(t *testing.T) {
	ordinal := 0
	deal := &store.Deal{
		ID: "deal-1", ExecutionID: "execution-1", ReportOrdinal: &ordinal,
		Type:      store.DealTypeLong,
		InDate:    time.Date(2025, 1, 2, 3, 4, 5, 0, time.FixedZone("test", 3*60*60)),
		OutDate:   time.Date(2025, 1, 3, 3, 4, 5, 0, time.FixedZone("test", 3*60*60)),
		ProfitRel: .125, MFERel: .25, MAERel: -.05,
	}

	item := dealItemFromStore(deal)
	encoded, err := json.Marshal(item)
	require.NoError(t, err)
	var payload map[string]any
	require.NoError(t, json.Unmarshal(encoded, &payload))
	require.Equal(t, float64(0), payload["report_ordinal"])
	require.Equal(t, .125, payload["profit_rel"])
	require.Equal(t, .25, payload["mfe_rel"])
	require.Equal(t, -.05, payload["mae_rel"])
	require.Equal(t, "2025-01-02T00:04:05Z", payload["in_date"])

	deal.ReportOrdinal = nil
	item = dealItemFromStore(deal)
	encoded, err = json.Marshal(item)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(encoded, &payload))
	require.Nil(t, payload["report_ordinal"])
}
