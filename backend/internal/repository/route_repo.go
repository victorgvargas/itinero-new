package repository

import (
	"github.com/google/uuid"
	"github.com/vvargas2013/itinero/internal/model"
	"gorm.io/gorm"
)

type RouteRepository struct {
	db *gorm.DB
}

func NewRouteRepository(db *gorm.DB) *RouteRepository {
	return &RouteRepository{db: db}
}

func (r *RouteRepository) CreateRoute(route *model.Route) error {
	return r.db.Create(route).Error
}

func (r *RouteRepository) GetRouteByID(id uuid.UUID) (*model.Route, error) {
	var route model.Route
	err := r.db.
		Preload("OriginAirport").
		Preload("DestinationAirport").
		First(&route, id).Error
	return &route, err
}

func (r *RouteRepository) GetRouteSegments(routeID uuid.UUID) ([]model.RouteSegment, error) {
	var segments []model.RouteSegment
	err := r.db.
		Where("route_id = ?", routeID).
		Order("segment_order ASC").
		Preload("Flight").
		Preload("Flight.Airline").
		Preload("Flight.Origin").
		Preload("Flight.Destination").
		Find(&segments).Error
	return segments, err
}

func (r *RouteRepository) CreateRouteSegment(segment *model.RouteSegment) error {
	return r.db.Create(segment).Error
}

func (r *RouteRepository) GetUserRoutes(userID uuid.UUID, limit int) ([]model.Route, error) {
	var routes []model.Route
	err := r.db.
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Preload("OriginAirport").
		Preload("DestinationAirport").
		Find(&routes).Error
	return routes, err
}

func (r *RouteRepository) UpdateRoute(route *model.Route) error {
	return r.db.Save(route).Error
}
