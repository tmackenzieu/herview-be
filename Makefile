.PHONY: run build tidy migrate-up

run:
	go run ./cmd/api

build:
	go build -o bin/herview-be ./cmd/api

tidy:
	go mod tidy

# Requires: https://github.com/golang-migrate/migrate
migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up
