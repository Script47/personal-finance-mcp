package main

import (
	"context"
	"log"
	"portfolio-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "portfolio",
		Version: "1.0.0",
	}, nil)

	getPortfolioDefinition, err := tools.GetPortfolioDefinition()

	if err != nil {
		log.Fatal(err)
	}

	mcp.AddTool(server, &getPortfolioDefinition, tools.GetPortfolio)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
