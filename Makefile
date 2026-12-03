.PHONY: build run

build:
	@go build -o bin/server  ./cmd/server

run:
	@air -c .air.toml