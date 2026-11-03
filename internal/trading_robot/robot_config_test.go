package trading_robot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

const validRobotConfigYAML = `
account_id: "00123"
name: "cny-classic-robot"
strategy_type: "FuturesUniversalClassic"
symbol: "CRU6@RTSX"
exchange: "finam"

config:
  label: cny-classic-robot
  version: 1
  instrument_type: "CNY"
  start_capital: 100000
  absolute_commission: 0.45
  allocation_per_position: 1
  date_from: "2025-11-01T00:00:00Z"
  date_to: "2026-08-01T00:00:00Z"
  start_window_time: 581
  end_window_time: 583
  open_deal_time: 584
  close_deal_time: 586
  long_threshold: 0
  short_threshold: 0
  close_before_weekend: true
`

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "robot.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestLoadRobotConfig_Valid(t *testing.T) {
	rc, err := LoadRobotConfig(writeTemp(t, validRobotConfigYAML))
	require.NoError(t, err)
	require.NotNil(t, rc)

	assert.Equal(t, "cny-classic-robot", rc.Name)
	assert.Equal(t, "00123", rc.AccountID)
	assert.Equal(t, "FuturesUniversalClassic", rc.StrategyType)
	assert.Equal(t, "CRU6@RTSX", rc.Symbol)
	assert.Equal(t, "finam", rc.Exchange)
	require.NotNil(t, rc.Config)
	assert.Equal(t, "CNY", rc.Config.InstrumentType)
	assert.Equal(t, "1", rc.Config.Version)
	assert.Equal(t, 581, rc.Config.StartWindowTime)
}

func TestLoadRobotConfig_InvalidMissingFields(t *testing.T) {
	cases := []struct {
		name    string
		yaml    string
		wantSub string
	}{
		{"no account_id", "name: N\nstrategy_type: FuturesUniversalClassic\nsymbol: X\nconfig: {}", "account_id"},
		{"no name", "account_id: A\nstrategy_type: FuturesUniversalClassic\nsymbol: X\nconfig: {}", "name"},
		{"no strategy_type", "account_id: A\nname: N\nsymbol: X\nconfig: {}", "strategy_type"},
		{"no symbol", "account_id: A\nname: N\nstrategy_type: FuturesUniversalClassic\nconfig: {}", "symbol"},
		{"no config", "account_id: A\nname: N\nstrategy_type: FuturesUniversalClassic\nsymbol: X", "config"},
		{"missing file", "", "read robot config"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := ""
			if tc.yaml != "" {
				path = writeTemp(t, tc.yaml)
			} else {
				path = filepath.Join(t.TempDir(), "missing.yaml")
			}
			_, err := LoadRobotConfig(path)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantSub)
		})
	}
}

func TestRobotConfig_Validate(t *testing.T) {
	assert.NoError(t, (&RobotConfig{
		AccountID: "A", Name: "n", StrategyType: string(StrategyFuturesUniversalClassic), Symbol: "x",
		Config: &trading_system.FuturesUniversalClassicConfig{InstrumentType: "CNY", StartCapital: 1},
	}).Validate())

	assert.Error(t, (&RobotConfig{}).Validate())
	assert.Error(t, (&RobotConfig{Name: "n"}).Validate())
}

func TestRobotConfig_DefaultExchange(t *testing.T) {
	withExchange := &RobotConfig{Exchange: "somex"}
	assert.Equal(t, "somex", withExchange.DefaultExchange())

	without := &RobotConfig{}
	assert.Equal(t, "finam", without.DefaultExchange())
}

func TestRobotConfig_ConfigJSONRoundTrip(t *testing.T) {
	cfg := &trading_system.FuturesUniversalClassicConfig{
		Version:               "1",
		InstrumentType:        "CNY",
		StartCapital:          100000,
		AbsoluteCommission:    0.45,
		AllocationPerPosition: 1,
		StartWindowTime:       581,
		CloseDealTime:         586,
		LongThreshold:         0.1,
		CloseBeforeWeekend:    true,
	}
	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	cfg.DateFrom = &from

	raw, err := (&RobotConfig{Config: cfg}).ConfigJSON()
	require.NoError(t, err)
	require.NotEmpty(t, raw)

	restored, err := ParseConfigJSON(raw)
	require.NoError(t, err)
	require.NotNil(t, restored)
	assert.Equal(t, cfg.Version, restored.Version)
	assert.Equal(t, cfg.InstrumentType, restored.InstrumentType)
	assert.Equal(t, cfg.StartCapital, restored.StartCapital)
	assert.Equal(t, cfg.AbsoluteCommission, restored.AbsoluteCommission)
	assert.Equal(t, cfg.StartWindowTime, restored.StartWindowTime)
	assert.Equal(t, cfg.LongThreshold, restored.LongThreshold)
	assert.Equal(t, cfg.CloseBeforeWeekend, restored.CloseBeforeWeekend)
	require.NotNil(t, restored.DateFrom)
	assert.Equal(t, from, *restored.DateFrom)
}

func TestParseConfigJSON_Empty(t *testing.T) {
	_, err := ParseConfigJSON(nil)
	require.Error(t, err)
	_, err = ParseConfigJSON([]byte{})
	require.Error(t, err)
}
