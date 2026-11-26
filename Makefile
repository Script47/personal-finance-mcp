build:
	powershell -ExecutionPolicy Bypass -File ./scripts/build.ps1

test.src:


test.mcp:
	npx @modelcontextprotocol/inspector go run .
