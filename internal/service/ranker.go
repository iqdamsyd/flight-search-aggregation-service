package service

import (
	"math"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

// Weights define the priority of each factor in the "Best Value" calculation.
// Total weight must equal 1.0 (100%).
const (
	PriceWeight     = 0.60
	DurationWeight  = 0.20
	StopsWeight     = 0.15
	AmenitiesWeight = 0.05
)

// rangeStats tracks the boundaries of a data set to allow for Min-Max normalization.
type rangeStats struct {
	min, max float64
}

// update adjusts the min/max values based on a newly encountered value.
func (s *rangeStats) update(val float64) {
	if val < s.min {
		s.min = val
	}
	if val > s.max {
		s.max = val
	}
}

// RankFlights calculates a "Best Value" score for every flight in the list.
// It uses normalization to ensure that different units (Price vs. Minutes)
// can be compared fairly on a scale of 0 to 1.
func (s *FlightAggregator) RankFlights(flights []domain.Flight) []domain.Flight {
	if len(flights) == 0 {
		return flights
	}

	// Initialize statistics with extreme values
	priceRange := rangeStats{min: math.MaxFloat64, max: -math.MaxFloat64}
	durationRange := rangeStats{min: math.MaxFloat64, max: -math.MaxFloat64}
	stopsRange := rangeStats{min: math.MaxFloat64, max: -math.MaxFloat64}
	amenitiesRange := rangeStats{min: math.MaxFloat64, max: -math.MaxFloat64}

	// First Pass: Find the Min and Max for each criteria across ALL results.
	// This creates the relative context needed for normalization.
	for _, flight := range flights {
		priceRange.update(flight.Price.Amount)
		durationRange.update(float64(flight.Duration.TotalMinutes))
		stopsRange.update(float64(flight.Stops))
		amenitiesRange.update(float64(len(flight.Amenities)))
	}

	// Second Pass: Calculate the normalized score for each flight.
	for i := range flights {
		// Normalize values: (Value - Min) / (Max - Min)
		// Result is a float between 0.0 (Best) and 1.0 (Worst) for these categories.
		priceScore := normalize(flights[i].Price.Amount, priceRange)
		durationScore := normalize(float64(flights[i].Duration.TotalMinutes), durationRange)
		stopsScore := normalize(float64(flights[i].Stops), stopsRange)

		// Amenities: Unlike price/stops, more amenities is better.
		var amenitiesScore float64
		if amenitiesRange.max == amenitiesRange.min {
			// If every flight has the same number of amenities,
			// nobody should be penalized. Set score to 0 (best).
			amenitiesScore = 0
		} else {
			// Otherwise, normalize and invert so 'more' = 0
			amenitiesScore = 1.0 - normalize(float64(len(flights[i].Amenities)), amenitiesRange)
		}

		// Calculate Weighted Sum:
		// Final Score = (W1 * C1) + (W2 * C2) + ...
		flights[i].Score = (priceScore * PriceWeight) + (durationScore * DurationWeight) + (stopsScore * StopsWeight) + (amenitiesScore * AmenitiesWeight)
	}

	return flights
}

// normalize transforms a raw value into a 0.0 - 1.0 scale based on the provided range.
func normalize(val float64, r rangeStats) float64 {
	if r.max == r.min {
		return 0
	}
	return (val - r.min) / (r.max - r.min)
}
