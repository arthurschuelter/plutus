.PHONY: help api tui build test fmt vet lint lint-fix tidy clean

BINARY := bin/api
PKG := ./cmd/api

help: 
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-8s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

server:
	go run $(PKG)

tui:
	go run ./cmd/tui -lang pt-BR

build:
	go build -o $(BINARY) $(PKG)

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
