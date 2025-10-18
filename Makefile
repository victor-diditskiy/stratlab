
LOCAL_POSTGRESQL_DB?=shares_analyzer
LOCAL_POSTGRESQL_PORT?=5432

create-migration:
ifndef NAME
	$(error NAME не задан. Использование: make create-migration NAME=<имя>)
endif
	(cd ./migrations; goose create $(NAME) sql)

migrate-up:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=postgres password=postgres database=$(LOCAL_POSTGRESQL_DB) sslmode=disable timezone=UTC" up)

migrate-down:
	(cd ./migrations; goose postgres "host=localhost port=$(LOCAL_POSTGRESQL_PORT) user=postgres password=postgres database=$(LOCAL_POSTGRESQL_DB) sslmode=disable timezone=UTC" down)

