package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type MatrixAPIClient struct {
	baseURL        string
	productsPath   string
	pricingPath    string
	httpClient     *http.Client
}

func NewMatrixAPIClient(baseURL, productsPath, pricingPath string, httpClient *http.Client) *MatrixAPIClient {
	return &MatrixAPIClient{
		baseURL:      strings.TrimSuffix(baseURL, "/"),
		productsPath: strings.TrimPrefix(productsPath, "/"),
		pricingPath:  strings.TrimPrefix(pricingPath, "/"),
		httpClient:   httpClient,
	}
}

func (c *MatrixAPIClient) GetProduct(ctx context.Context, serviceName string) (map[string]interface{}, error) {
	url := c.baseURL + "/" + c.productsPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("matrix products: status %d", resp.StatusCode)
	}

	var raw []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	for _, p := range raw {
		name, _ := p["name"].(string)
		if name == serviceName {
			return p, nil
		}
	}
	return nil, nil
}

func (c *MatrixAPIClient) GetPricingItem(ctx context.Context, country, service string) (float64, error) {
	url := c.baseURL + "/" + c.pricingPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("matrix pricing: status %d", resp.StatusCode)
	}

	var raw []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return 0, err
	}

	var minPrice float64
	found := false
	for _, item := range raw {
		c, _ := item["country"].(string)
		s, _ := item["service"].(string)
		if c == country && s == service {
			if p, ok := item["price"].(float64); ok {
				if !found || p < minPrice {
					minPrice = p
					found = true
				}
			}
		}
	}
	if !found {
		return 0, nil
	}
	return minPrice, nil
}

func (c *MatrixAPIClient) GetServiceValue(ctx context.Context, serviceName string) (float64, error) {
	p, err := c.GetProduct(ctx, serviceName)
	if err != nil || p == nil {
		return 0, err
	}
	if v, ok := p["value"].(float64); ok {
		return v, nil
	}
	return 0, nil
}
