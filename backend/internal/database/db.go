package database

import (
	"fmt"
	"log"

	"github.com/vvargas2013/itinero/internal/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✓ Database connected successfully")
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.Airport{},
		&model.Airline{},
		&model.Flight{},
		&model.FlightPrice{},
		&model.Route{},
		&model.RouteSegment{},
		&model.PriceHistory{},
	); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("✓ Database migrations completed")
	return nil
}

func GetDB(dsn string) *gorm.DB {
	db, err := InitDB(dsn)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	return db
}
