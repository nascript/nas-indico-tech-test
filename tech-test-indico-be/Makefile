run: ## run local without docker
	go run ./cmd/server

compose-up:
	docker compose up --build

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

seed:
	go run ./scripts/seed/main.go

test:
	go test ./... -race -v

.PHONY: run compose-up migrate-up seed test