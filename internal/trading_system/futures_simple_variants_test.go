package trading_system

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestFuturesSimpleVariantsCanonicalIdentity(t *testing.T) {
	ts, old := simpleFixture(t, simpleReversalPrices())
	old.IdempotencyKey = []string{"version"}
	explicit := old.Clone()
	explicit.LogicVariant = "ma_reversal"
	explicit.LogicRevision = 1
	key, params, err := old.GenerateKey()
	require.NoError(t, err)
	other, otherParams, err := explicit.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, key, other)
	require.Equal(t, params, otherParams)
	require.Equal(t, "ma_reversal", params["logic_variant"])
	require.Equal(t, 2, params["moving_average_period"])
	require.Empty(t, old.LogicVariant)
	fp, err := ComputeResultFingerprint(old, nil, ReportMetricContext{}, nil)
	require.NoError(t, err)
	fp2, err := ComputeResultFingerprint(explicit, nil, ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.Equal(t, fp, fp2)
	explicit.MovingAveragePeriod = 3
	_, changed, err := explicit.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, 3, changed["moving_average_period"])
	fp2, err = ComputeResultFingerprint(explicit, nil, ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.NotEqual(t, fp, fp2)
	for _, bad := range []struct {
		name     string
		revision int
	}{{"ma_reversal", 0}, {"", 1}, {"missing", 1}, {"ma_reversal", 2}} {
		c := old.Clone()
		c.LogicVariant = bad.name
		c.LogicRevision = bad.revision
		require.Error(t, ts.ApplyConfig(c))
		_, _, err = c.GenerateKey()
		require.Error(t, err)
	}
	old.IdempotencyKey = nil
	key, _, err = old.GenerateKey()
	require.NoError(t, err)
	require.Empty(t, key)
}
