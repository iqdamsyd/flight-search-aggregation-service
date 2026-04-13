package service

import (
	"math"
	"testing"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

func TestRankFlights(t *testing.T) {
	aggregator := &FlightAggregator{}

	tests := []struct {
		name     string
		flights  []domain.Flight
		validate func(t *testing.T, ranked []domain.Flight)
	}{
		{
			name:    "Empty list returns empty list",
			flights: []domain.Flight{},
			validate: func(t *testing.T, ranked []domain.Flight) {
				if len(ranked) != 0 {
					t.Errorf("expected empty slice, got length %d", len(ranked))
				}
			},
		},
		{
			name: "Identical flights get zero score",
			flights: []domain.Flight{
				{Price: domain.Price{Amount: 100}, Duration: domain.Duration{TotalMinutes: 60}, Stops: 0},
				{Price: domain.Price{Amount: 100}, Duration: domain.Duration{TotalMinutes: 60}, Stops: 0},
			},
			validate: func(t *testing.T, ranked []domain.Flight) {
				for _, f := range ranked {
					if f.Score != 0 {
						t.Errorf("expected score 0 for identical flights (min=max), got %f", f.Score)
					}
				}
			},
		},
		{
			name: "Best flight gets score 0 and worst gets score 0.95-1.0",
			flights: []domain.Flight{
				{
					// The "Perfect" Flight (Min everything)
					Price:     domain.Price{Amount: 1000},
					Duration:  domain.Duration{TotalMinutes: 100},
					Stops:     0,
					Amenities: []string{"WiFi", "Meal", "USB"}, // Max amenities
				},
				{
					// The "Worst" Flight (Max everything)
					Price:     domain.Price{Amount: 5000},
					Duration:  domain.Duration{TotalMinutes: 500},
					Stops:     2,
					Amenities: []string{}, // Min amenities
				},
			},
			validate: func(t *testing.T, ranked []domain.Flight) {
				// Perfect flight should always be 0 because it's the 'min' for everything
				if ranked[0].Score != 0 {
					t.Errorf("expected perfect flight score to be 0, got %f", ranked[0].Score)
				}
				// Worst flight should be ~0.95 to 1.0 (depending on amenity inversion)
				if ranked[1].Score <= 0.9 {
					t.Errorf("expected worst flight score to be high, got %f", ranked[1].Score)
				}
			},
		},
		{
			name: "Price weight dominance check",
			flights: []domain.Flight{
				{Price: domain.Price{Amount: 100}, Duration: domain.Duration{TotalMinutes: 500}}, // Cheap but slow
				{Price: domain.Price{Amount: 500}, Duration: domain.Duration{TotalMinutes: 100}}, // Expensive but fast
			},
			validate: func(t *testing.T, ranked []domain.Flight) {
				// Since PriceWeight is 0.6 and Duration is 0.2, the cheaper flight
				// should have a lower (better) score despite being slower.
				if ranked[0].Score >= ranked[1].Score {
					t.Errorf("Price dominance failed: cheaper flight score (%f) should be lower than expensive flight (%f)",
						ranked[0].Score, ranked[1].Score)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := aggregator.RankFlights(tt.flights)
			tt.validate(t, got)
		})
	}
}

func TestNormalize(t *testing.T) {
	stats := rangeStats{min: 100, max: 200}

	tests := []struct {
		name     string
		val      float64
		expected float64
	}{
		{"Min value is 0", 100, 0.0},
		{"Max value is 1", 200, 1.0},
		{"Mid value is 0.5", 150, 0.5},
		{"Same min/max returns 0", 150, 0.0}, // logic for r.max == r.min
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := stats
			if tt.name == "Same min/max returns 0" {
				r = rangeStats{min: 100, max: 100}
			}

			got := normalize(tt.val, r)
			if math.Abs(got-tt.expected) > 1e-9 {
				t.Errorf("normalize() = %v, want %v", got, tt.expected)
			}
		})
	}
}
