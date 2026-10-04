// main_test.go — интеграционные тесты хелсчеков (t-26, E.17, AC-HAPPY.6/13, AC-ERR.4):
// /healthz, /readyz, /health/robots в том же mux, что и /metrics. Чистые httptest без реального порта.
package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
)

// healthyProcess — реестр, где все критичные singleton'ы в норме + супервизор жив.
func healthyProcess(t *testing.T) *monitoring.HealthRegistry {
	t.Helper()
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.SetProcess(monitoring.ProcessHealth{
		DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true,
		TradeStreamOK: true, TradeLensOK: true, // t-34, task-6.4: трейд-лента в норме
		AccountStreamOK: true, // t-35, require 16: поток счёта в норме
	})
	return reg
}

func doGET(t *testing.T, mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// TestHealthz_OK — liveness процесса: супервизор жив → /healthz 200.
func TestHealthz_OK(t *testing.T) {
	reg := healthyProcess(t)
	mux := buildMetricsMux(monitoring.NewMetrics(nil, nil, "account-1"), reg)

	rec := doGET(t, mux, "/healthz")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "ok", rec.Body.String())
}

// TestReadyz_OK_Then503OnDegradation — /readyz 200 в норме; при деградации критичного singleton'а (
// async-bus пал) — 503, при этом /healthz продолжает 200 (живой liveness при не-ready; AC-HAPPY.6/AC-ERR.4).
func TestReadyz_OK_Then503OnDegradation(t *testing.T) {
	reg := healthyProcess(t)
	mux := buildMetricsMux(monitoring.NewMetrics(nil, nil, "account-1"), reg)

	require.Equal(t, http.StatusOK, doGET(t, mux, "/readyz").Code)

	// Деградация singleton'а (async-bus closed) → не ready.
	ph := reg.ProcessSnapshot()
	ph.AsyncAlive = false
	reg.SetProcess(ph)

	assert.Equal(t, http.StatusServiceUnavailable, doGET(t, mux, "/readyz").Code)
	assert.Equal(t, http.StatusOK, doGET(t, mux, "/healthz").Code, "liveness жив при не-ready (AC-HAPPY.6)")
}

// TestHealthz_503WhenLoopDown — супервизор-цикл не поднят → /healthz 503.
func TestHealthz_503WhenLoopDown(t *testing.T) {
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.SetProcess(monitoring.ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true})
	mux := buildMetricsMux(m, reg)

	assert.Equal(t, http.StatusServiceUnavailable, doGET(t, mux, "/healthz").Code)
}

// TestHealthRobots_JSON — /health/robots возвращает JSON per-робот сводок из HealthRegistry.
func TestHealthRobots_JSON(t *testing.T) {
	m := monitoring.NewMetrics(nil, nil, "account-1")
	reg := m.NewHealthRegistry("account-1")
	reg.UpdateRobot(monitoring.HealthRecord{RobotID: "r1", Symbol: "CRU6@RTSX", Phase: "running", Up: true, Ready: true, StalenessSeconds: 3.5})
	mux := buildMetricsMux(m, reg)

	rec := doGET(t, mux, "/health/robots")
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var out []monitoring.HealthRecord
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Len(t, out, 1)
	assert.Equal(t, "r1", out[0].RobotID)
	assert.True(t, out[0].Ready)
}

// TestStartMetricsServer_OccupiedPort_FailsFast — t-30 AC-ERR.3: занятый метрический порт → ошибка
// (fail-fast в main: exit 1), а не продолжение работы без метрик.
func TestStartMetricsServer_OccupiedPort_FailsFast(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	addr := ln.Addr().String()

	reg := healthyProcess(t)
	mux, err := startMetricsServer(zap.NewNop(), monitoring.NewMetrics(nil, nil, "account-1"), reg, addr)
	require.Error(t, err, "занятый порт должен вернуть ошибку (fail-fast)")
	require.Nil(t, mux, "при ошибке bind mux не отдаётся")
}

// TestStartMetricsServer_FreePort_Starts — t-30 AC-ERR.3: свободный порт → старт без ошибки, mux готов.
func TestStartMetricsServer_FreePort_Starts(t *testing.T) {
	reg := healthyProcess(t)
	mux, err := startMetricsServer(zap.NewNop(), monitoring.NewMetrics(nil, nil, "account-1"), reg, "127.0.0.1:0")
	require.NoError(t, err)
	require.NotNil(t, mux, "на свободном порту сервер метрик стартует")
}
