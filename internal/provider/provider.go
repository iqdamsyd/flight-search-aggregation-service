package provider

import (
	"context"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"golang.org/x/time/rate"
)

type FlightProvider interface {
	Fetch(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Flight, error)
	GetName() string
}

type FlightProviderConfig struct {
	SearchAPIURL string
	Timeout      time.Duration
	MaxRetries   int
	RateLimitRPS int
	Limiter      *rate.Limiter
}

type FlightProviderFactory struct {
	providers map[string]FlightProvider
}

func NewFlightProviderFactory() *FlightProviderFactory {
	return &FlightProviderFactory{
		providers: make(map[string]FlightProvider),
	}
}

func (f *FlightProviderFactory) AddProvider(name string, provider FlightProvider) {
	f.providers[name] = provider
}

func (f *FlightProviderFactory) GetAllProviders() []FlightProvider {
	all := make([]FlightProvider, 0, len(f.providers))
	for _, p := range f.providers {
		all = append(all, p)
	}
	return all
}
