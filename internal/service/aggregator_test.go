package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider"
)

// MockProvider is a manual mock implementation of the FlightProvider interface
type MockProvider struct {
	name    string
	flights []domain.Flight
	err     error
}

func (m *MockProvider) Fetch(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Flight, error) {
	return m.flights, m.err
}

func (m *MockProvider) GetName() string {
	return m.name
}

func TestSearchAggregation(t *testing.T) {
	ctx := context.Background()
	criteria := domain.SearchCriteria{
		Origin:      "JKT",
		Destination: "SIN",
	}

	tests := []struct {
		name           string
		providers      []*MockProvider
		expectedTotal  int
		expectedFailed int
		expectError    bool
	}{
		{
			name: "All providers succeed",
			providers: []*MockProvider{
				{
					name: "Provider A",
					flights: []domain.Flight{
						{Airline: domain.Airline{Code: "GA"}, Price: domain.Price{Amount: 100}},
					},
				},
				{
					name: "Provider B",
					flights: []domain.Flight{
						{Airline: domain.Airline{Code: "AK"}, Price: domain.Price{Amount: 200}},
					},
				},
			},
			expectedTotal:  2,
			expectedFailed: 0,
			expectError:    false,
		},
		{
			name: "One provider fails (Fail Soft)",
			providers: []*MockProvider{
				{
					name:    "Successful Provider",
					flights: []domain.Flight{{Airline: domain.Airline{Code: "GA"}}},
				},
				{
					name: "Failed Provider",
					err:  errors.New("connection timeout"),
				},
			},
			expectedTotal:  1,
			expectedFailed: 1,
			expectError:    false, // Should still return results from the healthy provider
		},
		{
			name: "All providers fail results in error",
			providers: []*MockProvider{
				{name: "Fail 1", err: errors.New("error")},
				{name: "Fail 2", err: errors.New("error")},
			},
			expectedTotal: 0,
			expectError:   true, // ErrNoFlightsFound logic
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Convert []*MockProvider to []provider.FlightProvider
			providerInterfaces := make([]provider.FlightProvider, len(tt.providers))
			for i, p := range tt.providers {
				providerInterfaces[i] = p
			}

			aggregator := NewFlightAggregator(providerInterfaces, 1*time.Minute)
			resp, err := aggregator.Search(ctx, criteria)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if resp.MetaData.TotalResults != tt.expectedTotal {
				t.Errorf("expected %d total flights, got %d", tt.expectedTotal, resp.MetaData.TotalResults)
			}

			if resp.MetaData.ProvidersFailed != tt.expectedFailed {
				t.Errorf("expected %d failed providers, got %d", tt.expectedFailed, resp.MetaData.ProvidersFailed)
			}
		})
	}
}
