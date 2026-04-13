package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider"
)

// FlightAggregator coordinates the retrieval and processing of flight data
// from multiple heterogeneous sources.
type FlightAggregator struct {
	providers []provider.FlightProvider
	cache     sync.Map
	cacheTTL  time.Duration
}

func NewFlightAggregator(providers []provider.FlightProvider, cacheTTL time.Duration) *FlightAggregator {
	return &FlightAggregator{providers: providers, cacheTTL: cacheTTL}
}

// Search orchestrates the high-level workflow: Concurrent Fetch -> Filter -> Rank -> Sort.
func (s *FlightAggregator) Search(ctx context.Context, criteria domain.SearchCriteria) (domain.SearchFlightResponse, error) {
	var (
		flights                 []domain.Flight
		metadata                domain.MetaData
		numberOfProviders       int
		numberOfFailedProviders int
	)

	startTime := time.Now()
	cacheKey := s.generateCacheKey(criteria)

	// Cache check: Check in memory cache
	if val, ok := s.cache.Load(cacheKey); ok {
		item := val.(cacheItem)
		if time.Since(item.timestamp) < s.cacheTTL {
			slog.InfoContext(ctx, "cache hit", "key", cacheKey)
			return domain.SearchFlightResponse{
				SearchCriteria: criteria,
				Flights:        item.flights,
				MetaData: domain.MetaData{
					TotalResults: len(item.flights),
					SearchTimeMs: int(time.Since(startTime)),
					CacheHit:     true,
				},
			}, nil
		}
		// Clean up expired item
		s.cache.Delete(cacheKey)
	}

	// Parallel Fetching: Contact all airline APIs simultaneously.
	// Capture count of successes and failures for transparency in the MetaData.
	flights, numberOfProviders, numberOfFailedProviders, err := s.fetchProvider(ctx, criteria)
	if err != nil {
		return domain.SearchFlightResponse{}, fmt.Errorf("failed to fetch flights from providers: %w", err)
	}

	// Data Processing Pipeline:
	// Filter: Remove flights that don't match filter options.
	filteredFlights := s.FilterFlights(ctx, flights, criteria.FilterOption)
	// Rank: Calculate "Best Value" scores using the weighted normalization method.
	rankedFlights := s.RankFlights(filteredFlights)
	// Sort: Order results based on user preference (e.g., Price).
	s.SortFlights(rankedFlights, criteria.SortOption)

	// Metadata Generation:
	// Provides the client with stats on search performance and provider health.
	metadata = domain.MetaData{
		TotalResults:       len(flights),
		ProvidersQueried:   numberOfProviders,
		ProvidersSucceeded: numberOfProviders - numberOfFailedProviders,
		ProvidersFailed:    numberOfFailedProviders,
		SearchTimeMs:       int(time.Since(startTime)),
		CacheHit:           false,
	}

	if len(rankedFlights) == 0 {
		return domain.SearchFlightResponse{}, ErrNoFlightsFound
	}

	// Store cache
	s.cache.Store(cacheKey, cacheItem{
		flights:   rankedFlights,
		timestamp: time.Now(),
	})

	return domain.SearchFlightResponse{
		SearchCriteria: criteria,
		MetaData:       metadata,
		Flights:        rankedFlights,
	}, nil

}

type providerResult struct {
	Name    string
	Flights []domain.Flight
	Error   error
}

// fetchProvider handles the low-level concurrency logic using WaitGroups and Channels.
func (s *FlightAggregator) fetchProvider(ctx context.Context, criteria domain.SearchCriteria) ([]domain.Flight, int, int, error) {
	var wg sync.WaitGroup
	// Buffered channel prevents goroutines from blocking if the receiver is slow.
	resultsChan := make(chan providerResult, len(s.providers))

	// Spawn a goroutine for each airline provider.
	for _, p := range s.providers {
		wg.Add(1)
		go func(p provider.FlightProvider) {
			defer wg.Done()

			// Each provider handles its own internal retries and mapping.
			flights, err := p.Fetch(ctx, criteria)
			resultsChan <- providerResult{
				Name:    p.GetName(),
				Flights: flights,
				Error:   err,
			}
		}(p)
	}

	// WaitGroup monitor: Closes the channel once all providers finish or time out.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var allFlights []domain.Flight
	var numberOfFailedProviders = 0

	// Collect results as they arrive.
	for result := range resultsChan {
		if result.Error != nil {
			slog.WarnContext(ctx, "provider failed", slog.String("provider", result.Name), slog.Any("error", result.Error))
			// Fail Soft: If one provider fails, we log it but continue with others
			// to provide a partial result set to the user
			numberOfFailedProviders++
			continue
		}
		allFlights = append(allFlights, result.Flights...)
	}

	return allFlights, len(s.providers), numberOfFailedProviders, nil
}
