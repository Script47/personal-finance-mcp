package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"portfolio-mcp/internal/portfolio"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type GetPortfolioInput struct {
	Account portfolio.Account `json:"account" jsonschema:"required"`
}

func GetPortfolio(ctx context.Context, req *mcp.CallToolRequest, input GetPortfolioInput) (*mcp.CallToolResult, any, error) {
	var resp any

	if input.Account == portfolio.All {
		combinedPortfolio := map[string]any{}

		for _, a := range []portfolio.Account{portfolio.Trading212Invest, portfolio.Trading212ISA} {
			out, err := portfolio.Get(ctx, a)

			if err != nil {
				combinedPortfolio[string(a)] = err.Error()
			} else {
				combinedPortfolio[string(a)] = out
			}
		}

		resp = combinedPortfolio
	} else {
		portfolio, err := portfolio.Get(ctx, input.Account)

		if err != nil {
			return nil, nil, err
		}

		resp = portfolio
	}

	respJson, err := json.Marshal(resp)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal response: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(respJson)},
		},
	}, nil, nil
}

func GetPortfolioDefinition() mcp.Tool {
	inputSchema, err := jsonschema.For[GetPortfolioInput](nil)
	if err != nil {
		log.Fatal(err)
	}
	inputSchema.Properties["account"].Description = "Which provider's portfolio to fetch from."

	accounts := []any{}

	for _, a := range portfolio.AccountsList() {
		accounts = append(accounts, any(a))
	}

	inputSchema.Properties["account"].Enum = accounts

	return mcp.Tool{
		Name:        "get-portfolio",
		Description: "Get portfolio for specified or all linked accounts.",
		InputSchema: inputSchema,
	}
}
