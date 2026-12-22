package services

import (
	"errors"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// TheaterService handles theater-related operations
type TheaterService struct {
	db *gorm.DB
}

// NewTheaterService creates a new theater service
func NewTheaterService(db *gorm.DB) *TheaterService {
	return &TheaterService{
		db: db,
	}
}

// CreateTheater creates a new theater
func (s *TheaterService) CreateTheater(req models.TheaterRequest) (*models.Theater, error) {
	theater := models.Theater{
		Name:    req.Name,
		Address: req.Address,
	}

	if err := s.db.Create(&theater).Error; err != nil {
		return nil, err
	}

	return &theater, nil
}

// UpdateTheater updates an existing theater
func (s *TheaterService) UpdateTheater(id uint, req models.TheaterRequest) (*models.Theater, error) {
	var theater models.Theater
	if err := s.db.First(&theater, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("theater not found")
		}
		return nil, err
	}

	theater.Name = req.Name
	theater.Address = req.Address

	if err := s.db.Save(&theater).Error; err != nil {
		return nil, err
	}

	return &theater, nil
}

// DeleteTheater deletes a theater
func (s *TheaterService) DeleteTheater(id uint) error {
	// Begin transaction
	tx := s.db.Begin()

	// Check if theater exists
	var theater models.Theater
	if err := tx.First(&theater, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("theater not found")
		}
		return err
	}

	// Check if theater has any screens
	var screenCount int64
	tx.Model(&models.Screen{}).Where("theater_id = ?", id).Count(&screenCount)
	if screenCount > 0 {
		tx.Rollback()
		return errors.New("cannot delete theater with existing screens")
	}

	// Delete theater
	if err := tx.Delete(&theater).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// GetTheater retrieves a theater by ID
func (s *TheaterService) GetTheater(id uint, includeScreens bool) (*models.Theater, error) {
	var theater models.Theater
	query := s.db

	if includeScreens {
		query = query.Preload("Screens")
	}

	if err := query.First(&theater, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("theater not found")
		}
		return nil, err
	}

	return &theater, nil
}

// GetTheaters retrieves all theaters
func (s *TheaterService) GetTheaters(includeScreens bool) ([]models.Theater, error) {
	var theaters []models.Theater
	query := s.db

	if includeScreens {
		query = query.Preload("Screens")
	}

	if err := query.Find(&theaters).Error; err != nil {
		return nil, err
	}

	return theaters, nil
}

// CreateScreen creates a new screen in a theater
func (s *TheaterService) CreateScreen(req models.ScreenRequest) (*models.Screen, error) {
	// Check if theater exists
	var theater models.Theater
	if err := s.db.First(&theater, req.TheaterID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("theater not found")
		}
		return nil, err
	}

	screen := models.Screen{
		Name:      req.Name,
		TheaterID: req.TheaterID,
	}

	if err := s.db.Create(&screen).Error; err != nil {
		return nil, err
	}

	return &screen, nil
}

// UpdateScreen updates an existing screen
func (s *TheaterService) UpdateScreen(id uint, req models.ScreenRequest) (*models.Screen, error) {
	// Begin transaction
	tx := s.db.Begin()

	// Check if screen exists
	var screen models.Screen
	if err := tx.First(&screen, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("screen not found")
		}
		return nil, err
	}

	// Check if theater exists
	var theater models.Theater
	if err := tx.First(&theater, req.TheaterID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("theater not found")
		}
		return nil, err
	}

	// Update screen
	screen.Name = req.Name
	screen.TheaterID = req.TheaterID

	if err := tx.Save(&screen).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &screen, nil
}

