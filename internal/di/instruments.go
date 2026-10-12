package di

import (
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/instruments"
)

// BuildInstrumentSpecProvider — автономная сборка для T-72/T-73 без risk-manager.
// policyYAML — конфигурация на границе процесса; provider получает уже разрешённый TTL.
func BuildInstrumentSpecProvider(asset instruments.AssetSource, securities instruments.SecuritySource, policyYAML []byte) (*instruments.Provider, error) {
	ttl, err := config.InstrumentSpecMaxAge(policyYAML)
	if err != nil {
		return nil, err
	}
	return instruments.New(asset, securities, instruments.Policy{MaxAge: ttl, Timeout: 5 * time.Second}, time.Now)
}

// InstrumentSpecProvider использует существующие transport/store контейнера. Владелец вызывает Stop.
// В текущий fixed-size robot path не вмешивается: consumers подключаются задачами T-72/T-73.
func (c *Container) InstrumentSpecProvider(policyYAML []byte) (*instruments.Provider, error) {
	return BuildInstrumentSpecProvider(c.FinamClient().NewAssetServiceClient(), c.SecuritiesStore(), policyYAML)
}
