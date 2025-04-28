package services

import (
	"errors"
	"time"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// ReservationService handles reservation-related operations
type ReservationService struct {
	db *gorm.DB
}

// NewReservationService creates a new reservation service
func NewReservationService(db *gorm.DB) *ReservationService {
	return &ReservationService{
		db: db,
	}
}

// CreateReservation creates a new reservation
func (s *ReservationService) CreateReservation(userID uint, req models.ReservationRequest) (*models.Reservation, error) {
	// Begin transaction
	tx := s.db.Begin()

	// Check if showtime exists
	var showtime models.Showtime
	if err := tx.First(&showtime, req.ShowtimeID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("showtime not found")
		}
		return nil, err
	}

	// Check if showtime is in the future
	if showtime.StartTime.Before(time.Now()) {
		tx.Rollback()
		return nil, errors.New("cannot reserve seats for past showtimes")
	}

	// Check if all seats exist and belong to the correct screen
	var seats []models.Seat
	if err := tx.Where("id IN ? AND screen_id = ?", req.SeatIDs, showtime.ScreenID).Find(&seats).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if len(seats) != len(req.SeatIDs) {
		tx.Rollback()
		return nil, errors.New("one or more seats are invalid for this showtime")
	}

	// Check if any seat is already reserved for this showtime
	var reservedCount int64
	tx.Model(&models.ReservedSeat{}).
		Joins("JOIN reservations ON reserved_seats.reservation_id = reservations.id").
		Where("reservations.showtime_id = ? AND reserved_seats.seat_id IN ? AND reservations.status = ?", 
			showtime.ID, req.SeatIDs, models.StatusConfirmed).
		Count(&reservedCount)

	if reservedCount > 0 {
		tx.Rollback()
		return nil, errors.New("one or more seats are already reserved")
	}

	// Calculate total price
	totalPrice := showtime.Price * float64(len(req.SeatIDs))

	// Create reservation
	reservation := models.Reservation{
		UserID:     userID,
		ShowtimeID: showtime.ID,
		TotalPrice: totalPrice,
		Status:     models.StatusConfirmed,
	}

	if err := tx.Create(&reservation).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Reserve seats
	for _, seatID := range req.SeatIDs {
		reservedSeat := models.ReservedSeat{
			ReservationID: reservation.ID,
			SeatID:        seatID,
		}
		if err := tx.Create(&reservedSeat).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load the complete reservation with relationships
	var completeReservation models.Reservation
	s.db.Preload("Showtime.Movie").Preload("Showtime.Screen.Theater").Preload("ReservedSeats.Seat").
		First(&completeReservation, reservation.ID)

	return &completeReservation, nil
}

// CancelReservation cancels a reservation
func (s *ReservationService) CancelReservation(userID, reservationID uint) error {
	// Begin transaction
	tx := s.db.Begin()

	// Check if reservation exists and belongs to the user
	var reservation models.Reservation
	if err := tx.Where("id = ? AND user_id = ?", reservationID, userID).First(&reservation).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("reservation not found")
		}
		return err
	}

	// Check if reservation can be cancelled (not in the past)
	var showtime models.Showtime
	if err := tx.First(&showtime, reservation.ShowtimeID).Error; err != nil {
		tx.Rollback()
		return err
	}

	if showtime.StartTime.Before(time.Now()) {
		tx.Rollback()
		return errors.New("cannot cancel past reservations")
	}

	// Update reservation status
	reservation.Status = models.StatusCancelled
	if err := tx.Save(&reservation).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

// GetReservation retrieves a reservation by ID
func (s *ReservationService) GetReservation(userID, reservationID uint) (*models.Reservation, error) {
	var reservation models.Reservation
	if err := s.db.Preload("Showtime.Movie").Preload("Showtime.Screen.Theater").Preload("ReservedSeats.Seat").
		Where("id = ? AND user_id = ?", reservationID, userID).
		First(&reservation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("reservation not found")
		}
		return nil, err
	}

	return &reservation, nil
}

