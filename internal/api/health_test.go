package api

import (
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findFreePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)
	defer ln.Close()
	return ln.Addr().String()
}

func TestHealth_Functional(t *testing.T) {
	// Запускаем сервер на случайном порту
	ln := findFreePort(t)
	server := NewServer(nil, nil, nil, nil, nil)

	httpServer := &http.Server{
		Addr:    ln,
		Handler: server,
	}

	// Запускаем сервер в горутине
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()

	// Ждём, пока сервер запустится
	time.Sleep(50 * time.Millisecond)

	baseURL := "http://" + ln + "/api/v1/health"

	t.Run("returns 200 with status ok", func(t *testing.T) {
		resp, err := http.Get(baseURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

		var result HealthResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, "ok", result.Status)
		assert.NotEmpty(t, result.Timestamp)
	})
}