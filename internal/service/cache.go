package service

import (
	"fmt"
	"time"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

type cacheItem struct {
	flights   []domain.Flight
	timestamp time.Time
}

func (s *FlightAggregator) generateCacheKey(c domain.SearchCriteria) string {
	return fmt.Sprintf("%s:%s:%s:%s:%d",
		c.Origin, c.Destination, c.DepartureDate, c.CabinClass, c.Passengers)
}
