package service

import (
	"context"
	"testing"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

// Helper function to create pointers for inline test cases
func ptr[T any](v T) *T {
	return &v
}

func TestFilterFlights(t *testing.T) {
	aggregator := &FlightAggregator{}
	ctx := context.Background()

	// Mock Data
	mockFlights := []domain.Flight{
		{
			Airline:   domain.Airline{Code: "GA"},
			Price:     domain.Price{Amount: 1500000},
			Stops:     0,
			Duration:  domain.Duration{TotalMinutes: 90},
			Departure: domain.Departure{Datetime: "2026-04-12T08:00:00Z"},
		},
		{
			Airline:   domain.Airline{Code: "AK"},
			Price:     domain.Price{Amount: 800000},
			Stops:     1,
			Duration:  domain.Duration{TotalMinutes: 180},
			Departure: domain.Departure{Datetime: "2026-04-12T15:00:00Z"},
		},
	}

	tests := []struct {
		name     string
		filter   *domain.FilterOption
		expected int
	}{
		{
			name:     "No filter returns all flights",
			filter:   nil,
			expected: 2,
		},
		{
			name: "Filter by Airline Code (GA)",
			filter: &domain.FilterOption{
				Airline: ptr("GA"),
			},
			expected: 1,
		},
		{
			name: "Filter by Max Price (Should only return AirAsia)",
			filter: &domain.FilterOption{
				MaxPrice: ptr(1000000.0),
			},
			expected: 1,
		},
		{
			name: "Filter by Min Price (Should only return Garuda)",
			filter: &domain.FilterOption{
				MinPrice: ptr(1000000.0),
			},
			expected: 1,
		},
		{
			name: "Filter by Stops (0 stops only)",
			filter: &domain.FilterOption{
				MaxStop: ptr(0),
			},
			expected: 1,
		},
		{
			name: "Filter by Departure Time Window (Morning 07:00-10:00)",
			filter: &domain.FilterOption{
				DepartureTimeStart: ptr("07:00"),
				DepartureTimeEnd:   ptr("10:00"),
			},
			expected: 1,
		},
		{
			name: "Filter out of range results in empty list",
			filter: &domain.FilterOption{
				MinPrice: ptr(5000000.0),
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := aggregator.FilterFlights(ctx, mockFlights, tt.filter)
			if len(results) != tt.expected {
				t.Errorf("FilterFlights() %s: expected %d flights, got %d", tt.name, tt.expected, len(results))
			}
		})
	}
}

func TestIsWithinRange(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		start    string
		end      string
		target   string
		expected bool
	}{
		{
			name:     "Target exactly at start of window",
			start:    "08:00",
			end:      "10:00",
			target:   "2026-04-12T08:00:00Z",
			expected: true,
		},
		{
			name:     "Target inside window",
			start:    "08:00",
			end:      "12:00",
			target:   "2026-04-12T10:30:00Z",
			expected: true,
		},
		{
			name:     "Target outside window (after)",
			start:    "08:00",
			end:      "10:00",
			target:   "2026-04-12T11:00:00Z",
			expected: false,
		},
		{
			name:     "Invalid timestamp returns false",
			start:    "08:00",
			end:      "10:00",
			target:   "invalid-date",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isWithinRange(ctx, tt.start, tt.end, tt.target)
			if got != tt.expected {
				t.Errorf("isWithinRange() %s: expected %v, got %v", tt.name, tt.expected, got)
			}
		})
	}
}
