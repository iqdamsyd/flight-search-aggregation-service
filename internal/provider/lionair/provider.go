package lionair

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
	ProviderName = "Lion Air"
	ProviderCode = "JT"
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

	// Simulate latency (100-200s)
	delay := time.Duration(100+rand.Intn(101)) * time.Millisecond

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

	results := p.transformToDTO(response.Data.AvailableFlights)

	return providerutils.FilterFlights(results, criteria), nil
}

func (p *Provider) GetName() string {
	return p.Name
}

func (p *Provider) transformToDTO(flights []Flight) []domain.Flight {
	results := make([]domain.Flight, len(flights))

	for i, flight := range flights {
		departureDatetime := p.parseTimeWithLocation(flight.Schedule.Departure, flight.Schedule.DepartureTimezone)
		arrivalDatetime := p.parseTimeWithLocation(flight.Schedule.Arrival, flight.Schedule.ArrivalTimezone)

		results[i] = domain.Flight{
			ID:       p.generateID(flight.ID, p.Name),
			Provider: p.Name,
			Airline: domain.Airline{
				Name: ProviderName,
				Code: ProviderCode,
			},
			FlightNumber: flight.ID,
			Departure: domain.Departure{
				Airport:   flight.Route.From.Code,
				City:      flight.Route.From.City,
				Datetime:  departureDatetime.Format(time.RFC3339),
				Timestamp: departureDatetime.Unix(),
			},
			Arrival: domain.Arrival{
				Airport:   flight.Route.To.Code,
				City:      flight.Route.To.City,
				Datetime:  arrivalDatetime.Format(time.RFC3339),
				Timestamp: arrivalDatetime.Unix(),
			},
			Duration: domain.Duration{
				TotalMinutes: flight.FlightTime,
				Formatted:    utils.ConvertMinutesToDuration(flight.FlightTime),
			},
			Stops: flight.StopCount,
			Price: domain.Price{
				Amount:   float64(flight.Pricing.Total),
				Currency: flight.Pricing.Currency,
			},
			AvailableSeats: flight.SeatsLeft,
			CabinClass:     flight.Pricing.FareType,
			Aircraft:       &flight.PlaneType,
			Amenities:      p.getAmenities(flight.Services),
			Baggage: domain.Baggage{
				CarryOn: flight.Services.BaggageAllowance.Cabin,
				Checked: flight.Services.BaggageAllowance.Hold,
			},
		}
	}

	return results
}

func (p *Provider) generateID(code, name string) string {
	return fmt.Sprintf("%s_%s", code, name)
}

func (p *Provider) parseTimeWithLocation(timeStr, locationStr string) time.Time {
	loc, err := time.LoadLocation(locationStr)
	if err != nil {
		loc = time.UTC
	}
	t, _ := time.ParseInLocation("2006-01-02T15:04:05", timeStr, loc)
	return t
}

func (p *Provider) getAmenities(services Services) []string {
	amenities := []string{}

	if services.WifiAvailable {
		amenities = append(amenities, "wifi")
	}
	if services.MealsIncluded {
		amenities = append(amenities, "meals")
	}

	return amenities
}
