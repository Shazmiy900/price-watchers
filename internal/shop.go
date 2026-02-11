package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Shop struct {
	config     *Config
	httpClient *http.Client
}

func NewShop(config *Config, httpClient *http.Client) *Shop {
	return &Shop{
		config:     config,
		httpClient: httpClient,
	}
}

func (s *Shop) GetOurPrices(ctx context.Context, country, service string) ([]PriceInfo, error) {
	ep := s.config.Shop.Endpoints.OurPrices
	if ep == "" {
		ep = "/our-prices"
	}
	url := strings.TrimSuffix(s.config.Shop.BaseURL, "/") + ep + "?country=" + country + "&service=" + service
	return s.fetchPrices(ctx, url, country, service)
}

func (s *Shop) GetCompetitorPrices(ctx context.Context, country, service string) ([]PriceInfo, error) {
	ep := s.config.Shop.Endpoints.CompetitorPrices
	if ep == "" {
		ep = "/competitor-prices"
	}
	url := strings.TrimSuffix(s.config.Shop.BaseURL, "/") + ep + "?country=" + country + "&service=" + service
	return s.fetchPrices(ctx, url, country, service)
}

func (s *Shop) GetAllPrices(ctx context.Context) ([]PriceInfo, error) {
	ep := s.config.Shop.Endpoints.AllPrices
	if ep == "" {
		ep = "/all-prices"
	}
	url := strings.TrimSuffix(s.config.Shop.BaseURL, "/") + ep
	return s.fetchPrices(ctx, url, "", "")
}

func (s *Shop) fetchPrices(ctx context.Context, url, country, service string) ([]PriceInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("shop api: status %d", resp.StatusCode)
	}

	var raw []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	var result []PriceInfo
	for _, item := range raw {
		pi := PriceInfo{}
		if c, ok := item["country"].(string); ok {
			pi.Country = c
		}
		if s, ok := item["service"].(string); ok {
			pi.Service = s
		}
		if o, ok := item["operator"].(string); ok {
			pi.Operator = o
		}
		if p, ok := item["price"].(float64); ok {
			pi.Price = p
		}
		if country != "" && pi.Country != country {
			continue
		}
		if service != "" && pi.Service != service {
			continue
		}
		result = append(result, pi)
	}
	return result, nil
}
