package api

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAvailableTradingSystems_Functional(t *testing.T) {
	// Запускаем сервер на случайном порту
	ln := findFreePort(t)
	// Создаём factory без trading systems - будет возвращать 503
	server := NewServer(nil, nil, nil, nil, nil)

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

	t.Run("returns 503 when factory is not initialized", func(t *testing.T) {
		resp, err := http.Get(baseURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	})
}