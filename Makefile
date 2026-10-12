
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
	$(GOPATH)/bin/mockgen -source=internal/store/dividend_store.go -destination=internal/store/mocks/dividend_store_mock.go -package=mock_store
	$(GOPATH)/bin/mockgen -source internal/trading_system/deals/deal_factory.go -destination=internal/trading_system/deals/mocks/deal_factory.go internal/trading_system/deals/deal_factory.go DealFactoryinterface
	$(GOPATH)/bin/mockgen -source internal/trading_system/trading_system.go -destination=internal/trading_system/mocks/trading_system.go internal/trading_system/interface.go TradingSystem
	$(GOPATH)/bin/mockgen -source internal/trading_system/executor.go -destination=internal/trading_system/mocks/ts_executor_mock.go internal/trading_system/executor.go TSExecutorInterface

generate:
	go generate ./internal/trading_system/...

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

SWAG_DIR:=docs
$(SWAG_DIR): internal/api/*.go
	go install github.com/swaggo/swag/cmd/swag@v1.16.2
	$(GOPATH)/bin/swag init -g internal/api/server.go -o $(SWAG_DIR) --parseDependency --parseInternal

.PHONY: swagger
swagger: $(SWAG_DIR)

.PHONY: swagger-force
swagger-force:
	go install github.com/swaggo/swag/cmd/swag@v1.16.2
	$$(go env GOPATH)/bin/swag init -g internal/api/server.go -o $(SWAG_DIR) --parseDependency --parseInternal

SWAGGER_UI_PORT:=8082
SWAGGER_UI_DIR:=.swagger-ui

.PHONY: swagger-ui-init
swagger-ui-init:
	@if [ ! -d "$(SWAGGER_UI_DIR)" ]; then \
		git clone --depth 1 https://github.com/swagger-api/swagger-ui.git $(SWAGGER_UI_DIR); \
	fi

.PHONY: swagger-ui
swagger-ui: swagger-ui-init
	@echo ""
	@echo "=== Swagger UI ==="
	@echo "Swagger UI склонирован в $(SWAGGER_UI_DIR)/dist"
	@echo "Запусти на хосте (из корня проекта!):"
	@echo "  cd .swagger-ui/dist && python3 -m http.server $(SWAGGER_UI_PORT)"
	@echo ""
	@echo "Открой http://localhost:$(SWAGGER_UI_PORT)/?url=../docs/swagger.yaml в браузере"
	@echo "Или вставь содержимое docs/swagger.yaml вручную через \"Paste swagger spec\""

## Observability (Prometheus + Grafana), t-26
.PHONY: observability-up observability-down observability-logs
observability-up:
	docker-compose -f deploy/observability/docker-compose.yml up -d
	open http://localhost:9000
	@echo "Prometheus: http://localhost:9091  Grafana: http://localhost:9000 (admin/admin)"

observability-down:
	docker-compose -f deploy/observability/docker-compose.yml down

observability-logs:
	docker-compose -f deploy/observability/docker-compose.yml logs

# Проверки затронутых T-62 пакетов; набор можно расширить через LINT_PACKAGES.
LINT_PACKAGES ?= ./internal/instruments ./internal/config ./internal/store ./internal/di
LINT_FILES ?= internal/instruments internal/config/instrument.go internal/config/instrument_test.go internal/store/securities.go internal/store/deal.go internal/store/report_test.go internal/testdb/report_schema.go internal/di/instruments.go
.PHONY: lint
lint:
	@test -z "$$(gofmt -l $(LINT_FILES))" || (gofmt -l $(LINT_FILES); exit 1)
	go vet -mod=readonly $(LINT_PACKAGES)
