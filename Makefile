BIN            ?= kiro-imefix
PREFIX         ?= $(HOME)/.local
VERSION        ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GO             ?= go
GOLANGCI_LINT  ?= golangci-lint
LDFLAGS        := -s -w -X main.version=$(VERSION)

.DEFAULT_GOAL := help

.PHONY: help build test cover vet fmt fmt-check lint install uninstall snapshot clean

help: ## Print this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build bin/kiro-imefix
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o bin/$(BIN) ./cmd/kiro-imefix

test: ## Run the unit tests with the race detector
	$(GO) test -race ./...

cover: ## Run the unit tests and print total coverage
	$(GO) test -covermode=atomic -coverprofile=coverage.out ./...
	@$(GO) tool cover -func=coverage.out | tail -1

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format the Go source
	$(GO) fmt ./...

fmt-check: ## Fail when the source is not gofmt-clean
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed for:"; echo "$$out"; exit 1; fi

lint: ## Run golangci-lint
	$(GOLANGCI_LINT) run ./...

install: build ## Install kiro-imefix into $(PREFIX)/bin
	install -d $(PREFIX)/bin
	install -m 755 bin/$(BIN) $(PREFIX)/bin/$(BIN)

uninstall: ## Remove the installed binary
	rm -f $(PREFIX)/bin/$(BIN)

snapshot: ## Build release archives locally with GoReleaser, no publish
	goreleaser release --snapshot --clean

clean: ## Remove build output and coverage files
	rm -rf bin dist coverage.out
