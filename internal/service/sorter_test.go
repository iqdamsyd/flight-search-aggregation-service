package service

import (
	"testing"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

func TestSortFlights(t *testing.T) {
	aggregator := &FlightAggregator{}

	// Mock Data:
	// Flight A: Cheap, Long, Low Score (Better)
	// Flight B: Expensive, Short, High Score (Worse)
	mockFlights := []domain.Flight{
		{
			Price:     domain.Price{Amount: 2000},
			Duration:  domain.Duration{TotalMinutes: 300},
			Score:     0.2,
			Departure: domain.Departure{Timestamp: 1712900000}, // Earlier
		},
		{
			Price:     domain.Price{Amount: 1000},
			Duration:  domain.Duration{TotalMinutes: 500},
			Score:     0.8,
			Departure: domain.Departure{Timestamp: 1712910000}, // Later
		},
	}

	tests := []struct {
		name     string
		sortOpts *domain.SortOption
		verify   func(t *testing.T, sorted []domain.Flight)
	}{
		{
			name:     "Default Sort (Score ASC)",
			sortOpts: nil,
			verify: func(t *testing.T, sorted []domain.Flight) {
				if sorted[0].Score > sorted[1].Score {
					t.Errorf("Expected score 0.2 before 0.8, got %f before %f", sorted[0].Score, sorted[1].Score)
				}
			},
		},
		{
			name:     "Sort by Price ASC",
			sortOpts: &domain.SortOption{Field: "price", Order: "asc"},
			verify: func(t *testing.T, sorted []domain.Flight) {
				if sorted[0].Price.Amount != 1000 {
					t.Errorf("Expected price 1000 first, got %f", sorted[0].Price.Amount)
				}
			},
		},
		{
			name:     "Sort by Price DESC",
			sortOpts: &domain.SortOption{Field: "price", Order: "desc"},
			verify: func(t *testing.T, sorted []domain.Flight) {
				if sorted[0].Price.Amount != 2000 {
					t.Errorf("Expected price 2000 first, got %f", sorted[0].Price.Amount)
				}
			},
		},
		{
			name:     "Sort by Duration ASC",
			sortOpts: &domain.SortOption{Field: "duration", Order: "asc"},
			verify: func(t *testing.T, sorted []domain.Flight) {
				if sorted[0].Duration.TotalMinutes != 300 {
					t.Errorf("Expected duration 300 first, got %d", sorted[0].Duration.TotalMinutes)
				}
			},
		},
		{
			name:     "Sort by Departure Time ASC",
			sortOpts: &domain.SortOption{Field: "departure_time", Order: "asc"},
			verify: func(t *testing.T, sorted []domain.Flight) {
				if sorted[0].Departure.Timestamp > sorted[1].Departure.Timestamp {
					t.Error("Expected earlier timestamp first")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Copy the slice to avoid mutating the original for the next test case
			flightsCopy := make([]domain.Flight, len(mockFlights))
			copy(flightsCopy, mockFlights)

			aggregator.SortFlights(flightsCopy, tt.sortOpts)
			tt.verify(t, flightsCopy)
		})
	}
}
