# Load .env if it exists (the leading "-" means: don't fail if missing)
-include .env
export

MIGRATIONS = internal/database/migrations

# Fails fast with a clear message if DATABASE_URL isn't set
check-env:
	@test -n "$$DB_DSN" || (echo "DB_DSN is not set. Copy .env.example to .env" && exit 1)

run: check-env
	@go run ./cmd/api

migrate-new:
	@migrate create -ext sql -dir $(MIGRATIONS) -seq $(name)

migrate-up: check-env
	@migrate -path $(MIGRATIONS) -database "$$DB_DSN" up

migrate-down: check-env
	@migrate -path $(MIGRATIONS) -database "$$DB_DSN" down 1