.PHONY: build format lint test

build:
	go build ./...

format:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

lint:
	go vet ./...
	revive ./...

test:
	go test ./...
