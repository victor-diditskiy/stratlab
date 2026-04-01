
LOCAL_POSTGRESQL_DB?=shares_analyzer
LOCAL_POSTGRESQL_TEST_DB?=shares_analyzer_test
LOCAL_POSTGRESQL_PORT?=5432
GOPATH:=$(shell go env GOPATH)

.PHONY: mock
mock:
	$(GOPATH)/bin/mockgen -source=internal/moex/exporter/exporter.go -destination=internal/moex/exporter/mock/mock.go -package=mock
	$(GOPATH)/bin/mockgen -source=internal/price/provider/provider.go -destination=internal/price/provider/mock/moex_provider_mock.go -package=mock
	$(GOPATH)/bin/mockgen -source=internal/store/securities.go -destination=internal/store/mocks/securities_store_mock.go -package=mock_store
	$(GOPATH)/bin/mockgen -source=internal/store/price_candle_store.go -destination=internal/store/mocks/price_candle_store_mock.go -package=mock_store
	$(GOPATH)/bin/mockgen -source=internal/store/trading_date_store.go -destination=internal/store/mocks/trading_date_store_mock.go -package=mock_store
	$(GOPATH)/bin/mockgen -source=internal/store/sma_store.go -destination=internal/store/mocks/sma_store_mock.go -package=mock_store
	$(GOPATH)/bin/mockgen -source internal/trading_system/deals/deal_factory.go -destination=internal/trading_system/deals/mocks/deal_factory.go internal/trading_system/deals/deal_factory.go DealFactoryinterface
	$(GOPATH)/bin/mockgen -source internal/trading_system/trading_system.go -destination=internal/trading_system/mocks/trading_system.go internal/trading_system/interface.go TradingSystem

create-migration:
ifndef NAME
	$(error NAME не задан. Использование: make create-migration NAME=<имя>)
endif
	(cd ./migrations; goose create $(NAME) sql)

migrate-up:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=vdiditskiy database=$(LOCAL_POSTGRESQL_DB) sslmode=disable timezone=UTC" up)

migrate-down:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=vdiditskiy database=$(LOCAL_POSTGRESQL_DB) sslmode=disable timezone=UTC" down)

# Тестовая БД
test-db-create:
	PGPASSWORD=vdiditskiy createdb -h localhost -p $(LOCAL_POSTGRESQL_PORT) -U vdiditskiy $(LOCAL_POSTGRESQL_TEST_DB) || true

test-db-drop:
	PGPASSWORD=vdiditskiy dropdb -h localhost -p $(LOCAL_POSTGRESQL_PORT) -U vdiditskiy $(LOCAL_POSTGRESQL_TEST_DB) || true

test-db-migrate-up:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=vdiditskiy database=$(LOCAL_POSTGRESQL_TEST_DB) sslmode=disable timezone=UTC" up)

test-db-migrate-down:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=vdiditskiy database=$(LOCAL_POSTGRESQL_TEST_DB) sslmode=disable timezone=UTC" down)

test-db-reset: test-db-drop test-db-create test-db-migrate-up
