.PHONY: build run

build:
	@go build -o bin/api  ./cmd/api

run: build
	@unset PGPORT && ./bin/api