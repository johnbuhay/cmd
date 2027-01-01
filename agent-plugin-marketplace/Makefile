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

## test-claude: compare with Claude Code's validator (local only, needs claude)
test-claude:
	TEST_CLAUDE=1 go test ./internal/cli -run TestClaudeCompatibility -count=1
.PHONY: test-claude

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
.PHONY: help
