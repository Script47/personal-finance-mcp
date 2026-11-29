package main

import (
	"context"
	"log"
	"portfolio-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	registeredTools = []tools.Tool{
		tools.Portfolio{},
	}
)

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "portfolio",
		Version: "1.0.0",
	}, nil)

	for _, t := range registeredTools {
		def, err := t.Definition()

		if err != nil {
			log.Fatal(err)
		}

		mcp.AddTool(server, def, t.Handle)
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
