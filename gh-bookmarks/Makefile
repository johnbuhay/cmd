.DEFAULT_GOAL := build

## build: build the CLI in bin/
build:
	go build -o bin/gh-bookmarks .
.PHONY: build

## test: run the tests, and vet for macOS, Linux and Windows
test:
	go test ./...
	GOOS=darwin CGO_ENABLED=0 go vet ./...
	GOOS=linux CGO_ENABLED=0 go vet ./...
	GOOS=windows CGO_ENABLED=0 go vet ./...
.PHONY: test

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
.PHONY: help
