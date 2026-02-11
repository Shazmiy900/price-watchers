package internal

type PriceInfo struct {
	Operator string  `json:"operator"`
	Price   float64 `json:"price"`
	Country string  `json:"country"`
	Service string  `json:"service"`
}

type AnalysisRequest struct {
	Country string `json:"country"`
	Service string `json:"service"`
}

type AnalysisResult struct {
	Country           string             `json:"country"`
	Service           string             `json:"service"`
	MatrixMinPrice    float64            `json:"matrix_min_price"`
	MatrixServiceVal float64            `json:"matrix_service_value"`
	OurPrice         *float64           `json:"our_price,omitempty"`
	CompetitorPrices []PriceInfo        `json:"competitor_prices"`
	Recommendation   string             `json:"recommendation"`
	Details          map[string]float64 `json:"details,omitempty"`
}

type CurrencyStatus struct {
	Source   string  `json:"source"`
	Rate     float64 `json:"rate"`
	Valid    bool    `json:"valid"`
	ErrorMsg string  `json:"error_msg,omitempty"`
}

type ShopAccount struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type ShopEndpoints struct {
	OurPrices      string `json:"our_prices,omitempty"`
	CompetitorPrices string `json:"competitor_prices,omitempty"`
	AllPrices      string `json:"all_prices,omitempty"`
}
