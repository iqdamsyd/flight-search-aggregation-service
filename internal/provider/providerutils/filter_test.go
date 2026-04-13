package providerutils

import (
	"testing"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

func TestFilterFlights(t *testing.T) {
	// Mock flight data
	mockFlights := []domain.Flight{
		{
			Departure:      domain.Departure{Airport: "JKT", Datetime: "2026-04-12T08:00:00Z"},
			Arrival:        domain.Arrival{Airport: "SIN"},
			CabinClass:     "economy",
			AvailableSeats: 5,
		},
		{
			Departure:      domain.Departure{Airport: "SIN", Datetime: "2026-04-12T10:00:00Z"},
			Arrival:        domain.Arrival{Airport: "JKT"},
			CabinClass:     "business",
			AvailableSeats: 2,
		},
		{
			// Different Date
			Departure:      domain.Departure{Airport: "JKT", Datetime: "2026-04-15T08:00:00Z"},
			Arrival:        domain.Arrival{Airport: "SIN"},
			CabinClass:     "economy",
			AvailableSeats: 10,
		},
	}

	tests := []struct {
		name     string
		criteria domain.SearchCriteria
		expected int
	}{
		{
			name: "Match Origin and Destination",
			criteria: domain.SearchCriteria{
				Origin:      "JKT",
				Destination: "SIN",
			},
			expected: 2,
		},
		{
			name: "Match Specific Date",
			criteria: domain.SearchCriteria{
				Origin:        "JKT",
				Destination:   "SIN",
				DepartureDate: "2026-04-12",
			},
			expected: 1,
		},
		{
			name: "Filter by Cabin Class",
			criteria: domain.SearchCriteria{
				CabinClass: "business",
			},
			expected: 1,
		},
		{
			name: "Filter by Passenger Count (Seat Availability)",
			criteria: domain.SearchCriteria{
				Passengers: 8,
			},
			expected: 1, // Only the third flight has 10 seats
		},
		{
			name: "No matches found",
			criteria: domain.SearchCriteria{
				Origin: "SUB",
			},
			expected: 0,
		},
		{
			name:     "Empty criteria returns everything",
			criteria: domain.SearchCriteria{},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterFlights(mockFlights, tt.criteria)
			if len(got) != tt.expected {
				t.Errorf("%s: expected %d flights, got %d", tt.name, tt.expected, len(got))
			}
		})
	}
}