// GetUserReservations retrieves all reservations for a user
func (s *ReservationService) GetUserReservations(userID uint, upcoming bool) ([]models.Reservation, error) {
	var reservations []models.Reservation
	query := s.db.Preload("Showtime.Movie").Preload("Showtime.Screen.Theater").Preload("ReservedSeats.Seat").
		Where("user_id = ?", userID)

	if upcoming {
		query = query.Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
			Where("showtimes.start_time > ? AND reservations.status = ?", time.Now(), models.StatusConfirmed)
	}

	if err := query.Find(&reservations).Error; err != nil {
		return nil, err
	}

	return reservations, nil
}

// GetAllReservations retrieves all reservations (admin only)
func (s *ReservationService) GetAllReservations(filters map[string]interface{}) ([]models.Reservation, error) {
	var reservations []models.Reservation
	query := s.db.Preload("User").Preload("Showtime.Movie").Preload("Showtime.Screen.Theater").Preload("ReservedSeats.Seat")

	// Apply filters if provided
	if movieID, ok := filters["movie_id"].(uint); ok && movieID > 0 {
		query = query.Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
			Where("showtimes.movie_id = ?", movieID)
	}

	if theaterID, ok := filters["theater_id"].(uint); ok && theaterID > 0 {
		query = query.Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
			Joins("JOIN screens ON showtimes.screen_id = screens.id").
			Where("screens.theater_id = ?", theaterID)
	}

	if startDate, ok := filters["start_date"].(time.Time); ok {
		query = query.Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
			Where("showtimes.start_time >= ?", startDate)
	}

	if endDate, ok := filters["end_date"].(time.Time); ok {
		query = query.Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
			Where("showtimes.start_time <= ?", endDate)
	}

	if status, ok := filters["status"].(string); ok && status != "" {
		query = query.Where("reservations.status = ?", status)
	}

	if err := query.Find(&reservations).Error; err != nil {
		return nil, err
	}

	return reservations, nil
}

// GetAvailableSeats retrieves available seats for a showtime
func (s *ReservationService) GetAvailableSeats(showtimeID uint) ([]models.AvailableSeat, error) {
	// Check if showtime exists
	var showtime models.Showtime
	if err := s.db.First(&showtime, showtimeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("showtime not found")
		}
		return nil, err
	}

	// Get all seats for the screen
	var seats []models.Seat
	if err := s.db.Where("screen_id = ?", showtime.ScreenID).Find(&seats).Error; err != nil {
		return nil, err
	}

	// Get reserved seat IDs for this showtime
	var reservedSeatIDs []uint
	s.db.Model(&models.ReservedSeat{}).
		Joins("JOIN reservations ON reserved_seats.reservation_id = reservations.id").
		Where("reservations.showtime_id = ? AND reservations.status = ?", showtimeID, models.StatusConfirmed).
		Pluck("reserved_seats.seat_id", &reservedSeatIDs)

	// Create map of reserved seat IDs for quick lookup
	reservedMap := make(map[uint]bool)
	for _, id := range reservedSeatIDs {
		reservedMap[id] = true
	}

	// Create response with available seats
	availableSeats := make([]models.AvailableSeat, 0, len(seats))
	for _, seat := range seats {
		status := "available"
		if reservedMap[seat.ID] {
			status = "reserved"
		}

		availableSeats = append(availableSeats, models.AvailableSeat{
			ID:     seat.ID,
			Row:    seat.Row,
			Number: seat.Number,
			Status: status,
		})
	}

	return availableSeats, nil
}

