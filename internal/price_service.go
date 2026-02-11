package internal

import (
	"context"
	"log/slog"
)

type PriceService struct {
	shop       ShopInterface
	matrix     MatrixAPIInterface
	dataAPI    DataAPIInterface
	config     *Config
}

func NewPriceService(shop ShopInterface, matrix MatrixAPIInterface, dataAPI DataAPIInterface, config *Config) *PriceService {
	return &PriceService{
		shop:    shop,
		matrix:  matrix,
		dataAPI: dataAPI,
		config:  config,
	}
}

func (ps *PriceService) GetAvailableCountries(ctx context.Context) ([]string, error) {
	return ps.dataAPI.GetCountries(ctx)
}

func (ps *PriceService) GetAvailableServices(ctx context.Context) ([]string, error) {
	return ps.dataAPI.GetServices(ctx)
}

func (ps *PriceService) GetCountryMap(ctx context.Context) (map[string]string, error) {
	return ps.dataAPI.GetCountryMap(ctx)
}

func (ps *PriceService) GetOurOperators(ctx context.Context) ([]string, error) {
	if len(ps.config.Shop.OurOperators) > 0 {
		return ps.config.Shop.OurOperators, nil
	}
	return ps.dataAPI.GetOurOperators(ctx)
}

func (ps *PriceService) Analyze(ctx context.Context, country, service string) (*AnalysisResult, error) {
	matrixMin, err := ps.matrix.GetPricingItem(ctx, country, service)
	if err != nil {
		slog.Error("matrix pricing", "err", err, "country", country, "service", service)
		return nil, err
	}

	serviceVal, err := ps.matrix.GetServiceValue(ctx, service)
	if err != nil {
		slog.Error("matrix service value", "err", err, "service", service)
		serviceVal = 0
	}

	ourPrices, err := ps.shop.GetOurPrices(ctx, country, service)
	if err != nil {
		slog.Error("shop our prices", "err", err)
		ourPrices = nil
	}

	competitorPrices, err := ps.shop.GetCompetitorPrices(ctx, country, service)
	if err != nil {
		slog.Error("shop competitor prices", "err", err)
		competitorPrices = nil
	}

	operators, _ := ps.GetOurOperators(ctx)
	ourSet := make(map[string]bool)
	for _, o := range operators {
		ourSet[o] = true
	}

	var ourPrice *float64
	for _, p := range ourPrices {
		if ourSet[p.Operator] {
			ourPrice = &p.Price
			break
		}
	}

	rec := buildRecommendation(matrixMin, ourPrice, competitorPrices)
	return &AnalysisResult{
		Country:           country,
		Service:           service,
		MatrixMinPrice:    matrixMin,
		MatrixServiceVal:  serviceVal,
		OurPrice:          ourPrice,
		CompetitorPrices:  competitorPrices,
		Recommendation:    rec,
		Details: map[string]float64{
			"matrix_min": matrixMin,
			"service_val": serviceVal,
		},
	}, nil
}

func buildRecommendation(matrixMin float64, ourPrice *float64, competitors []PriceInfo) string {
	if matrixMin <= 0 {
		return "no_matrix_data"
	}

	var our float64
	if ourPrice != nil {
		our = *ourPrice
	} else {
		return "set_price"
	}

	if our <= 0 {
		return "set_price"
	}

	minCompetitor := 0.0
	for _, p := range competitors {
		if p.Price > 0 && (minCompetitor == 0 || p.Price < minCompetitor) {
			minCompetitor = p.Price
		}
	}

	if our < matrixMin {
		return "below_matrix"
	}
	if our > matrixMin*1.5 {
		return "above_matrix"
	}
	if minCompetitor > 0 && our > minCompetitor*1.2 {
		return "above_competitors"
	}
	return "ok"
}
