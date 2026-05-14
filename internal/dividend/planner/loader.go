package planner

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/loader_mock.go -package=mock_planner -source=loader.go

// Config конфигурация загрузчика дивидендов
type Config struct {
	URL            string `yaml:"url"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
	RetryCount     int    `yaml:"retry_count"`
}

// Loader загружает HTML страницу с дивидендами
type Loader struct {
	client *http.Client
	config *Config
}

// NewLoader создает новый Loader
func NewLoader(config *Config) *Loader {
	return &Loader{
		client: &http.Client{
			Timeout: time.Duration(config.TimeoutSeconds) * time.Second,
		},
		config: config,
	}
}

// Load загружает HTML страницу с retry логикой
func (l *Loader) Load(ctx context.Context, year int) (io.Reader, error) {
	var lastErr error

	url := fmt.Sprintf(l.config.URL, year)
	for i := 0; i < l.config.RetryCount; i++ {
		time.Sleep(100 * time.Millisecond)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}

		req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

		resp, err := l.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("request failed (attempt %d/%d): %w", i+1, l.config.RetryCount, err)
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("unexpected status code: %d", resp.StatusCode)
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		// Read body into memory before closing
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read body: %w", err)
			time.Sleep(time.Second * time.Duration(i+1))
			continue
		}

		return bytes.NewReader(data), nil
	}

	return nil, fmt.Errorf("all retries exhausted: %w", lastErr)
}
