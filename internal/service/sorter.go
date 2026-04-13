package service

import (
	"sort"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
)

func (s *FlightAggregator) SortFlights(flights []domain.Flight, sortOpts *domain.SortOption) {
	var (
		opt   = ""
		order = "asc"
	)

	if sortOpts != nil {
		opt = sortOpts.Field
		order = sortOpts.Order
	}

	switch opt {
	case "price":
		sort.Slice(flights, func(i, j int) bool {
			if order == "asc" {
				return flights[i].Price.Amount < flights[j].Price.Amount
			} else {
				return flights[i].Price.Amount > flights[j].Price.Amount
			}
		})
	case "duration":
		sort.Slice(flights, func(i, j int) bool {
			if order == "asc" {
				return flights[i].Duration.TotalMinutes < flights[j].Duration.TotalMinutes
			} else {
				return flights[i].Duration.TotalMinutes > flights[j].Duration.TotalMinutes
			}
		})
	case "departure_time":
		sort.Slice(flights, func(i, j int) bool {
			if order == "asc" {
				return flights[i].Departure.Timestamp < flights[j].Departure.Timestamp
			} else {
				return flights[i].Departure.Timestamp > flights[j].Departure.Timestamp
			}
		})
	case "arrival_time":
		sort.Slice(flights, func(i, j int) bool {
			if order == "asc" {
				return flights[i].Arrival.Timestamp < flights[j].Arrival.Timestamp
			} else {
				return flights[i].Arrival.Timestamp > flights[j].Arrival.Timestamp
			}
		})
	default:
		// Default sort is best score
		sort.Slice(flights, func(i, j int) bool {
			if order == "asc" {
				return flights[i].Score < flights[j].Score
			} else {
				return flights[i].Score > flights[j].Score
			}
		})
	}
}
