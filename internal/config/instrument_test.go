package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInstrumentSpecMaxAge(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, input string
		want        time.Duration
		fail        bool
	}{
		{"duplicate", "instrument_spec_max_age: 1h\ninstrument_spec_max_age: 2h", 0, true},
		{"missing", "", time.Hour, false}, {"other", "other: 1", time.Hour, false},
		{"explicit", "instrument_spec_max_age: 15m", 15 * time.Minute, false},
		{"zero", "instrument_spec_max_age: 0s", 0, true}, {"negative", "instrument_spec_max_age: -1h", 0, true},
		{"number", "instrument_spec_max_age: 0", 0, true}, {"null", "instrument_spec_max_age: null", 0, true},
		{"malformed", "instrument_spec_max_age: yesterday", 0, true}, {"sequence", "- 1h", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := InstrumentSpecMaxAge([]byte(tc.input))
			if tc.fail {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
