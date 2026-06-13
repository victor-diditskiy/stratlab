package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAvailableTradingSystems_Functional(t *testing.T) {
	// Запускаем сервер на случайном порту
	ln := findFreePort(t)
	server := NewServer(nil, nil, nil, nil)

	httpServer := &http.Server{
		Addr:    ln,
		Handler: server,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()

	time.Sleep(50 * time.Millisecond)

	baseURL := "http://" + ln + "/api/v1/available-trading-systems"

	t.Run("returns 200 with list of trading systems", func(t *testing.T) {
		resp, err := http.Get(baseURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

		var result GetAvailableTradingSystemsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.NotEmpty(t, result.TradingSystems)
		assert.Contains(t, result.TradingSystems, "simple")
		assert.Contains(t, result.TradingSystems, "Momentum")
	})
}