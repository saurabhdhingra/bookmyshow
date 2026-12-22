package services

import (
	"errors"
	"sort"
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
		UserID:      userID,
		ShowtimeID:  showtime.ID,
		TotalAmount: totalPrice,
		Status:      models.StatusConfirmed,
		BookingTime: time.Now(),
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

// GetAllReservations retrieves a paginated list of all reservations (admin only),
// returning the page of results alongside the total count.
func (s *ReservationService) GetAllReservations(page, pageSize int) ([]models.Reservation, int, error) {
	var total int64
	if err := s.db.Model(&models.Reservation{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var reservations []models.Reservation
	offset := (page - 1) * pageSize
	err := s.db.
		Preload("Showtime.Movie").Preload("Showtime.Screen.Theater").Preload("ReservedSeats.Seat").
		Order("created_at DESC").Offset(offset).Limit(pageSize).
		Find(&reservations).Error
	if err != nil {
		return nil, 0, err
	}

	return reservations, int(total), nil
}

// GetReservationCount returns the total number of reservations.
func (s *ReservationService) GetReservationCount() (int64, error) {
	var count int64
	err := s.db.Model(&models.Reservation{}).Count(&count).Error
	return count, err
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

// ---------------------------------------------------------------------------
// Admin analytics
//
// These power the admin dashboard and reporting endpoints. Figures are computed
// in Go over the confirmed reservations in the period so the logic stays
// readable and independent of the SQL dialect. "Tickets sold" is the number of
// reserved seats on a reservation.
// ---------------------------------------------------------------------------

// MovieRevenueData is per-movie revenue and ticket sales.
type MovieRevenueData struct {
	MovieID     uint    `json:"movieId"`
	Title       string  `json:"title"`
	Poster      string  `json:"poster"`
	Revenue     float64 `json:"revenue"`
	TicketsSold int     `json:"ticketsSold"`
}

// TheaterRevenueData is per-theater revenue and ticket sales.
type TheaterRevenueData struct {
	TheaterID   uint    `json:"theaterId"`
	Name        string  `json:"name"`
	Location    string  `json:"location"`
	Revenue     float64 `json:"revenue"`
	TicketsSold int     `json:"ticketsSold"`
}

// confirmedReservationsInPeriod loads confirmed reservations whose showtime
// falls within [start, end], with the relations the analytics need.
func (s *ReservationService) confirmedReservationsInPeriod(start, end time.Time) ([]models.Reservation, error) {
	var reservations []models.Reservation
	err := s.db.
		Preload("Showtime.Movie").
		Preload("Showtime.Screen.Theater").
		Preload("ReservedSeats").
		Joins("JOIN showtimes ON showtimes.id = reservations.showtime_id").
		Where("reservations.status = ? AND showtimes.start_time BETWEEN ? AND ?",
			models.StatusConfirmed, start, end).
		Find(&reservations).Error
	return reservations, err
}

// GetRevenueForPeriod returns the total confirmed revenue in a period.
func (s *ReservationService) GetRevenueForPeriod(start, end time.Time) (float64, error) {
	reservations, err := s.confirmedReservationsInPeriod(start, end)
	if err != nil {
		return 0, err
	}
	var total float64
	for _, r := range reservations {
		total += r.TotalAmount
	}
	return total, nil
}

// GetRevenueByMovie breaks revenue down per movie for a period.
func (s *ReservationService) GetRevenueByMovie(start, end time.Time) ([]MovieRevenueData, error) {
	reservations, err := s.confirmedReservationsInPeriod(start, end)
	if err != nil {
		return nil, err
	}
	byMovie := map[uint]*MovieRevenueData{}
	for _, r := range reservations {
		m := r.Showtime.Movie
		if m.ID == 0 {
			continue
		}
		d, ok := byMovie[m.ID]
		if !ok {
			d = &MovieRevenueData{MovieID: m.ID, Title: m.Title, Poster: m.PosterURL}
			byMovie[m.ID] = d
		}
		d.Revenue += r.TotalAmount
		d.TicketsSold += len(r.ReservedSeats)
	}
	out := make([]MovieRevenueData, 0, len(byMovie))
	for _, d := range byMovie {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Revenue > out[j].Revenue })
	return out, nil
}

// GetRevenueByTheater breaks revenue down per theater for a period.
func (s *ReservationService) GetRevenueByTheater(start, end time.Time) ([]TheaterRevenueData, error) {
	reservations, err := s.confirmedReservationsInPeriod(start, end)
	if err != nil {
		return nil, err
	}
	byTheater := map[uint]*TheaterRevenueData{}
	for _, r := range reservations {
		t := r.Showtime.Screen.Theater
		if t.ID == 0 {
			continue
		}
		d, ok := byTheater[t.ID]
		if !ok {
			d = &TheaterRevenueData{TheaterID: t.ID, Name: t.Name, Location: t.Address}
			byTheater[t.ID] = d
		}
		d.Revenue += r.TotalAmount
		d.TicketsSold += len(r.ReservedSeats)
	}
	out := make([]TheaterRevenueData, 0, len(byTheater))
	for _, d := range byTheater {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Revenue > out[j].Revenue })
	return out, nil
}

// GetPopularMovies returns the top movies by tickets sold over the last 30 days.
func (s *ReservationService) GetPopularMovies(limit int) ([]MovieRevenueData, error) {
	movies, err := s.GetRevenueByMovie(time.Now().AddDate(0, 0, -30), time.Now())
	if err != nil {
		return nil, err
	}
	sort.Slice(movies, func(i, j int) bool { return movies[i].TicketsSold > movies[j].TicketsSold })
	if len(movies) > limit {
		movies = movies[:limit]
	}
	return movies, nil
}

// GetPopularTheaters returns the top theaters by tickets sold over the last 30 days.
func (s *ReservationService) GetPopularTheaters(limit int) ([]TheaterRevenueData, error) {
	theaters, err := s.GetRevenueByTheater(time.Now().AddDate(0, 0, -30), time.Now())
	if err != nil {
		return nil, err
	}
	sort.Slice(theaters, func(i, j int) bool { return theaters[i].TicketsSold > theaters[j].TicketsSold })
	if len(theaters) > limit {
		theaters = theaters[:limit]
	}
	return theaters, nil
}
