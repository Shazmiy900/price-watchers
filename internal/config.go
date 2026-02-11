package internal

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Shop       ShopConfig
	Automation AutomationConfig
}

type ShopConfig struct {
	Accounts     []ShopAccount
	BaseURL      string
	Endpoints    ShopEndpoints
	OurOperators []string
}

type AutomationConfig struct {
	IntervalMinutes int
	Countries       []string
	Services        []string
	CacheTTLHours   int
}

func LoadConfigFromEnv() (*Config, error) {
	cfg := &Config{}

	cfg.Shop.BaseURL = os.Getenv("SHOP_BASE_URL")
	cfg.Shop.Endpoints.OurPrices = getEnvOrDefault("SHOP_ENDPOINTS_OUR_PRICES", "/our-prices")
	cfg.Shop.Endpoints.CompetitorPrices = getEnvOrDefault("SHOP_ENDPOINTS_COMPETITOR_PRICES", "/competitor-prices")
	cfg.Shop.Endpoints.AllPrices = getEnvOrDefault("SHOP_ENDPOINTS_ALL_PRICES", "/all-prices")

	if v := os.Getenv("SHOP_ACCOUNTS"); v != "" {
		_ = json.Unmarshal([]byte(v), &cfg.Shop.Accounts)
	}

	if v := os.Getenv("SHOP_OUR_OPERATORS"); v != "" {
		cfg.Shop.OurOperators = splitTrim(v)
	}

	cfg.Automation.IntervalMinutes = getEnvInt("AUTOMATION_INTERVAL_MINUTES", 60)
	cfg.Automation.CacheTTLHours = getEnvInt("AUTOMATION_CACHE_TTL_HOURS", 1)

	if v := os.Getenv("AUTOMATION_COUNTRIES"); v != "" {
		cfg.Automation.Countries = splitTrim(v)
	}
	if v := os.Getenv("AUTOMATION_SERVICES"); v != "" {
		cfg.Automation.Services = splitTrim(v)
	}

	return cfg, nil
}

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func splitTrim(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			result = append(result, t)
		}
	}
	return result
}
