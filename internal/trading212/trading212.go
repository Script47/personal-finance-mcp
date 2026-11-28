package trading212

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

const BaseURL = "https://live.trading212.com/api/v0"

const AccountSummaryEndpoint = "/equity/account/summary"
const PositionsEndpoint = "/equity/positions"

type AccountSummaryResponse struct {
	Cash struct {
		AvailableToTrade  float64 `json:"availableToTrade"`
		InPies            float64 `json:"inPies"`
		ReservedForOrders float64 `json:"reservedForOrders"`
	} `json:"cash"`
	Investments struct {
		CurrentValue         float64 `json:"currentValue"`
		RealizedProfitLoss   float64 `json:"realizedProfitLoss"`
		UnrealizedProfitLoss float64 `json:"unrealizedProfitLoss"`
		TotalCost            float64 `json:"totalCost"`
	} `json:"investments"`
	TotalValue float64 `json:"totalValue"`
	Currency   string  `json:"currency"`
}

type PositionsResponse struct {
	Instrument struct {
		Name   string `json:"name"`
		Ticker string `json:"ticker"`
		ISIN   string `json:"isin"`
	} `json:"instrument"`
	Quantity         float64 `json:"quantity"`
	CurrentPrice     float64 `json:"currentPrice"`
	AveragePricePaid float64 `json:"averagePricePaid"`
	WalletImpact     struct {
		CurrentValue         float64 `json:"currentValue"`
		TotalCost            float64 `json:"totalCost"`
		UnrealizedProfitLoss float64 `json:"unrealizedProfitLoss"`
		FXImpact             float64 `json:"fxImpact"`
		Currency             string  `json:"currency"`
	} `json:"walletImpact"`
	CreatedAt string `json:"createdAt"`
}

type Portfolio struct {
	AccountSummary AccountSummaryResponse `json:"accountSummary"`
	Positions      []PositionsResponse    `json:"positions"`
}

type Auth struct {
	APIKey    string
	SecretKey string
}

type ProviderRequest struct {
	Url     string
	Headers http.Header
}

var (
	AccountSummaryRequest = ProviderRequest{
		Url: BaseURL + AccountSummaryEndpoint,
	}

	PositionsRequest = ProviderRequest{
		Url: BaseURL + PositionsEndpoint,
	}
)

func Request[T any](ctx context.Context, request ProviderRequest, auth Auth) (*T, error) {
	client := &http.Client{Timeout: time.Second * 5}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, request.Url, nil)
	req.SetBasicAuth(auth.APIKey, auth.SecretKey)

	for h, hv := range request.Headers {
		req.Header.Set(h, hv[0])
	}

	resp, err := client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("request %s failed with error: %w", request.Url, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status received: expected %d got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("failed to read response body: %v", err)
	}

	log.Println(string(body))

	var out T

	err = json.Unmarshal(body, &out)

	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &out, nil
}
