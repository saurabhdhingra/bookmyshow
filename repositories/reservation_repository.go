package repositories

import (
	"fmt"
	"time"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// ReservationRepository handles database operations for reservations
type ReservationRepository struct {
	db *gorm.DB
}

// NewReservationRepository creates a new reservation repository
func NewReservationRepository(db *gorm.DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

// Create saves a new reservation to the database
func (r *ReservationRepository) Create(reservation *models.Reservation) error {
	return r.db.Create(reservation).Error
}

// FindByID finds a reservation by its ID
func (r *ReservationRepository) FindByID(id uint) (*models.Reservation, error) {
	var reservation models.Reservation
	err := r.db.First(&reservation, id).Error
	if err != nil {
		return nil, fmt.Errorf("reservation not found: %w", err)
	}
	return &reservation, nil
}

// FindByUserID finds all reservations for a specific user
func (r *ReservationRepository) FindByUserID(userID uint) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Where("user_id = ?", userID).Find(&reservations).Error
	if err != nil {
		return nil, fmt.Errorf("error finding reservations for user: %w", err)
	}
	return reservations, nil
}

// FindByShowtimeID finds all reservations for a specific showtime
func (r *ReservationRepository) FindByShowtimeID(showtimeID uint) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := r.db.Where("showtime_id = ?", showtimeID).Find(&reservations).Error
	if err != nil {
		return nil, fmt.Errorf("error finding reservations for showtime: %w", err)
	}
	return reservations, nil
}

// FindByDateRange finds all reservations within a date range
func (r *ReservationRepository) FindByDateRange(startDate, endDate time.Time) ([]models.Reservation, error) {
	var reservations []models.Reservation
	
	// Join with showtimes to filter by showtime date
	err := r.db.Joins("JOIN showtimes ON showtimes.id = reservations.showtime_id").
		Where("showtimes.datetime BETWEEN ? AND ?", startDate, endDate).
		Find(&reservations).Error
	
	if err != nil {
		return nil, fmt.Errorf("error finding reservations in date range: %w", err)
	}
	
	return reservations, nil
}

// FindAll retrieves all reservations with pagination
func (r *ReservationRepository) FindAll(page, pageSize int) ([]models.Reservation, error) {
	var reservations []models.Reservation
	offset := (page - 1) * pageSize
	
	err := r.db.Offset(offset).Limit(pageSize).Find(&reservations).Error
	if err != nil {
		return nil, fmt.Errorf("error finding reservations: %w", err)
	}
	
	return reservations, nil
}

// CountAll counts total number of reservations
func (r *ReservationRepository) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&models.Reservation{}).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("error counting reservations: %w", err)
	}
	return count, nil
}

// Update updates a reservation
func (r *ReservationRepository) Update(reservation *models.Reservation) error {
	return r.db.Save(reservation).Error
}

// Delete deletes a reservation by ID
func (r *ReservationRepository) Delete(id uint) error {
	return r.db.Delete(&models.Reservation{}, id).Error
} 