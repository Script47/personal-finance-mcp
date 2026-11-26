package main

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Account string

func (a Account) String() string {
	return string(a)
}

const (
	AccountTrading212Invest Account = "t212-invest"
	AccountTrading212ISA    Account = "t212-isa"
	AccountBinance          Account = "binance"
)

var (
	accounts = []string{string(AccountTrading212Invest), string(AccountTrading212ISA), string(AccountBinance)}
)

type PortfolioInput struct {
	Account Account `json:"account" jsonschema:"required"`
}

func getPortfolio(ctx context.Context, req *mcp.CallToolRequest, input PortfolioInput) (*mcp.CallToolResult, any, error) {
	switch input.Account {
	case "t212-invest":
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello World!"},
			},
		}, nil, nil

	case "t212-isa":
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello World!"},
			},
		}, nil, nil

	case "binance":
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello World!"},
			},
		}, nil, nil

	default:
		return nil, nil, fmt.Errorf(
			"unsupported account type: %s. expected one of %s",
			input.Account,
			strings.Join(accounts, ","),
		)
	}
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "portfolio",
		Version: "1.0.0",
	}, nil)

	getPortfolioSchema := &jsonschema.ForOptions{
		TypeSchemas: map[reflect.Type]*jsonschema.Schema{
			reflect.TypeFor[Account](): {
				Type: "string",
				Enum: []any{AccountTrading212Invest, AccountTrading212ISA, AccountBinance},
			},
		},
	}

	inputSchema, err := jsonschema.For[PortfolioInput](getPortfolioSchema)
	if err != nil {
		log.Fatal(err)
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get-portfolio",
		Description: "Get portfolio for specified or all linked accounts.",
		InputSchema: inputSchema,
	}, getPortfolio)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
