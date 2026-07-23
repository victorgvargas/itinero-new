package service

import (
	"time"

	"github.com/vvargas2013/itinero/internal/algorithm"
	"github.com/vvargas2013/itinero/internal/repository"
)

type RouteEngine struct {
	flightRepo *repository.FlightRepository
}

func NewRouteEngine(flightRepo *repository.FlightRepository) *RouteEngine {
	return &RouteEngine{
		flightRepo: flightRepo,
	}
}

func (e *RouteEngine) BuildGraph(originID, destID int, departDate time.Time) (*algorithm.Graph, error) {
	graph := algorithm.NewGraph()

	airports, err := e.flightRepo.GetAllAirports()
	if err != nil {
		return nil, err
	}

	for _, airport := range airports {
		graph.AddAirport(airport)
	}

	// Get flights within a reasonable search window (e.g., 7 days)
	searchEnd := departDate.Add(7 * 24 * time.Hour)

	// Simplified: build edges for all flights from any origin
	flights, err := e.flightRepo.GetFlightsByRoute(originID, destID, departDate, 5)
	if err != nil {
		return nil, err
	}

	for _, flight := range flights {
		prices, err := e.flightRepo.GetFlightPrices(flight.ID.String(), "economy")
		if err != nil {
			continue
		}

		for _, price := range prices {
			if flight.DepartureTime.After(searchEnd) {
				continue
			}
			graph.AddFlight(flight.OriginID, flight, price)
		}
	}

	return graph, nil
}

func (e *RouteEngine) FindRoutes(originID, destID int, option algorithm.RouteOption) ([]algorithm.RouteResult, error) {
	graph, err := e.BuildGraph(originID, destID, option.DepartDate)
	if err != nil {
		return nil, err
	}

	maxResults := 10
	results := algorithm.FindCheapestRoutes(graph, option, maxResults)

	return results, nil
}
