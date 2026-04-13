package batikair

import (
	"context"
	"encoding/json"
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
	"golang.org/x/time/rate"
)

const (
	ProviderName = "Batik Air"
	ProviderCode = "ID"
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

	// Simulate latency (200-400ms)
	delay := time.Duration(200+rand.Intn(201)) * time.Millisecond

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

	results := p.mapToDomain(response.Results)

	return providerutils.FilterFlights(results, criteria), nil
}

func (p *Provider) GetName() string {
	return p.Name
}

func (p *Provider) mapToDomain(flights []Flight) []domain.Flight {
	results := make([]domain.Flight, len(flights))

	for i, flight := range flights {
		departureDatetime, err := p.parseTime(flight.DepartureDateTime)
		if err != nil {
			slog.Error("failed to parse departure date time", slog.Any("err", err))
			continue
		}

		arrivalDatetime, err := p.parseTime(flight.ArrivalDateTime)
		if err != nil {
			slog.Error("failed to parse departure date time", slog.Any("err", err))
			continue
		}

		actualDuration, formattedActualDuration := p.countActualDuration(flight.TravelTime, flight.Connections)

		results[i] = domain.Flight{
			ID:       p.generateID(flight.FlightNumber, p.Name),
			Provider: p.Name,
			Airline: domain.Airline{
				Name: ProviderName,
				Code: ProviderCode,
			},
			FlightNumber: flight.FlightNumber,
			Departure: domain.Departure{
				Airport:   flight.Origin,
				City:      providerutils.MapAirportToCity[flight.Origin],
				Datetime:  departureDatetime.Format(time.RFC3339),
				Timestamp: departureDatetime.Unix(),
			},
			Arrival: domain.Arrival{
				Airport:   flight.Destination,
				City:      providerutils.MapAirportToCity[flight.Destination],
				Datetime:  arrivalDatetime.Format(time.RFC3339),
				Timestamp: arrivalDatetime.Unix(),
			},
			Duration: domain.Duration{
				TotalMinutes: actualDuration,
				Formatted:    formattedActualDuration,
			},
			Stops: flight.NumberOfStops,
			Price: domain.Price{
				Amount:   float64(p.getTotalPrice(flight.Fare.BasePrice, flight.Fare.Taxes)),
				Currency: flight.Fare.CurrencyCode,
			},
			AvailableSeats: flight.SeatsAvailable,
			CabinClass:     p.getCabinClass(flight.Fare.Class),
			Aircraft:       &flight.AircraftModel,
			Amenities:      p.getAmenities(flight.OnboardServices),
			Baggage:        p.parseBaggage(flight.BaggageInfo),
		}
	}

	return results
}

func (p *Provider) generateID(code, name string) string {
	return fmt.Sprintf("%s_%s", code, name)
}

func (p *Provider) parseTime(timeStr string) (time.Time, error) {
	time, err := time.Parse("2006-01-02T15:04:05-0700", timeStr)
	if err != nil {
		return time, err
	}

	return time, nil
}

func (p *Provider) countActualDuration(travelTime string, connections []Connection) (int, string) {
	totalMinutes := utils.ConvertDurationToMinutes(travelTime)
	for _, conn := range connections {
		totalMinutes += utils.ConvertDurationToMinutes(conn.StopDuration)
	}

	return totalMinutes, utils.ConvertMinutesToDuration(totalMinutes)
}

func (p *Provider) getTotalPrice(basePrice int, taxes int) int64 {
	return int64(basePrice + taxes)
}

func (p *Provider) getCabinClass(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))

	classMap := map[string]string{
		"Y": "economy",
		"W": "premium_economy",
		"C": "business",
		"J": "business",
		"F": "first",
	}

	if class, ok := classMap[code]; ok {
		return class
	}

	return "economy"
}

func (p *Provider) getAmenities(amenities []string) []string {
	for i := range amenities {
		amenities[i] = strings.ToLower(amenities[i])
	}

	return amenities
}

func (p *Provider) parseBaggage(note string) domain.Baggage {
	baggage := domain.Baggage{}
	noteSplit := strings.SplitSeq(note, ",")

	for n := range noteSplit {
		if strings.Contains(n, "cabin") {
			baggage.CarryOn = n
		}

		if strings.Contains(n, "checked") {
			baggage.Checked = n
		}
	}

	return baggage
}
