package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type t67ResponseExecutionStore struct {
	store.ExecutionStoreInterface
	list []*store.TradingSystemExecution
}

func (s t67ResponseExecutionStore) FindBy(context.Context, store.ExecutionFilters) ([]*store.TradingSystemExecution, error) {
	return s.list, nil
}

func TestT67ExecutionResponseFractionsAndAliases(t *testing.T) {
	half, zero := .5, 0.0
	server := &Server{executionStore: t67ResponseExecutionStore{list: []*store.TradingSystemExecution{
		{ID: "fraction", ProfitRel: &half, MetricsContractVersion: store.MetricsContractV1},
		{ID: "zero", ProfitRel: &zero}, {ID: "unknown", ProfitRel: nil},
	}}}
	recorder := httptest.NewRecorder()
	server.handleGetExecutions(recorder, httptest.NewRequest("GET", "/executions?ts_name=fixture", nil))
	require.Equal(t, 200, recorder.Code)
	var response struct {
		Executions []map[string]interface{} `json:"executions"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Len(t, response.Executions, 3)
	require.Equal(t, .5, response.Executions[0]["profit_fraction"])
	require.Equal(t, 50.0, response.Executions[0]["profit_rel"])
	require.Equal(t, 0.0, response.Executions[1]["profit_fraction"])
	require.Equal(t, 0.0, response.Executions[1]["profit_rel"])
	require.Nil(t, response.Executions[2]["profit_fraction"])
	require.Nil(t, response.Executions[2]["profit_rel"])
	require.Nil(t, response.Executions[2]["annual_return"])
}

func TestT67MetricDistributionRejectsUnsupportedMetricAsBadRequest(t *testing.T) {
	server := &Server{}
	recorder := httptest.NewRecorder()
	server.handleGetMetricDistribution(recorder, httptest.NewRequest("GET", "/metric-distribution?metric_name=math_expectation", nil))
	require.Equal(t, 400, recorder.Code)
	require.Contains(t, recorder.Body.String(), "unsupported metric_name")
}
