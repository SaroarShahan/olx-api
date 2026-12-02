.PHONY: build run

build:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-w -s" -o bin/api  ./cmd/api

run: build
	@./bin/api