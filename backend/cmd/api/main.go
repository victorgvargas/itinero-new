package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vvargas2013/itinero/internal/config"
	"github.com/vvargas2013/itinero/internal/database"
	"github.com/vvargas2013/itinero/internal/handler"
	"github.com/vvargas2013/itinero/internal/repository"
	"github.com/vvargas2013/itinero/internal/service"
)

func main() {
	cfg := config.Load()

	dsn := cfg.GetDSN()
	db := database.GetDB(dsn)

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if err := database.SeedData(db); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	flightRepo := repository.NewFlightRepository(db)
	routeRepo := repository.NewRouteRepository(db)
	routeEngine := service.NewRouteEngine(flightRepo)
	searchService := service.NewSearchService(flightRepo, routeRepo, routeEngine)

	searchHandler := handler.NewSearchHandler(searchService)

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(handler.LoggingMiddleware)
	r.Use(handler.CORSMiddleware)

	r.Get("/health", handler.HealthCheck)
	r.Post("/api/v1/search", searchHandler.Search)

	addr := cfg.GetServerAddr()
	log.Printf("✓ Starting server on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
