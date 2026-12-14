.PHONY: all test cover vet lint fmt fmt-check tidy check help

all: check ## Run all checks

test: ## Run unit tests
	go test -race -count=1 ./...

cover: ## Run tests with coverage report
	go test -count=1 -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -1

vet: ## Run go vet
	go vet ./...

lint: ## Run staticcheck (pinned as a go.mod tool dependency)
	go tool staticcheck ./...

fmt: ## Format sources
	gofmt -s -w .

fmt-check: ## Fail if any file is not gofmt-ed
	@out=$$(gofmt -s -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

tidy: ## Tidy go.mod
	go mod tidy

check: fmt-check vet lint test ## Formatting, vet, staticcheck and tests

help: ## List targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "%-10s %s\n", $$1, $$2}'
