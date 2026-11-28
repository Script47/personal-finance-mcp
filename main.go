package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"portfolio-mcp/internal/credentials"
	"portfolio-mcp/internal/trading212"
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
	AccountAll              Account = "all"
)

var (
	accounts = []string{string(AccountTrading212Invest), string(AccountTrading212ISA), string(AccountAll)}
)

type PortfolioInput struct {
	Account Account `json:"account" jsonschema:"required"`
}

type AccountSummaryResponse struct {
}

func getPortfolio(ctx context.Context, account Account) (any, error) {
	switch account {
	case AccountTrading212Invest, AccountTrading212ISA:
		creds, err := credentials.Get(string(account))

		if err != nil {
			return nil, err
		}

		accountSummaryResp, err := trading212.Request[trading212.AccountSummaryResponse](ctx, trading212.AccountSummaryRequest, trading212.Auth{
			APIKey:    creds.Username,
			SecretKey: creds.Password,
		})

		if err != nil {
			return nil, fmt.Errorf(
				"failed to fetch account summary: %w",
				err,
			)
		}

		//time.Sleep(time.Second * 2)

		positionsResp, err := trading212.Request[[]trading212.PositionsResponse](ctx, trading212.PositionsRequest, trading212.Auth{
			APIKey:    creds.Username,
			SecretKey: creds.Password,
		})

		if err != nil {
			return nil, fmt.Errorf(
				"failed to fetch positions: %w",
				err,
			)
		}

		return struct trading212.Portfolio{
			AccountSummary: accountSummaryResp,
			Positions:      positionsResp,
		}, nil

	default:
		return "", fmt.Errorf(
			"unsupported account type: %s. expected one of %s",
			account,
			strings.Join(accounts, ","),
		)
	}
}

func getPortfolioTool(ctx context.Context, req *mcp.CallToolRequest, input PortfolioInput) (*mcp.CallToolResult, any, error) {
	var resp any

	if input.Account == AccountAll {
		combinedPortfolio := map[string]any{}

		for _, a := range []Account{AccountTrading212Invest, AccountTrading212ISA} {
			out, err := getPortfolio(ctx, a)

			if err != nil {
				combinedPortfolio[string(a)] = err.Error()
			} else {
				combinedPortfolio[string(a)] = out
			}
		}

		resp = combinedPortfolio
	} else {
		portfolio, err := getPortfolio(ctx, input.Account)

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

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "portfolio",
		Version: "1.0.0",
	}, nil)

	inputSchema, err := jsonschema.For[PortfolioInput](nil)
	if err != nil {
		log.Fatal(err)
	}
	inputSchema.Properties["account"].Description = "Which provider's portfolio to fetch from."
	inputSchema.Properties["account"].Enum = []any{AccountTrading212Invest, AccountTrading212ISA, AccountAll}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get-portfolio",
		Description: "Get portfolio for specified or all linked accounts.",
		InputSchema: inputSchema,
	}, getPortfolioTool)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
