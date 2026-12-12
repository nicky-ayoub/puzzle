.PHONY: build format lint test release help

VERSION ?= $(shell git describe --tags --exact-match 2>/dev/null || echo development)
RELEASE_DATE ?= $(shell date -u +%Y-%m-%d)
COPYRIGHT_YEAR ?= $(shell date -u +%Y)
LDFLAGS = -X puzzle/frontend/fyne.appVersion=$(VERSION) \
	-X puzzle/frontend/fyne.releaseDate=$(RELEASE_DATE) \
	-X puzzle/frontend/fyne.copyrightYear=$(COPYRIGHT_YEAR)

build: ## Build the puzzle executable
	go build -ldflags "$(LDFLAGS)" -o puzzle .

format: ## Format all Go source files with gofmt
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

lint: ## Run go vet and revive
	go vet ./...
	revive ./...

test: ## Run all Go tests
	go test ./...

release: test lint ## Test, lint, and build a versioned release binary in dist/
	@if [ "$(VERSION)" = "development" ]; then \
		echo "Set VERSION or build from an exact release tag (for example, make release VERSION=v1.0.0)."; \
		exit 1; \
	fi
	mkdir -p dist
	go build -ldflags "$(LDFLAGS)" \
		-o "dist/puzzle-$(VERSION)-$(shell go env GOOS)-$(shell go env GOARCH)" .

help: ## List available make targets and their functions
	@awk 'BEGIN {FS = ":.*##"; printf "Available targets:\n"} /^[a-zA-Z0-9_.-]+:.*##/ {printf "  %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)
