MIGRATIONS_DIR ?= ./internal/db/migrations
NAME ?= migration_name
DB_DSN ?= postgresql://postgres:mypassword@localhost:5432/echo-chamber?sslmode=disable

.PHONY: mig-create mig-up mig-down sqlc
mig-create:
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

mig-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_DSN)" up

mig-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_DSN)" down

sqlc:
	sqlc generate
