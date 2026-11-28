build:
	powershell -ExecutionPolicy Bypass -File ./scripts/build.ps1

test:
	go test -cover ./...

mcp:
	npx @modelcontextprotocol/inspector go run .
