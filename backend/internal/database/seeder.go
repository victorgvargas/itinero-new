package database

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/vvargas2013/itinero/internal/model"
	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	if err := seedAirports(db); err != nil {
		return err
	}
	if err := seedAirlines(db); err != nil {
		return err
	}
	if err := seedFlightsAndPrices(db); err != nil {
		return err
	}
	log.Println("✓ Database seeded successfully")
	return nil
}

func seedAirports(db *gorm.DB) error {
	airports := []model.Airport{
		{Code: "JFK", Name: "John F. Kennedy International Airport", City: "New York", Country: "USA", Latitude: 40.6413, Longitude: -73.7781},
		{Code: "LAX", Name: "Los Angeles International Airport", City: "Los Angeles", Country: "USA", Latitude: 33.9425, Longitude: -118.4081},
		{Code: "ORD", Name: "Chicago O'Hare International Airport", City: "Chicago", Country: "USA", Latitude: 41.9742, Longitude: -87.9073},
		{Code: "DFW", Name: "Dallas/Fort Worth International Airport", City: "Dallas", Country: "USA", Latitude: 32.8975, Longitude: -97.0382},
		{Code: "ATL", Name: "Hartsfield-Jackson Atlanta International Airport", City: "Atlanta", Country: "USA", Latitude: 33.6407, Longitude: -84.4277},
		{Code: "MIA", Name: "Miami International Airport", City: "Miami", Country: "USA", Latitude: 25.7959, Longitude: -80.2870},
		{Code: "SFO", Name: "San Francisco International Airport", City: "San Francisco", Country: "USA", Latitude: 37.6213, Longitude: -122.3790},
		{Code: "SEA", Name: "Seattle-Tacoma International Airport", City: "Seattle", Country: "USA", Latitude: 47.4502, Longitude: -122.3088},
		{Code: "LHR", Name: "London Heathrow Airport", City: "London", Country: "UK", Latitude: 51.4700, Longitude: -0.4543},
		{Code: "CDG", Name: "Paris Charles de Gaulle Airport", City: "Paris", Country: "France", Latitude: 49.0097, Longitude: 2.5479},
	}

	for _, airport := range airports {
		if err := db.FirstOrCreate(&airport, model.Airport{Code: airport.Code}).Error; err != nil {
			return err
		}
	}
	log.Printf("✓ Seeded %d airports\n", len(airports))
	return nil
}

func seedAirlines(db *gorm.DB) error {
	airlines := []model.Airline{
		{Code: "AA", Name: "American Airlines"},
		{Code: "UA", Name: "United Airlines"},
		{Code: "DL", Name: "Delta Air Lines"},
		{Code: "SW", Name: "Southwest Airlines"},
		{Code: "BA", Name: "British Airways"},
		{Code: "AF", Name: "Air France"},
		{Code: "LH", Name: "Lufthansa"},
		{Code: "KL", Name: "KLM Royal Dutch Airlines"},
	}

	for _, airline := range airlines {
		if err := db.FirstOrCreate(&airline, model.Airline{Code: airline.Code}).Error; err != nil {
			return err
		}
	}
	log.Printf("✓ Seeded %d airlines\n", len(airlines))
	return nil
}

