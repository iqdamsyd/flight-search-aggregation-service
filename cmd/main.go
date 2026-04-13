package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/iqdamsyd/flight-search-aggregation-service/config"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/api"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/domain"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/airasia"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/batikair"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/garuda"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/provider/lionair"
	"github.com/iqdamsyd/flight-search-aggregation-service/internal/service"
	"github.com/iqdamsyd/flight-search-aggregation-service/pkg/logger"
	"golang.org/x/time/rate"
)

func main() {
	logger.InitStructuredLogger(slog.LevelInfo)
	slog.Info("initializing flight search aggregation service")

	// Load .env
	cfg, err := config.Load()
	if err != nil {
		slog.Error("could not load config", "error", err)
		os.Exit(1)
	}

	// Init validator
	if err := domain.InitValidator(); err != nil {
		slog.Error("failed to initialize validator", "error", err)
		panic(err)
	}

	// Init providers
	flightProviderFactory := provider.NewFlightProviderFactory()
	flightProviderFactory.AddProvider(airasia.ProviderName, airasia.NewProvider(
		provider.FlightProviderConfig{
			SearchAPIURL: cfg.Provider.AirAsiaProvider.SearchAPIURL,
			Timeout:      cfg.Provider.AirAsiaProvider.Timeout,
			MaxRetries:   cfg.Provider.AirAsiaProvider.MaxRetries,
			RateLimitRPS: cfg.Provider.AirAsiaProvider.RateLimitRPS,
			Limiter:      rate.NewLimiter(rate.Limit(cfg.Provider.AirAsiaProvider.RateLimitRPS), 1),
		},
	))
	flightProviderFactory.AddProvider(batikair.ProviderName, batikair.NewProvider(
		provider.FlightProviderConfig{
			SearchAPIURL: cfg.Provider.BatikAirProvider.SearchAPIURL,
			Timeout:      cfg.Provider.BatikAirProvider.Timeout,
			MaxRetries:   cfg.Provider.BatikAirProvider.MaxRetries,
			RateLimitRPS: cfg.Provider.AirAsiaProvider.RateLimitRPS,
			Limiter:      rate.NewLimiter(rate.Limit(cfg.Provider.BatikAirProvider.RateLimitRPS), 1),
		},
	))
	flightProviderFactory.AddProvider(garuda.ProviderName, garuda.NewProvider(
		provider.FlightProviderConfig{
			SearchAPIURL: cfg.Provider.GarudaProvider.SearchAPIURL,
			Timeout:      cfg.Provider.GarudaProvider.Timeout,
			MaxRetries:   cfg.Provider.GarudaProvider.MaxRetries,
			RateLimitRPS: cfg.Provider.AirAsiaProvider.RateLimitRPS,
			Limiter:      rate.NewLimiter(rate.Limit(cfg.Provider.GarudaProvider.RateLimitRPS), 1),
		},
	))
	flightProviderFactory.AddProvider(lionair.ProviderName, lionair.NewProvider(
		provider.FlightProviderConfig{
			SearchAPIURL: cfg.Provider.LionAirProvider.SearchAPIURL,
			Timeout:      cfg.Provider.LionAirProvider.Timeout,
			MaxRetries:   cfg.Provider.LionAirProvider.MaxRetries,
			RateLimitRPS: cfg.Provider.AirAsiaProvider.RateLimitRPS,
			Limiter:      rate.NewLimiter(rate.Limit(cfg.Provider.LionAirProvider.RateLimitRPS), 1),
		},
	))

	flightProviders := flightProviderFactory.GetAllProviders()
	flightAggreggator := service.NewFlightAggregator(flightProviders, cfg.Cache.TTL)
	searchHandler := api.NewSearchHandler(flightAggreggator)

	// Setup chi router
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(cfg.HTTP.Timeout))

	// Register search handler
	r.Post("/api/v1/flights/search", searchHandler.Search)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTP.Port),
		Handler:      r,
		WriteTimeout: cfg.HTTP.Timeout,
		ReadTimeout:  cfg.HTTP.Timeout,
	}

	// Graceful shutdown
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("listen and serve error", "error", err)
			os.Exit(1)
		}
	}()

	sig := <-shutdownChan
	slog.Info("shutdown signal received", "signal", sig.String())

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("server exited properly")
}