// DeleteScreen deletes a screen
func (s *TheaterService) DeleteScreen(id uint) error {
	// Begin transaction
	tx := s.db.Begin()

	// Check if screen exists
	var screen models.Screen
	if err := tx.First(&screen, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("screen not found")
		}
		return err
	}

	// Check if screen has any showtimes
	var showtimeCount int64
	tx.Model(&models.Showtime{}).Where("screen_id = ?", id).Count(&showtimeCount)
	if showtimeCount > 0 {
		tx.Rollback()
		return errors.New("cannot delete screen with existing showtimes")
	}

	// Delete seats associated with the screen
	if err := tx.Where("screen_id = ?", id).Delete(&models.Seat{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Delete screen
	if err := tx.Delete(&screen).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// GetScreen retrieves a screen by ID
func (s *TheaterService) GetScreen(id uint, includeSeats bool) (*models.Screen, error) {
	var screen models.Screen
	query := s.db.Preload("Theater")

	if includeSeats {
		query = query.Preload("Seats")
	}

	if err := query.First(&screen, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("screen not found")
		}
		return nil, err
	}

	return &screen, nil
}

// GetScreens retrieves all screens for a theater
func (s *TheaterService) GetScreens(theaterID uint, includeSeats bool) ([]models.Screen, error) {
	var screens []models.Screen
	query := s.db.Where("theater_id = ?", theaterID)

	if includeSeats {
		query = query.Preload("Seats")
	}

	if err := query.Find(&screens).Error; err != nil {
		return nil, err
	}

	return screens, nil
}

// CreateSeat creates a new seat in a screen
func (s *TheaterService) CreateSeat(req models.SeatRequest) (*models.Seat, error) {
	// Check if screen exists
	var screen models.Screen
	if err := s.db.First(&screen, req.ScreenID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("screen not found")
		}
		return nil, err
	}

	// Check if seat already exists in this screen
	var count int64
	s.db.Model(&models.Seat{}).
		Where("screen_id = ? AND row = ? AND number = ?", req.ScreenID, req.Row, req.Number).
		Count(&count)

	if count > 0 {
		return nil, errors.New("seat already exists in this screen")
	}

	seat := models.Seat{
		Row:      req.Row,
		Number:   req.Number,
		ScreenID: req.ScreenID,
	}

	if err := s.db.Create(&seat).Error; err != nil {
		return nil, err
	}

	return &seat, nil
}

// CreateSeats creates multiple seats in a screen
func (s *TheaterService) CreateSeats(screenID uint, rows []string, seatsPerRow int) error {
	// Check if screen exists
	var screen models.Screen
	if err := s.db.First(&screen, screenID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("screen not found")
		}
		return err
	}

	// Begin transaction
	tx := s.db.Begin()

	// Create seats
	for _, row := range rows {
		for number := 1; number <= seatsPerRow; number++ {
			seat := models.Seat{
				Row:      row,
				Number:   number,
				ScreenID: screenID,
			}

			if err := tx.Create(&seat).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// DeleteSeat deletes a seat
func (s *TheaterService) DeleteSeat(id uint) error {
	// Begin transaction
	tx := s.db.Begin()

	// Check if seat exists
	var seat models.Seat
	if err := tx.First(&seat, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("seat not found")
		}
		return err
	}

	// Check if seat has any reservations
	var reservedCount int64
	tx.Model(&models.ReservedSeat{}).Where("seat_id = ?", id).Count(&reservedCount)
	if reservedCount > 0 {
		tx.Rollback()
		return errors.New("cannot delete seat with existing reservations")
	}

	// Delete seat
	if err := tx.Delete(&seat).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// GetSeats retrieves all seats for a screen
func (s *TheaterService) GetSeats(screenID uint) ([]models.Seat, error) {
	var seats []models.Seat
	if err := s.db.Where("screen_id = ?", screenID).Order("row, number").Find(&seats).Error; err != nil {
		return nil, err
	}

	return seats, nil
}

// GetTheaterCount returns the total number of theaters.
func (s *TheaterService) GetTheaterCount() (int64, error) {
	var count int64
	err := s.db.Model(&models.Theater{}).Count(&count).Error
	return count, err
}
