package service

import (
	"net/http"

	"github.com/iqdamsyd/flight-search-aggregation-service/pkg/exception"
)

var ErrNoFlightsFound = exception.ApplicationError{
	Message:    "no flights found",
	StatusCode: http.StatusNotFound,
}
