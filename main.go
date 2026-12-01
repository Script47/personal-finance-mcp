package main

import (
	"context"
	"log"
	"personal-finance-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	version = "dev"

	registeredTools = []tools.Tool{
		tools.Portfolio{},
	}
)

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "personal-finance-mcp",
		Version: version,
	}, nil)

	for _, t := range registeredTools {
		err := t.Register(server)

		if err != nil {
			log.Fatalln(err)
		}
	}

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalln(err)
	}
}
