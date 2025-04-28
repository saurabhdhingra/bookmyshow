package database

import (
	"fmt"
	"os"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect establishes a connection to the database
func Connect() (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Run migrations
	err = MigrateDB(db)
	if err != nil {
		return nil, err
	}

	// Seed initial data (admin user)
	err = SeedData(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}

// MigrateDB performs database migrations
func MigrateDB(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.User{},
		&models.Movie{},
		&models.Genre{},
		&models.Theater{},
		&models.Screen{},
		&models.Seat{},
		&models.Showtime{},
		&models.Reservation{},
		&models.ReservedSeat{},
	)
}

// SeedData inserts initial data into the database
func SeedData(db *gorm.DB) error {
	// Check if admin user already exists
	var adminCount int64
	db.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&adminCount)
	
	if adminCount == 0 {
		// Create admin user
		admin := models.User{
			Name:     "Admin User",
			Email:    "admin@example.com",
			Password: "$2a$10$zpcHMHAF5.5OqCP4YBH4NeNAFzaAcAYDkSx3UjChUfKJPq2s9PCjq", // hashed password: "admin123"
			Role:     models.RoleAdmin,
		}
		
		if err := db.Create(&admin).Error; err != nil {
			return err
		}
	}
	
	return nil
} 