package airasia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/providerutils"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/utils"
	"github.com/iqdamsyd/flight-search-aggregation-service/pkg/exception"
	"golang.org/x/time/rate"
)

const (
	ProviderName = "AirAsia"
	ProviderCode = "QZ"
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
	var (
		flights    []domain.Flight
		err        error
		maxRetries = p.MaxRetries
		baseDelay  = 200 * time.Millisecond
	)

	ctx, cancel := context.WithTimeout(ctx, p.Timeout)
	defer cancel()

	// Wait for Rate Limit permission
	// Limiter.Wait will block until a token is available or the context is cancelled
	if err := p.Limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit error: %w", err)
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// If this is a retry, wait with exponential backoff
		if attempt > 0 {
			// Calculate backoff: 200ms * 2^(attempt-1) -> 200ms, 400ms, 800ms
			backoff := baseDelay * time.Duration(1<<(attempt-1))

			// Add "jitter" (0-50ms) to prevent thundering herd
			jitter := time.Duration(rand.Intn(51)) * time.Millisecond

			select {
			case <-time.After(backoff + jitter):
				slog.InfoContext(ctx, "retrying provider call",
					"provider", "AirAsia",
					"attempt", attempt,
					"backoff", backoff+jitter)
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		// Execute the actual call
		flights, err = p.doFetch(ctx, criteria)

		// Success: return immediately
		if err == nil {
			return flights, nil
		}

		// Don't retry if the context was cancelled  or if the error is a client-side error (4xx)
		var appErr exception.ApplicationError
		if errors.As(err, &appErr) && appErr.StatusCode < 500 {
			return nil, err
		}

		slog.WarnContext(ctx, "provider call failed", "attempt", attempt, "error", err)
	}

	return nil, fmt.Errorf("AirAsia failed after %d retries: %w", maxRetries, err)
}

// doFetch encapsulates the simulation and data reading logic
func (p *Provider) doFetch(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Flight, error) {
	// Simulate latency (50-150ms)
	delay := time.Duration(50+rand.Intn(101)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	// Simulate 10% failure rate
	if rand.Float32() < 0.1 {
		return nil, exception.ApplicationError{
			Message:    "AirAsia API is temporarily unavailable",
			StatusCode: 503,
		}
	}

	// Read and Unmarshal mock data
	flightData, err := os.ReadFile(p.SearchAPIURL)
	if err != nil {
		return nil, fmt.Errorf("failed to read mock file: %w", err)
	}

	var response SearchFlightResponse
	if err := json.Unmarshal(flightData, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshall mock file: %w", err)
	}

	results := p.mapToDomain(response.Flights)

	return providerutils.FilterFlights(results, criteria), nil
}

func (p *Provider) GetName() string {
	return p.Name
}

func (p *Provider) mapToDomain(flights []Flight) []domain.Flight {
	results := make([]domain.Flight, len(flights))

	for i, flight := range flights {
		results[i] = domain.Flight{
			ID:       p.generateID(flight.FlightCode, p.Name),
			Provider: p.Name,
			Airline: domain.Airline{
				Name: ProviderName,
				Code: ProviderCode,
			},
			FlightNumber: flight.FlightCode,
			Departure: domain.Departure{
				Airport:   flight.FromAirport,
				City:      providerutils.MapAirportToCity[flight.FromAirport],
				Datetime:  flight.DepartTime.Format(time.RFC3339),
				Timestamp: flight.DepartTime.Unix(),
			},
			Arrival: domain.Arrival{
				Airport:   flight.ToAirport,
				City:      providerutils.MapAirportToCity[flight.ToAirport],
				Datetime:  flight.ArriveTime.Format(time.RFC3339),
				Timestamp: flight.ArriveTime.Unix(),
			},
			Duration: domain.Duration{
				TotalMinutes: int(flight.DurationHours * 60),
				Formatted:    utils.ConvertHoursToDuration(flight.DurationHours),
			},
			Stops: p.getStops(flight),
			Price: domain.Price{
				Amount:   float64(flight.PriceIDR),
				Currency: providerutils.CurrencyIDR,
			},
			AvailableSeats: flight.Seats,
			CabinClass:     flight.CabinClass,
			Aircraft:       nil,
			Amenities:      []string{},
			Baggage:        p.parseBaggage(flight.BaggageNote),
		}
	}

	return results
}

func (p *Provider) generateID(code, name string) string {
	return fmt.Sprintf("%s_%s", code, name)
}

func (p *Provider) getStops(flight Flight) int {
	if flight.DirectFlight {
		return 0
	}

	return len(flight.Stops)
}

func (p *Provider) parseBaggage(note string) domain.Baggage {
	baggage := domain.Baggage{}

	if strings.Contains(note, "Cabin baggage only") {
		baggage.CarryOn = "Cabin baggage only"
	}

	if strings.Contains(note, "checked bags additional fee") {
		baggage.Checked = "Additional fee"
	}

	return baggage
}
