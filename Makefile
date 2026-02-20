GO ?= go
PKG ?= ./...
CMD ?= ./cmd/mylinter
BIN ?= ./mylinter

.PHONY: fmt lint lint-fix test build

fmt:
	gofumpt -w .

lint:
	golangci-lint run ./... -c .golangci.yml

lint-fix:
	golangci-lint run ./... -c .golangci.yml --fix

test:
	$(GO) test $(PKG)

build:
	$(GO) build -o $(BIN) $(CMD)
