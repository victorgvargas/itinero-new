package repository

import (
	"time"

	"github.com/vvargas2013/itinero/internal/model"
	"gorm.io/gorm"
)

type FlightRepository struct {
	db *gorm.DB
}

func NewFlightRepository(db *gorm.DB) *FlightRepository {
	return &FlightRepository{db: db}
}

func (r *FlightRepository) GetFlightsByRoute(originID, destID int, departDate time.Time, maxStops int) ([]model.Flight, error) {
	var flights []model.Flight

	// Find flights for the exact date and up to X stops ahead
	endDate := departDate.Add(48 * time.Hour)

	err := r.db.
		Where("origin_id = ? AND destination_id = ? AND departure_time BETWEEN ? AND ? AND stops <= ?",
			originID, destID, departDate, endDate, maxStops).
		Order("total_price ASC").
		Preload("Airline").
		Preload("Origin").
		Preload("Destination").
		Find(&flights).Error

	return flights, err
}

func (r *FlightRepository) GetFlightsWithPrices(originID, destID int, departDate time.Time, cabinClass string) (map[string]interface{}, error) {
	var flights []model.Flight

	err := r.db.
		Where("origin_id = ? AND destination_id = ? AND DATE(departure_time) = ?",
			originID, destID, departDate.Format("2006-01-02")).
		Preload("Airline").
		Preload("Origin").
		Preload("Destination").
		Order("departure_time ASC").
		Find(&flights).Error

	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"flights": flights,
	}

	return result, nil
}

func (r *FlightRepository) GetAirport(code string) (*model.Airport, error) {
	var airport model.Airport
	err := r.db.Where("code = ?", code).First(&airport).Error
	return &airport, err
}

func (r *FlightRepository) GetAirportByID(id int) (*model.Airport, error) {
	var airport model.Airport
	err := r.db.First(&airport, id).Error
	return &airport, err
}

func (r *FlightRepository) GetAllAirports() ([]model.Airport, error) {
	var airports []model.Airport
	err := r.db.Find(&airports).Error
	return airports, err
}

func (r *FlightRepository) CreateFlight(flight *model.Flight) error {
	return r.db.Create(flight).Error
}

func (r *FlightRepository) CreateFlightPrice(price *model.FlightPrice) error {
	return r.db.Create(price).Error
}

func (r *FlightRepository) GetFlightPrices(flightID string, cabinClass string) ([]model.FlightPrice, error) {
	var prices []model.FlightPrice
	query := r.db

	if cabinClass != "" {
		query = query.Where("cabin_class = ?", cabinClass)
	}

	err := query.Where("flight_id = ?", flightID).Find(&prices).Error
	return prices, err
}

func (r *FlightRepository) GetCheapestPrice(flightID string) (*model.FlightPrice, error) {
	var price model.FlightPrice
	err := r.db.
		Where("flight_id = ?", flightID).
		Order("total_price ASC").
		First(&price).Error
	return &price, err
}
