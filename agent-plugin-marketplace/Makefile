.DEFAULT_GOAL := build

## build: build the CLI in bin/
build:
	go build -o bin/agent-plugin-marketplace .
.PHONY: build

## test: run the tests and Go vet
test:
	go test ./...
	go vet ./...
.PHONY: test

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
.PHONY: help
