package service

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/vvargas2013/itinero/internal/algorithm"
	"github.com/vvargas2013/itinero/internal/model"
	"github.com/vvargas2013/itinero/internal/repository"
	"gorm.io/datatypes"
)

type SearchService struct {
	flightRepo *repository.FlightRepository
	routeRepo  *repository.RouteRepository
	routeEngine *RouteEngine
}

func NewSearchService(flightRepo *repository.FlightRepository, routeRepo *repository.RouteRepository, routeEngine *RouteEngine) *SearchService {
	return &SearchService{
		flightRepo: flightRepo,
		routeRepo:  routeRepo,
		routeEngine: routeEngine,
	}
}

func (s *SearchService) Search(req *model.SearchRequest) (*model.SearchResult, error) {
	startTime := time.Now()

	origin, err := s.flightRepo.GetAirport(req.Origin)
	if err != nil {
		return nil, err
	}

	var allRoutes []model.RouteWithPrice

	for _, destCode := range req.Destinations {
		dest, err := s.flightRepo.GetAirport(destCode)
		if err != nil {
			continue
		}

		maxLayover := 8 * time.Hour
		if req.MaxLayoverMins > 0 {
			maxLayover = time.Duration(req.MaxLayoverMins) * time.Minute
		}

		option := algorithm.RouteOption{
			OriginID:       origin.ID,
			DestinationID:  dest.ID,
			DepartDate:     req.DepartDate,
			ReturnDate:     req.ReturnDate,
			MaxStops:       req.MaxStops,
			MaxLayover:     maxLayover,
			PreferenceType: req.PreferenceType,
			CabinClass:     req.CabinClass,
		}

		results, err := s.routeEngine.FindRoutes(origin.ID, dest.ID, option)
		if err != nil {
			continue
		}

		for _, result := range results {
			rdData := model.RouteData{PreferenceType: result.PreferenceType, Distance: 0, EmissionsKg: 0}
			rdBytes, _ := json.Marshal(rdData)
			route := &model.Route{
				ID:                   uuid.New(),
				OriginAirportID:      origin.ID,
				DestinationAirportID: dest.ID,
				DepartureDate:        req.DepartDate,
				ReturnDate:           req.ReturnDate,
				TotalPrice:           result.TotalPrice,
				TotalDurationMins:    result.TotalDuration,
				StopsCount:           result.StopsCount,
				IsMultiDay:           req.ReturnDate != nil && req.ReturnDate.Sub(req.DepartDate) > 24*time.Hour,
				RouteData:            datatypes.JSON(rdBytes),
				CreatedAt:            time.Now(),
				UpdatedAt:            time.Now(),
			}

			routeWithPrice := model.RouteWithPrice{
				Route:      *route,
				Segments:   []model.RouteSegment{},
				Flights:    result.Flights,
				Prices:     result.Prices,
			}

			allRoutes = append(allRoutes, routeWithPrice)
		}
	}

	executionTime := time.Since(startTime).Milliseconds()

	return &model.SearchResult{
		Routes:          allRoutes,
		TotalResults:    len(allRoutes),
		ExecutionTimeMs: executionTime,
	}, nil
}
