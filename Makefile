include .envrc
MIGRATIONS_PATH = ./cmd/migrate/migrations
migration:
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(filter-out $@,$(MAKECMDGOALS))

.PHONY: migrate-up

migrate-up:
	@migrate -database $(DB_ADDR) -path $(MIGRATIONS_PATH) up

.PHONY: migrate-down

migrate-down:
	@migrate -database $(DB_ADDR) -path $(MIGRATIONS_PATH) down $(filter-out $@,$(MAKECMDGOALS))
