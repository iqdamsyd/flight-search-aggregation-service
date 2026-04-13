package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

func (s *FlightAggregator) FilterFlights(ctx context.Context, flights []domain.Flight, filterOpts *domain.FilterOption) []domain.Flight {
	if filterOpts == nil {
		return flights
	}

	results := make([]domain.Flight, 0, len(flights))

	for _, flight := range flights {
		if filterOpts.Airline != nil && flight.Airline.Code != *filterOpts.Airline {
			continue
		}

		if filterOpts.MinPrice != nil && flight.Price.Amount < *filterOpts.MinPrice {
			continue
		}

		if filterOpts.MaxPrice != nil && flight.Price.Amount > *filterOpts.MaxPrice {
			continue
		}

		if filterOpts.MinStop != nil && flight.Stops < *filterOpts.MinStop {
			continue
		}

		if filterOpts.MaxStop != nil && flight.Stops > *filterOpts.MaxStop {
			continue
		}

		if filterOpts.DepartureTimeStart != nil && filterOpts.DepartureTimeEnd != nil {
			if !isWithinRange(ctx, *filterOpts.DepartureTimeStart, *filterOpts.DepartureTimeEnd, flight.Departure.Datetime) {
				continue
			}
		}

		if filterOpts.ArrivalTimeStart != nil && filterOpts.ArrivalTimeEnd != nil {
			if !isWithinRange(ctx, *filterOpts.ArrivalTimeStart, *filterOpts.ArrivalTimeEnd, flight.Arrival.Datetime) {
				continue
			}
		}

		if filterOpts.MinDurationMinutes != nil && flight.Duration.TotalMinutes < *filterOpts.MinDurationMinutes {
			continue
		}

		if filterOpts.MaxDurationMinutes != nil && flight.Duration.TotalMinutes > *filterOpts.MaxDurationMinutes {
			continue
		}

		results = append(results, flight)
	}

	return results
}

// isWithinRange checks if a flight's timestamp falls between a specific clock-time window.
// It ignores the date of the flight and only compares the hours/minutes.
func isWithinRange(ctx context.Context, windowStart, windowEnd, flightTimestamp string) bool {
	// Parse the full flight timestamp to get the time and the specific timezone location.
	targetTime, err := time.Parse(time.RFC3339, flightTimestamp)
	if err != nil {
		slog.WarnContext(ctx, "error parsing flight timestamp", "err", err, "value", flightTimestamp)
		return false
	}

	// Parse the window bounds (HH:MM) using the same timezone as the flight.
	// This ensures it' not comparing a UTC flight against a local-time filter.
	startBound, err := time.ParseInLocation("15:04", windowStart, targetTime.Location())
	if err != nil {
		slog.WarnContext(ctx, "error parsing start window", "err", err, "value", windowStart)
		return false
	}

	endBound, err := time.ParseInLocation("15:04", windowEnd, targetTime.Location())
	if err != nil {
		slog.WarnContext(ctx, "error parsing end window", "err", err, "value", windowEnd)
		return false
	}

	// Comparison Logic:
	// Check if the flight's hour is within the inclusive range of the window bounds.
	return targetTime.Hour() >= startBound.Hour() && targetTime.Hour() <= endBound.Hour()
}
