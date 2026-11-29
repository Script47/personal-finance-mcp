package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"portfolio-mcp/internal/credentials"
	"portfolio-mcp/internal/trading212"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Account string

type GetPortfolioInput struct {
	Account Account `json:"account" jsonschema:"required"`
}

const (
	Trading212Invest Account = "t212-invest"
	Trading212ISA    Account = "t212-isa"
	All              Account = "all"
)

func AccountsList() []string {
	return []string{string(Trading212Invest), string(Trading212ISA), string(All)}
}

type Portfolio struct {
}

func (p Portfolio) Definition() (*mcp.Tool, error) {
	inputSchema, err := jsonschema.For[GetPortfolioInput](nil)
	if err != nil {
		return &mcp.Tool{}, err
	}
	inputSchema.Properties["account"].Description = "Which account's portfolio to fetch from."

	accounts := []any{}

	for _, a := range AccountsList() {
		accounts = append(accounts, any(a))
	}

	inputSchema.Properties["account"].Enum = accounts

	return &mcp.Tool{
		Name:        "get-portfolio",
		Description: "Get the portfolio for specified or all linked accounts.",
		InputSchema: inputSchema,
	}, nil
}

func (p Portfolio) Register(server *mcp.Server) error {
	def, err := p.Definition()

	if err != nil {
		return err
	}

	mcp.AddTool(server, def, func(ctx context.Context, req *mcp.CallToolRequest, input GetPortfolioInput) (*mcp.CallToolResult, any, error) {
		var resp any

		if input.Account == All {
			combinedPortfolio := map[string]any{}

			for _, a := range []Account{Trading212Invest, Trading212ISA} {
				out, err := getPortfolio(ctx, a)

				if err != nil {
					combinedPortfolio[string(a)] = err.Error()
				} else {
					combinedPortfolio[string(a)] = out
				}
			}

			resp = combinedPortfolio
		} else {
			portfolioResp, err := getPortfolio(ctx, input.Account)

			if err != nil {
				return nil, nil, err
			}

			resp = portfolioResp
		}

		jsonResp, err := json.Marshal(resp)

		if err != nil {
			return nil, nil, fmt.Errorf("failed to marshal response: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(jsonResp)},
			},
		}, nil, nil
	})

	return nil
}

func getPortfolio(ctx context.Context, account Account) (any, error) {
	switch account {
	case Trading212Invest, Trading212ISA:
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

		return trading212.Portfolio{
			AccountSummary: accountSummaryResp,
			Positions:      positionsResp,
		}, nil

	default:
		return nil, fmt.Errorf(
			"unsupported account type: %s. expected one of %s",
			account,
			strings.Join(AccountsList(), ","),
		)
	}
}
