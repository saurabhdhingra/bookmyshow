package services

import (
	"errors"
	"time"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// ShowtimeService handles showtime-related operations
type ShowtimeService struct {
	db *gorm.DB
}

// NewShowtimeService creates a new showtime service
func NewShowtimeService(db *gorm.DB) *ShowtimeService {
	return &ShowtimeService{
		db: db,
	}
}

// CreateShowtime creates a new showtime
func (s *ShowtimeService) CreateShowtime(req models.ShowtimeRequest) (*models.Showtime, error) {
	// Check if movie exists
	var movie models.Movie
	if err := s.db.First(&movie, req.MovieID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("movie not found")
		}
		return nil, err
	}

	// Check if screen exists
	var screen models.Screen
	if err := s.db.First(&screen, req.ScreenID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("screen not found")
		}
		return nil, err
	}

	// Validate start and end times
	if req.StartTime.Before(time.Now()) {
		return nil, errors.New("showtime cannot be in the past")
	}

	if req.EndTime.Before(req.StartTime) {
		return nil, errors.New("end time must be after start time")
	}

	// Check for overlapping showtimes in the same screen
	var count int64
	s.db.Model(&models.Showtime{}).
		Where("screen_id = ? AND ((start_time BETWEEN ? AND ?) OR (end_time BETWEEN ? AND ?) OR (start_time <= ? AND end_time >= ?))",
			req.ScreenID, req.StartTime, req.EndTime, req.StartTime, req.EndTime, req.StartTime, req.EndTime).
		Count(&count)

	if count > 0 {
		return nil, errors.New("there is already a showtime scheduled for this screen at this time")
	}

	// Create showtime
	showtime := models.Showtime{
		MovieID:   req.MovieID,
		ScreenID:  req.ScreenID,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Price:     req.Price,
	}

	if err := s.db.Create(&showtime).Error; err != nil {
		return nil, err
	}

	// Load relationships
	if err := s.db.Preload("Movie.Genres").Preload("Screen.Theater").First(&showtime, showtime.ID).Error; err != nil {
		return nil, err
	}

	return &showtime, nil
}

// UpdateShowtime updates an existing showtime
func (s *ShowtimeService) UpdateShowtime(id uint, req models.ShowtimeRequest) (*models.Showtime, error) {
	// Begin transaction
	tx := s.db.Begin()

	// Check if showtime exists
	var showtime models.Showtime
	if err := tx.First(&showtime, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("showtime not found")
		}
		return nil, err
	}

	// Check if there are any reservations for this showtime
	var reservationCount int64
	tx.Model(&models.Reservation{}).
		Where("showtime_id = ? AND status = ?", id, models.StatusConfirmed).
		Count(&reservationCount)

	if reservationCount > 0 {
		tx.Rollback()
		return nil, errors.New("cannot update showtime with existing reservations")
	}

	// Check if movie exists
	var movie models.Movie
	if err := tx.First(&movie, req.MovieID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("movie not found")
		}
		return nil, err
	}

	// Check if screen exists
	var screen models.Screen
	if err := tx.First(&screen, req.ScreenID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("screen not found")
		}
		return nil, err
	}

	// Validate start and end times
	if req.StartTime.Before(time.Now()) && !showtime.StartTime.Equal(req.StartTime) {
		tx.Rollback()
		return nil, errors.New("showtime cannot be changed to a past time")
	}

	if req.EndTime.Before(req.StartTime) {
		tx.Rollback()
		return nil, errors.New("end time must be after start time")
	}

	// Check for overlapping showtimes in the same screen
	var count int64
	tx.Model(&models.Showtime{}).
		Where("id != ? AND screen_id = ? AND ((start_time BETWEEN ? AND ?) OR (end_time BETWEEN ? AND ?) OR (start_time <= ? AND end_time >= ?))",
			id, req.ScreenID, req.StartTime, req.EndTime, req.StartTime, req.EndTime, req.StartTime, req.EndTime).
		Count(&count)

	if count > 0 {
		tx.Rollback()
		return nil, errors.New("there is already a showtime scheduled for this screen at this time")
	}

	// Update showtime
	showtime.MovieID = req.MovieID
	showtime.ScreenID = req.ScreenID
	showtime.StartTime = req.StartTime
	showtime.EndTime = req.EndTime
	showtime.Price = req.Price

	if err := tx.Save(&showtime).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load relationships
	if err := s.db.Preload("Movie.Genres").Preload("Screen.Theater").First(&showtime, showtime.ID).Error; err != nil {
		return nil, err
	}

	return &showtime, nil
}

// DeleteShowtime deletes a showtime
func (s *ShowtimeService) DeleteShowtime(id uint) error {
	// Begin transaction
	tx := s.db.Begin()

	// Check if showtime exists
	var showtime models.Showtime
	if err := tx.First(&showtime, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("showtime not found")
		}
		return err
	}

	// Check if there are any reservations for this showtime
	var reservationCount int64
	tx.Model(&models.Reservation{}).
		Where("showtime_id = ? AND status = ?", id, models.StatusConfirmed).
		Count(&reservationCount)

	if reservationCount > 0 {
		tx.Rollback()
		return errors.New("cannot delete showtime with existing reservations")
	}

	// Delete showtime
	if err := tx.Delete(&showtime).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// GetShowtime retrieves a showtime by ID
func (s *ShowtimeService) GetShowtime(id uint) (*models.Showtime, error) {
	var showtime models.Showtime
	if err := s.db.Preload("Movie.Genres").Preload("Screen.Theater").First(&showtime, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("showtime not found")
		}
		return nil, err
	}

	return &showtime, nil
}

// GetShowtimes retrieves showtimes with optional filtering
func (s *ShowtimeService) GetShowtimes(date time.Time, movieID, theaterID *uint) ([]models.Showtime, error) {
	var showtimes []models.Showtime
	query := s.db.Preload("Movie.Genres").Preload("Screen.Theater")

	// Filter by date
	if !date.IsZero() {
		startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
		endOfDay := startOfDay.Add(24 * time.Hour)
		query = query.Where("start_time BETWEEN ? AND ?", startOfDay, endOfDay)
	}

	// Filter by movie
	if movieID != nil && *movieID > 0 {
		query = query.Where("movie_id = ?", *movieID)
	}

	// Filter by theater
	if theaterID != nil && *theaterID > 0 {
		query = query.Joins("JOIN screens ON showtimes.screen_id = screens.id").
			Where("screens.theater_id = ?", *theaterID)
	}

	// Only get future showtimes and order by start time
	query = query.Where("start_time > ?", time.Now()).Order("start_time")

	if err := query.Find(&showtimes).Error; err != nil {
		return nil, err
	}

	return showtimes, nil
}
