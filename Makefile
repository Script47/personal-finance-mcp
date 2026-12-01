.PHONY: build lint test mcp

VERSION ?= dev

build:
	powershell -ExecutionPolicy Bypass -File ./scripts/build.ps1 -Version "$(VERSION)"

lint:
	go vet ./...

test: 
	go test -cover ./...

mcp:
	npx @modelcontextprotocol/inspector go run .
