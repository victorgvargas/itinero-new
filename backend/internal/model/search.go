package model

import "time"

type SearchRequest struct {
	Origin         string    `json:"origin" binding:"required"`
	Destinations   []string  `json:"destinations" binding:"required"`
	DepartDate     time.Time `json:"depart_date" binding:"required"`
	ReturnDate     *time.Time `json:"return_date"`
	MaxStops       int       `json:"max_stops" binding:"min=0,max=5"`
	MaxLayoverMins int       `json:"max_layover_mins"`
	PreferenceType string    `json:"preference_type"` // cheapest, fastest, balanced
	CabinClass     string    `json:"cabin_class"`     // economy, business, first
}

type SearchResult struct {
	Routes         []RouteWithPrice `json:"routes"`
	TotalResults   int              `json:"total_results"`
	ExecutionTimeMs int64            `json:"execution_time_ms"`
}

type RouteWithPrice struct {
	Route      Route        `json:"route"`
	Segments   []RouteSegment `json:"segments"`
	Flights    []Flight     `json:"flights"`
	Prices     []FlightPrice `json:"prices"`
}

type PriceAlertRequest struct {
	RouteID        string  `json:"route_id" binding:"required"`
	TargetPrice    float64 `json:"target_price" binding:"required,gt=0"`
	NotificationEmail string `json:"notification_email" binding:"required,email"`
}
