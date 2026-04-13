package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/service"
	"github.com/iqdamsyd/flight-search-aggregation-service/pkg/exception"
)

type SearchHandler struct {
	aggregator *service.FlightAggregator
}

func NewSearchHandler(agg *service.FlightAggregator) *SearchHandler {
	return &SearchHandler{aggregator: agg}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	var criteria domain.SearchCriteria

	if err := json.NewDecoder(r.Body).Decode(&criteria); err != nil {
		h.handleError(w, exception.ApplicationError{
			Message:    "Invalid request payload",
			StatusCode: http.StatusBadRequest,
			Cause:      err,
		})
		return
	}

	if err := criteria.Bind(r); err != nil {
		h.handleError(w, err)
		return
	}

	results, err := h.aggregator.Search(r.Context(), criteria)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondWithJSON(w, http.StatusOK, results)
}

func (h *SearchHandler) handleError(w http.ResponseWriter, err error) {
	var appErr exception.ApplicationError

	// Check if the error is our custom ApplicationError
	if errors.As(err, &appErr) {
		h.respondWithJSON(w, appErr.StatusCode, map[string]string{
			"error": appErr.Message,
		})
		return
	}

	// Fallback for unknown internal errors
	h.respondWithJSON(w, http.StatusInternalServerError, map[string]string{
		"error": "An unexpected error occurred",
	})
}

func (h *SearchHandler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}
