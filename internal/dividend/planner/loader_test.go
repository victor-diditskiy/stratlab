package planner

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoader_Load_HappyPath(t *testing.T) {
	// Read test HTML
	testDataPath := filepath.Join("testdata", "dividends.html")
	htmlContent, err := os.ReadFile(testDataPath)
	require.NoError(t, err, "Failed to read test data file")

	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write(htmlContent)
	}))
	defer server.Close()

	// Create loader with test config
	config := &Config{
		URL:            server.URL + "/%d",
		TimeoutSeconds: 10,
		RetryCount:     3,
	}
	loader := NewLoader(config)

	// Load page
	body, err := loader.Load(context.Background(), 2025)
	require.NoError(t, err, "Failed to load page")

	// Verify content
	content, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Contains(t, string(content), "Дивиденд")
}

func TestLoader_Load_RetryOnError(t *testing.T) {
	attemptCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attemptCount++
		if attemptCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("<html><body>OK</body></html>"))
	}))
	defer server.Close()

	config := &Config{
		URL:            server.URL + "/%d",
		TimeoutSeconds: 10,
		RetryCount:     3,
	}
	loader := NewLoader(config)

	body, err := loader.Load(context.Background(), 2025)
	require.NoError(t, err)
	assert.NotNil(t, body)
	assert.Equal(t, 3, attemptCount)
}

func TestLoader_Load_AllRetriesFailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := &Config{
		URL:            server.URL + "/%d",
		TimeoutSeconds: 10,
		RetryCount:     2,
	}
	loader := NewLoader(config)

	_, err := loader.Load(context.Background(), 2025)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "all retries exhausted")
}

func TestLoader_Load_InvalidURL(t *testing.T) {
	config := &Config{
		URL:            "http://invalid-domain-that-does-not-exist.local",
		TimeoutSeconds: 1,
		RetryCount:     1,
	}
	loader := NewLoader(config)

	_, err := loader.Load(context.Background(), 2025)
	require.Error(t, err)
}

func TestLoader_Load_ContextCancelled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {}
	}))
	defer server.Close()

	config := &Config{
		URL:            server.URL + "/%d",
		TimeoutSeconds: 10,
		RetryCount:     1,
	}
	loader := NewLoader(config)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := loader.Load(ctx, 2025)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}