package trading212

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const BaseURL = "https://live.trading212.com/api/v0"

const AccountSummaryEndpoint = "/equity/account/summary"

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
)

func Request[T any](ctx context.Context, request ProviderRequest, auth Auth) (T, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, request.Url, nil)
	req.SetBasicAuth(auth.APIKey, auth.SecretKey)

	for h, hv := range request.Headers {
		req.Header.Set(h, hv[0])
	}

	resp, err := client.Do(req)

	log.Println(resp.StatusCode)

	if err != nil {

	}

	if resp.StatusCode != 200 {

	}

	defer resp.Body.Close()

	var out T

	err = json.NewDecoder(resp.Body).Decode(&out)

	if err != nil {

	}

	return out, nil
}
