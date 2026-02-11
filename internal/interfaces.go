package internal

import "context"

type ShopInterface interface {
	GetOurPrices(ctx context.Context, country, service string) ([]PriceInfo, error)
	GetCompetitorPrices(ctx context.Context, country, service string) ([]PriceInfo, error)
	GetAllPrices(ctx context.Context) ([]PriceInfo, error)
}

type MatrixAPIInterface interface {
	GetProduct(ctx context.Context, serviceName string) (map[string]interface{}, error)
	GetPricingItem(ctx context.Context, country, service string) (float64, error)
	GetServiceValue(ctx context.Context, serviceName string) (float64, error)
}

type DataAPIInterface interface {
	GetCountries(ctx context.Context) ([]string, error)
	GetServices(ctx context.Context) ([]string, error)
	GetCountryMap(ctx context.Context) (map[string]string, error)
	GetOurOperators(ctx context.Context) ([]string, error)
}
