package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type CurrencyClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewCurrencyClient(baseURL, apiKey string, httpClient *http.Client) *CurrencyClient {
	return &CurrencyClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: httpClient,
	}
}

func (c *CurrencyClient) GetStatus(ctx context.Context) (*CurrencyStatus, error) {
	url := c.baseURL
	if c.apiKey != "" {
		url = url + "?apikey=" + c.apiKey
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return &CurrencyStatus{Source: "currency", Valid: false, ErrorMsg: err.Error()}, nil
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &CurrencyStatus{Source: "currency", Valid: false, ErrorMsg: err.Error()}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &CurrencyStatus{Source: "currency", Valid: false, ErrorMsg: fmt.Sprintf("status %d", resp.StatusCode)}, nil
	}

	var raw map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return &CurrencyStatus{Source: "currency", Valid: false, ErrorMsg: err.Error()}, nil
	}

	rate := 0.0
	if v, ok := raw["rate"].(float64); ok {
		rate = v
	} else if v, ok := raw["results"].(map[string]interface{}); ok {
		if r, ok := v["rate"].(float64); ok {
			rate = r
		}
	}

	return &CurrencyStatus{
		Source: "currency",
		Rate:   rate,
		Valid:  rate > 0,
	}, nil
}
