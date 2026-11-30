package request

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type BasicAuth struct {
	Username string
	Password string
}

type Config struct {
	URL       string
	Headers   http.Header
	BasicAuth *BasicAuth
}

func Send[T any](ctx context.Context, cfg Config) (T, error) {
	var out T

	client := &http.Client{Timeout: time.Second * 5}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.URL, nil)

	if err != nil {
		return out, err
	}

	if cfg.BasicAuth != nil {
		req.SetBasicAuth(cfg.BasicAuth.Username, cfg.BasicAuth.Password)
	}

	for h, hv := range cfg.Headers {
		req.Header.Set(h, hv[0])
	}

	resp, err := client.Do(req)

	if err != nil {
		return out, fmt.Errorf("request %s failed with error: %w", cfg.URL, err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("unexpected status received: expected %d got %d", http.StatusOK, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return out, fmt.Errorf("failed to read response body: %w", err)
	}
	
	err = json.Unmarshal(body, &out)

	if err != nil {
		return out, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return out, nil
}
