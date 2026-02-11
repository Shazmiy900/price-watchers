package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type DataAPIClient struct {
	baseURL    string
	httpClient *http.Client
	cache      *Cache
}

func NewDataAPIClient(baseURL string, httpClient *http.Client, cacheTTL time.Duration) *DataAPIClient {
	client := &DataAPIClient{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		httpClient: httpClient,
	}
	client.cache = NewCache(cacheTTL, client.fetch)
	return client
}

func (c *DataAPIClient) fetch(ctx context.Context, key string) (interface{}, error) {
	url := c.baseURL + "/" + key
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
		return nil, fmt.Errorf("data api %s: status %d", key, resp.StatusCode)
	}

	switch key {
	case "countries":
		var v []string
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	case "services":
		var v []string
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	case "country-map":
		var v map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	case "our-operators":
		var v []string
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			return nil, err
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unknown data api key: %s", key)
	}
}

func (c *DataAPIClient) GetCountries(ctx context.Context) ([]string, error) {
	v, err := c.cache.Get(ctx, "countries")
	if err != nil {
		return nil, err
	}
	return v.([]string), nil
}

func (c *DataAPIClient) GetServices(ctx context.Context) ([]string, error) {
	v, err := c.cache.Get(ctx, "services")
	if err != nil {
		return nil, err
	}
	return v.([]string), nil
}

func (c *DataAPIClient) GetCountryMap(ctx context.Context) (map[string]string, error) {
	v, err := c.cache.Get(ctx, "country-map")
	if err != nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

func (c *DataAPIClient) GetOurOperators(ctx context.Context) ([]string, error) {
	v, err := c.cache.Get(ctx, "our-operators")
	if err != nil {
		return nil, err
	}
	return v.([]string), nil
}
