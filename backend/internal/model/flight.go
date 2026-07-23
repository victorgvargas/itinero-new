package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Airport struct {
	ID        int     `gorm:"primaryKey" json:"id"`
	Code      string  `gorm:"uniqueIndex" json:"code"`
	Name      string  `json:"name"`
	City      string  `json:"city"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	CreatedAt time.Time
}

type Airline struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	Code      string    `gorm:"uniqueIndex" json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time
}

type Flight struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	AirlineID     int             `json:"airline_id"`
	Airline       Airline         `gorm:"foreignKey:AirlineID" json:"airline,omitempty"`
	OriginID      int             `json:"origin_id"`
	Origin        Airport         `gorm:"foreignKey:OriginID" json:"origin,omitempty"`
	DestinationID int             `json:"destination_id"`
	Destination   Airport         `gorm:"foreignKey:DestinationID" json:"destination,omitempty"`
	DepartureTime time.Time       `json:"departure_time"`
	ArrivalTime   time.Time       `json:"arrival_time"`
	DurationMins  int             `json:"duration_minutes"`
	FlightNumber  string          `json:"flight_number"`
	AircraftType  string          `json:"aircraft_type"`
	Stops         int             `json:"stops"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type FlightPrice struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	FlightID      uuid.UUID       `gorm:"type:uuid" json:"flight_id"`
	Flight        Flight          `gorm:"foreignKey:FlightID" json:"flight,omitempty"`
	CabinClass    string          `json:"cabin_class"`
	BasePrice     float64         `json:"base_price"`
	TaxesFees     float64         `json:"taxes_fees"`
	TotalPrice    float64         `gorm:"generatedColumn:ALWAYS" json:"total_price"`
	Currency      string          `json:"currency"`
	AvailableSeats int            `json:"available_seats"`
	LastUpdated   time.Time
	CreatedAt     time.Time
}

type RouteData struct {
	PreferenceType string `json:"preference_type"` // cheapest, fastest, balanced
	Distance       int    `json:"distance"`
	EmissionsKg    float64 `json:"emissions_kg"`
}

type Route struct {
	ID                   uuid.UUID           `gorm:"type:uuid;primaryKey" json:"id"`
	UserID               *uuid.UUID          `gorm:"type:uuid" json:"user_id"`
	OriginAirportID      int                 `json:"origin_airport_id"`
	OriginAirport        Airport             `gorm:"foreignKey:OriginAirportID" json:"origin_airport,omitempty"`
	DestinationAirportID int                 `json:"destination_airport_id"`
	DestinationAirport   Airport             `gorm:"foreignKey:DestinationAirportID" json:"destination_airport,omitempty"`
	DepartureDate        time.Time           `json:"departure_date"`
	ReturnDate           *time.Time          `json:"return_date"`
	TotalPrice           float64             `json:"total_price"`
	TotalDurationMins    int                 `json:"total_duration_minutes"`
	StopsCount           int                 `json:"stops_count"`
	IsMultiDay           bool                `json:"is_multi_day"`
	RouteData            datatypes.JSON `gorm:"type:jsonb" json:"route_data"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type RouteSegment struct {
	ID                   uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	RouteID              uuid.UUID `gorm:"type:uuid" json:"route_id"`
	Route                Route     `gorm:"foreignKey:RouteID" json:"route,omitempty"`
	FlightID             uuid.UUID `gorm:"type:uuid" json:"flight_id"`
	Flight               Flight    `gorm:"foreignKey:FlightID" json:"flight,omitempty"`
	SegmentOrder         int       `json:"segment_order"`
	LayoverDurationMins  int       `json:"layover_duration_minutes"`
	CreatedAt            time.Time
}

type PriceHistory struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FlightID   uuid.UUID `gorm:"type:uuid" json:"flight_id"`
	Flight     Flight    `gorm:"foreignKey:FlightID" json:"flight,omitempty"`
	CabinClass string    `json:"cabin_class"`
	Price      float64   `json:"price"`
	RecordedDate time.Time
}
