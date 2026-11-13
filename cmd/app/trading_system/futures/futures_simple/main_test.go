package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const customTestConfig = `version: "2"
instrument_type: CNY
start_capital: 4321
allocation_per_position: 2
absolute_commission: 0.45
risk_free_rate: 0.15
date_from: "2026-01-01T00:00:00Z"
date_to: "2026-11-01T00:00:00Z"
moving_average_type: sma
moving_average_period: 3
open_deal_time: 899
close_deal_time: 901
enable_saving_execution: false
enable_saving_deals: false
`

func TestLoadConfigCustom(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.yaml")
	require.NoError(t, os.WriteFile(path, []byte(customTestConfig), 0600))
	cfg, err := loadConfig([]string{"-config", path})
	require.NoError(t, err)
	require.InDelta(t, 4321.0, cfg.StartCapital, 1e-9)
	require.Equal(t, "sma", cfg.MovingAverageType)
	require.Equal(t, 3, cfg.MovingAveragePeriod)
	require.Equal(t, 899, cfg.OpenDealTime)
	require.Equal(t, 901, cfg.CloseDealTime)
	require.False(t, cfg.EnableSavingExecution)
	require.False(t, cfg.EnableSavingDeals)
}

func TestLoadConfigDefault(t *testing.T) {
	t.Chdir("../../../../../")
	cfg, err := loadConfig(nil)
	require.NoError(t, err)
	require.Equal(t, "2", cfg.Version)
}

func TestLoadConfigErrorsBeforeDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.yaml")
	require.NoError(t, os.WriteFile(path, []byte("version: ["), 0600))
	for _, args := range [][]string{{"-config", path}, {"-config", path + ".missing"}, {"-config"}, {"-unknown"}, {"unexpected.yaml"}} {
		cfg, err := loadConfig(args)
		require.Error(t, err)
		require.Nil(t, cfg)
	}
	cfg, err := loadConfig([]string{"-h"})
	require.ErrorIs(t, err, flag.ErrHelp)
	require.Nil(t, cfg)
}
