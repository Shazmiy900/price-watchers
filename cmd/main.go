package main

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cloudvno/price-monitor/internal"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	dataAPIURL := os.Getenv("DATA_API_URL")
	matrixBaseURL := os.Getenv("MATRIX_API_BASE_URL")
	matrixProducts := os.Getenv("MATRIX_PRODUCTS_ENDPOINT")
	matrixPricing := os.Getenv("MATRIX_PRICING_ENDPOINT")
	currencyAPIURL := os.Getenv("CURRENCY_API_URL")
	currencyAPIKey := os.Getenv("CURRENCY_API_KEY")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if dataAPIURL == "" || matrixBaseURL == "" {
		slog.Error("DATA_API_URL and MATRIX_API_BASE_URL are required")
		os.Exit(1)
	}

	if matrixProducts == "" {
		matrixProducts = "/v1/int-products"
	}
	if matrixPricing == "" {
		matrixPricing = "/v1/pricing"
	}

	cfg, err := internal.LoadConfigFromEnv()
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}

	cacheTTL := time.Duration(cfg.Automation.CacheTTLHours) * time.Hour
	if cacheTTL < time.Hour {
		cacheTTL = time.Hour
	}
	if cacheTTL > 24*time.Hour {
		cacheTTL = 24 * time.Hour
	}

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
		},
	}

	dataAPI := internal.NewDataAPIClient(dataAPIURL, httpClient, cacheTTL)
	matrix := internal.NewMatrixAPIClient(matrixBaseURL, matrixProducts, matrixPricing, httpClient)
	shop := internal.NewShop(cfg, httpClient)
	currency := internal.NewCurrencyClient(currencyAPIURL, currencyAPIKey, httpClient)

	priceService := internal.NewPriceService(shop, matrix, dataAPI, cfg)
	automation := internal.NewEnhancedAutomationService(priceService, cfg)
	automation.Start()
	defer automation.Stop()

	templateDir := filepath.Join("web", "templates")
	if _, err := os.Stat(templateDir); os.IsNotExist(err) {
		templateDir = "."
	}

	server := internal.NewServer(priceService, currency, templateDir)
	addr := ":" + port
	slog.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, server.Handler()); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}
