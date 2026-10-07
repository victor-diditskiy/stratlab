package store

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/Masterminds/squirrel"
)

func applyGeneralParameters(builder squirrel.SelectBuilder, parameters map[string][]interface{}) (squirrel.SelectBuilder, error) {
	keys := make([]string, 0, len(parameters))
	for key := range parameters {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		values := parameters[key]
		if len(values) == 0 {
			builder = builder.Where(squirrel.Expr("e.parameters ?? ?", key))
			continue
		}
		alternatives := squirrel.Or{}
		for _, value := range values {
			scalar, err := json.Marshal(map[string]interface{}{key: value})
			if err != nil {
				return builder, fmt.Errorf("encode parameter filter: %w", err)
			}
			array, err := json.Marshal(map[string]interface{}{key: []interface{}{value}})
			if err != nil {
				return builder, fmt.Errorf("encode array parameter filter: %w", err)
			}
			alternatives = append(alternatives, squirrel.Expr("e.parameters @> ?::jsonb OR e.parameters @> ?::jsonb", string(scalar), string(array)))
		}
		builder = builder.Where(alternatives)
	}
	return builder, nil
}

func applyGeneralMetrics(builder squirrel.SelectBuilder, metrics *FilterByMetrics) squirrel.SelectBuilder {
	if metrics == nil {
		return builder
	}
	payoffFilter := metrics.PayoffRatio
	if payoffFilter == nil {
		payoffFilter = metrics.WinRate
	}
	for _, item := range []struct {
		column string
		filter *ValueFilter
	}{
		{"profit_percent", metrics.ProfitPercent}, {"annual_return", metrics.AnnualReturn}, {"avg_profit_percent", metrics.AvgProfitPercent},
		{"deal_count", metrics.DealCount}, {"profit_factor", metrics.ProfitFactor}, {"recovery_factor", metrics.RecoveryFactor},
		{"payoff_ratio", payoffFilter},
		{"max_drawdown_percent", metrics.MaxDrawdownPercent}, {"fixed_max_drawdown_percent", metrics.FixedMaxDrawdownPercent},
		{"max_drawdown_period_days", metrics.MaxDrawdownPeriodDays},
	} {
		if item.filter == nil {
			continue
		}
		column := "r." + item.column
		if item.filter.Equal != nil {
			builder = builder.Where(column+" = ?", *item.filter.Equal)
		}
		if item.filter.LTE != nil {
			builder = builder.Where(column+" <= ?", *item.filter.LTE)
		}
		if item.filter.GTE != nil {
			builder = builder.Where(column+" >= ?", *item.filter.GTE)
		}
	}
	return builder
}
