.PHONY: build format lint test help

build: ## Build the puzzle executable
	go build -o puzzle .

format: ## Format all Go source files with gofmt
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

lint: ## Run go vet and revive
	go vet ./...
	revive ./...

test: ## Run all Go tests
	go test ./...

help: ## List available make targets and their functions
	@awk 'BEGIN {FS = ":.*##"; printf "Available targets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
