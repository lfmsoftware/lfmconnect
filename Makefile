VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/khuopio/lfmconnect/internal/version.Version=$(VERSION)
GOBUILD := CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)'

.PHONY: all build build-all test lint fmt check clean

all: check build

build: ## Build both programs for this computer into bin/
	$(GOBUILD) -o bin/ ./cmd/...

build-all: ## Build for x86-64 (Wyse, servers) and arm64 (Raspberry Pi) into dist/
	mkdir -p dist/linux-amd64 dist/linux-arm64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o dist/linux-amd64/ ./cmd/...
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o dist/linux-arm64/ ./cmd/...

test: ## Run all tests with the race detector
	go test -race ./...

lint: ## Run the linters
	golangci-lint run

fmt: ## Format the code
	golangci-lint fmt

check: lint test ## Everything to run before a pull request

clean:
	rm -rf bin dist
