package garuda

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/providerutils"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/utils"
	"golang.org/x/time/rate"
)

const (
	ProviderName = "Garuda Indonesia"
	ProviderCode = "GA"
)

type Provider struct {
	Name         string
	SearchAPIURL string
	Timeout      time.Duration
	MaxRetries   int
	RateLimitRPS int
	Limiter      *rate.Limiter
}

func NewProvider(config provider.FlightProviderConfig) *Provider {
	return &Provider{
		Name:         ProviderName,
		SearchAPIURL: config.SearchAPIURL,
		Timeout:      config.Timeout,
		MaxRetries:   config.MaxRetries,
		RateLimitRPS: config.RateLimitRPS,
		Limiter:      config.Limiter,
	}
}

func (p *Provider) Fetch(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Flight, error) {
	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()

	// Wait for Rate Limit permission
	// Limiter.Wait will block until a token is available or the context is cancelled
	if err := p.Limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit error: %w", err)
	}

	// Simulate latency (50-150ms)
	delay := time.Duration(50+rand.Intn(101)) * time.Millisecond

	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	flightData, err := os.ReadFile(p.SearchAPIURL)
	if err != nil {
		return nil, fmt.Errorf("failed to read mock file: %w", err)
	}

	var response SearchFlightResponse
	if err := json.Unmarshal(flightData, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshall mock file: %w", err)
	}

	results := p.maptoDomain(response.Flights)

	return providerutils.FilterFlights(results, criteria), nil
}

func (p *Provider) GetName() string {
	return p.Name
}

func (p *Provider) maptoDomain(flights []Flight) []domain.Flight {
	results := make([]domain.Flight, len(flights))

	for i, flight := range flights {

		results[i] = domain.Flight{
			ID:       p.generateID(flight.FlightID, p.Name),
			Provider: p.Name,
			Airline: domain.Airline{
				Name: ProviderName,
				Code: ProviderCode,
			},
			FlightNumber: flight.FlightID,
			Departure: domain.Departure{
				Airport:   flight.Departure.Airport,
				City:      flight.Departure.City,
				Datetime:  flight.Departure.Time.Format(time.RFC3339),
				Timestamp: flight.Departure.Time.Unix(),
			},
			Arrival: domain.Arrival{
				Airport:   flight.Arrival.Airport,
				City:      flight.Arrival.City,
				Datetime:  flight.Departure.Time.Format(time.RFC3339),
				Timestamp: flight.Departure.Time.Unix(),
			},
			Duration: domain.Duration{
				TotalMinutes: flight.DurationMinutes,
				Formatted:    utils.ConvertMinutesToDuration(flight.DurationMinutes),
			},
			Stops: flight.Stops,
			Price: domain.Price{
				Amount:   float64(flight.Price.Amount),
				Currency: flight.Price.Currency,
			},
			AvailableSeats: flight.AvailableSeats,
			CabinClass:     flight.FareClass,
			Aircraft:       &flight.Aircraft,
			Amenities:      flight.Amenities,
			Baggage:        p.parseBaggage(flight.Baggage),
		}
	}

	return results
}

func (p *Provider) generateID(code, name string) string {
	return fmt.Sprintf("%s_%s", code, name)
}

func (p *Provider) parseBaggage(baggage Baggage) domain.Baggage {
	return domain.Baggage{
		CarryOn: fmt.Sprintf("%dkg", baggage.CarryOn*7),
		Checked: fmt.Sprintf("%dkg", baggage.Checked*15),
	}
}
