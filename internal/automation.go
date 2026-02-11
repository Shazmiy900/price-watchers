package internal

import (
	"context"
	"log/slog"
	"time"
)

type EnhancedAutomationService struct {
	priceService *PriceService
	config       *Config
	interval     time.Duration
	stopCh       chan struct{}
}

func NewEnhancedAutomationService(priceService *PriceService, config *Config) *EnhancedAutomationService {
	interval := time.Duration(config.Automation.IntervalMinutes) * time.Minute
	if interval < time.Minute {
		interval = time.Minute
	}
	return &EnhancedAutomationService{
		priceService: priceService,
		config:       config,
		interval:     interval,
		stopCh:       make(chan struct{}),
	}
}

func (e *EnhancedAutomationService) Start() {
	go e.run()
}

func (e *EnhancedAutomationService) Stop() {
	close(e.stopCh)
}

func (e *EnhancedAutomationService) run() {
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	for {
		select {
		case <-e.stopCh:
			return
		case <-ticker.C:
			e.runAnalysis()
		}
	}
}

func (e *EnhancedAutomationService) runAnalysis() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	countries := e.config.Automation.Countries
	services := e.config.Automation.Services

	if len(countries) == 0 {
		var err error
		countries, err = e.priceService.GetAvailableCountries(ctx)
		if err != nil {
			slog.Error("automation: get countries", "err", err)
			return
		}
	}
	if len(services) == 0 {
		var err error
		services, err = e.priceService.GetAvailableServices(ctx)
		if err != nil {
			slog.Error("automation: get services", "err", err)
			return
		}
	}

	for _, country := range countries {
		for _, service := range services {
			_, err := e.priceService.Analyze(ctx, country, service)
			if err != nil {
				slog.Error("automation: analyze", "err", err, "country", country, "service", service)
			}
		}
	}
}
