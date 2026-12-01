.PHONY: build lint test mcp

build:
	powershell -ExecutionPolicy Bypass -File ./scripts/build.ps1

lint:
	go vet ./...

test: 
	go test -cover ./...

mcp:
	npx @modelcontextprotocol/inspector go run .