// GetRevenueReport generates a revenue report
func (s *ReservationService) GetRevenueReport(startDate, endDate time.Time) (map[string]interface{}, error) {
	// Initialize report
	report := map[string]interface{}{
		"totalRevenue":      0.0,
		"totalReservations": 0,
		"movieRevenue":      []map[string]interface{}{},
		"theaterRevenue":    []map[string]interface{}{},
		"dailyRevenue":      []map[string]interface{}{},
	}

	// Get total revenue and reservation count
	type TotalResult struct {
		TotalRevenue      float64
		TotalReservations int64
	}
	var totalResult TotalResult
	s.db.Model(&models.Reservation{}).
		Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
		Where("reservations.status = ? AND showtimes.start_time BETWEEN ? AND ?", 
			models.StatusConfirmed, startDate, endDate).
		Select("SUM(reservations.total_price) as total_revenue, COUNT(reservations.id) as total_reservations").
		Scan(&totalResult)

	report["totalRevenue"] = totalResult.TotalRevenue
	report["totalReservations"] = totalResult.TotalReservations

	// Get revenue by movie
	type MovieResult struct {
		MovieID    uint
		Title      string
		Revenue    float64
		SeatsSold  int64
		ShowCount  int64
	}
	var movieResults []MovieResult
	s.db.Model(&models.Reservation{}).
		Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
		Joins("JOIN movies ON showtimes.movie_id = movies.id").
		Where("reservations.status = ? AND showtimes.start_time BETWEEN ? AND ?", 
			models.StatusConfirmed, startDate, endDate).
		Group("movies.id, movies.title").
		Select("movies.id as movie_id, movies.title, SUM(reservations.total_price) as revenue, " +
			"COUNT(reserved_seats.id) as seats_sold, COUNT(DISTINCT showtimes.id) as show_count").
		Joins("JOIN reserved_seats ON reservations.id = reserved_seats.reservation_id").
		Scan(&movieResults)

	for _, result := range movieResults {
		report["movieRevenue"] = append(report["movieRevenue"].([]map[string]interface{}), map[string]interface{}{
			"movieId":   result.MovieID,
			"title":     result.Title,
			"revenue":   result.Revenue,
			"seatsSold": result.SeatsSold,
			"showCount": result.ShowCount,
		})
	}

	// Get revenue by theater
	type TheaterResult struct {
		TheaterID  uint
		Name       string
		Revenue    float64
		SeatsSold  int64
		ShowCount  int64
	}
	var theaterResults []TheaterResult
	s.db.Model(&models.Reservation{}).
		Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
		Joins("JOIN screens ON showtimes.screen_id = screens.id").
		Joins("JOIN theaters ON screens.theater_id = theaters.id").
		Where("reservations.status = ? AND showtimes.start_time BETWEEN ? AND ?", 
			models.StatusConfirmed, startDate, endDate).
		Group("theaters.id, theaters.name").
		Select("theaters.id as theater_id, theaters.name, SUM(reservations.total_price) as revenue, " +
			"COUNT(reserved_seats.id) as seats_sold, COUNT(DISTINCT showtimes.id) as show_count").
		Joins("JOIN reserved_seats ON reservations.id = reserved_seats.reservation_id").
		Scan(&theaterResults)

	for _, result := range theaterResults {
		report["theaterRevenue"] = append(report["theaterRevenue"].([]map[string]interface{}), map[string]interface{}{
			"theaterId": result.TheaterID,
			"name":      result.Name,
			"revenue":   result.Revenue,
			"seatsSold": result.SeatsSold,
			"showCount": result.ShowCount,
		})
	}

	// Get daily revenue
	type DailyResult struct {
		Date      time.Time
		Revenue   float64
		SeatsSold int64
		ShowCount int64
	}
	var dailyResults []DailyResult
	s.db.Model(&models.Reservation{}).
		Joins("JOIN showtimes ON reservations.showtime_id = showtimes.id").
		Where("reservations.status = ? AND showtimes.start_time BETWEEN ? AND ?", 
			models.StatusConfirmed, startDate, endDate).
		Group("DATE(showtimes.start_time)").
		Select("DATE(showtimes.start_time) as date, SUM(reservations.total_price) as revenue, " +
			"COUNT(reserved_seats.id) as seats_sold, COUNT(DISTINCT showtimes.id) as show_count").
		Joins("JOIN reserved_seats ON reservations.id = reserved_seats.reservation_id").
		Order("date").
		Scan(&dailyResults)

	for _, result := range dailyResults {
		report["dailyRevenue"] = append(report["dailyRevenue"].([]map[string]interface{}), map[string]interface{}{
			"date":      result.Date.Format("2006-01-02"),
			"revenue":   result.Revenue,
			"seatsSold": result.SeatsSold,
			"showCount": result.ShowCount,
		})
	}

	return report, nil
} 