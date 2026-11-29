package portfolio

import (
	"context"
	"fmt"
	"portfolio-mcp/internal/credentials"
	"portfolio-mcp/internal/trading212"
	"strings"
)

type Account string

const (
	Trading212Invest Account = "t212-invest"
	Trading212ISA    Account = "t212-isa"
	All              Account = "all"
)

func AccountsList() []string {
	return []string{string(Trading212Invest), string(Trading212ISA), string(All)}
}

func Get(ctx context.Context, account Account) (any, error) {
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