func seedFlightsAndPrices(db *gorm.DB) error {
	var jfk, lax, ord, dfw, atl, mia, sfo model.Airport
	var aa, ua, dl, sw model.Airline

	db.Where("code = ?", "JFK").First(&jfk)
	db.Where("code = ?", "LAX").First(&lax)
	db.Where("code = ?", "ORD").First(&ord)
	db.Where("code = ?", "DFW").First(&dfw)
	db.Where("code = ?", "ATL").First(&atl)
	db.Where("code = ?", "MIA").First(&mia)
	db.Where("code = ?", "SFO").First(&sfo)

	db.Where("code = ?", "AA").First(&aa)
	db.Where("code = ?", "UA").First(&ua)
	db.Where("code = ?", "DL").First(&dl)
	db.Where("code = ?", "SW").First(&sw)

	baseDate := time.Now().AddDate(0, 0, 7)

	flightPairs := []struct {
		originID      int
		destID        int
		airline       model.Airline
		flightNumber  string
		duration      int
		basePrice     float64
		daysOffset    int
		departHour    int
	}{
		{jfk.ID, lax.ID, aa, "AA101", 360, 250, 0, 8},
		{jfk.ID, lax.ID, ua, "UA201", 370, 280, 0, 10},
		{jfk.ID, lax.ID, dl, "DL301", 355, 240, 0, 14},
		{jfk.ID, lax.ID, aa, "AA102", 365, 260, 1, 8},
		{jfk.ID, lax.ID, ua, "UA202", 375, 290, 1, 11},

		{lax.ID, jfk.ID, aa, "AA110", 365, 270, 0, 7},
		{lax.ID, jfk.ID, ua, "UA210", 375, 300, 0, 13},
		{lax.ID, jfk.ID, dl, "DL310", 360, 250, 0, 15},

		{jfk.ID, ord.ID, aa, "AA301", 180, 120, 0, 9},
		{jfk.ID, ord.ID, ua, "UA401", 190, 150, 0, 11},
		{jfk.ID, ord.ID, dl, "DL401", 175, 110, 0, 16},

		{ord.ID, lax.ID, aa, "AA205", 240, 180, 0, 9},
		{ord.ID, lax.ID, ua, "UA305", 250, 210, 0, 12},
		{ord.ID, lax.ID, sw, "SW105", 255, 160, 0, 8},

		{jfk.ID, mia.ID, aa, "AA501", 180, 100, 0, 8},
		{jfk.ID, mia.ID, ua, "UA601", 190, 130, 0, 10},

		{mia.ID, lax.ID, aa, "AA320", 330, 220, 0, 10},
		{mia.ID, lax.ID, ua, "UA420", 340, 250, 0, 12},

		{lax.ID, sfo.ID, ua, "UA701", 80, 60, 0, 7},
		{lax.ID, sfo.ID, dl, "DL501", 85, 55, 0, 9},

		{sfo.ID, lax.ID, ua, "UA710", 85, 65, 0, 8},
		{sfo.ID, lax.ID, dl, "DL510", 90, 60, 0, 10},

		{lax.ID, ord.ID, aa, "AA220", 260, 190, 0, 8},
		{lax.ID, ord.ID, ua, "UA320", 270, 220, 0, 10},
	}

	for _, pair := range flightPairs {
		departTime := baseDate.AddDate(0, 0, pair.daysOffset)
		departTime = departTime.Add(time.Hour * time.Duration(pair.departHour))
		arrivalTime := departTime.Add(time.Minute * time.Duration(pair.duration))

		flight := model.Flight{
			ID:            uuid.New(),
			AirlineID:     pair.airline.ID,
			OriginID:      pair.originID,
			DestinationID: pair.destID,
			DepartureTime: departTime,
			ArrivalTime:   arrivalTime,
			DurationMins:  pair.duration,
			FlightNumber:  pair.flightNumber,
			AircraftType:  "Boeing 737",
			Stops:         0,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		if err := db.FirstOrCreate(&flight, model.Flight{FlightNumber: flight.FlightNumber, DepartureTime: flight.DepartureTime}).Error; err != nil {
			return err
		}

		cabinClasses := []struct {
			class string
			price float64
			seats int
		}{
			{"economy", pair.basePrice, 120},
			{"business", pair.basePrice * 2.5, 30},
			{"first", pair.basePrice * 4, 8},
		}

		for _, cabin := range cabinClasses {
			price := model.FlightPrice{
				ID:             uuid.New(),
				FlightID:       flight.ID,
				CabinClass:     cabin.class,
				BasePrice:      cabin.price,
				TaxesFees:      cabin.price * 0.15,
				Currency:       "USD",
				AvailableSeats: cabin.seats,
				LastUpdated:    time.Now(),
				CreatedAt:      time.Now(),
			}
			if err := db.FirstOrCreate(&price, model.FlightPrice{FlightID: flight.ID, CabinClass: cabin.class}).Error; err != nil {
				return err
			}
		}
	}

	log.Printf("✓ Seeded %d flights with prices\n", len(flightPairs))
	return nil
}
