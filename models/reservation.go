package models

import (
	"time"

	"gorm.io/gorm"
)

// Reservation status constants
const (
	StatusConfirmed = "confirmed"
	StatusCancelled = "cancelled"
)

// Reservation represents a movie ticket reservation
type Reservation struct {
	gorm.Model
	UserID      uint      `json:"user_id"`
	ShowtimeID  uint      `json:"showtime_id"`
	Showtime    Showtime  `json:"showtime" gorm:"foreignKey:ShowtimeID"`
	TotalAmount float64   `json:"total_amount"`
	Status      string    `json:"status"` // "confirmed", "cancelled"
	BookingTime time.Time `json:"booking_time"`

	// Seats held by this reservation, stored as join rows.
	ReservedSeats []ReservedSeat `json:"reserved_seats" gorm:"foreignKey:ReservationID"`
}

// ReservedSeat represents a seat reserved for a specific reservation
type ReservedSeat struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	ReservationID uint           `json:"reservation_id" gorm:"not null"`
	SeatID        uint           `json:"seat_id" gorm:"not null"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Reservation Reservation `json:"-" gorm:"foreignKey:ReservationID"`
	Seat        Seat        `json:"seat,omitempty" gorm:"foreignKey:SeatID"`
}

// ReservationRequest represents a reservation creation request
type ReservationRequest struct {
	ShowtimeID uint   `json:"showtime_id" binding:"required"`
	SeatIDs    []uint `json:"seat_ids" binding:"required,min=1"`
}

// ReservationResponse represents a reservation response with related entities
type ReservationResponse struct {
	ID            uint                   `json:"id"`
	UserID        uint                   `json:"user_id"`
	ShowtimeID    uint                   `json:"showtime_id"`
	TotalPrice    float64                `json:"total_price"`
	Status        string                 `json:"status"`
	Showtime      ShowtimeSimple         `json:"showtime,omitempty"`
	ReservedSeats []ReservedSeatResponse `json:"reserved_seats,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
}

// ShowtimeSimple represents a simplified showtime response for reservations
type ShowtimeSimple struct {
	ID        uint        `json:"id"`
	StartTime time.Time   `json:"start_time"`
	EndTime   time.Time   `json:"end_time"`
	Price     float64     `json:"price"`
	Movie     MovieSimple `json:"movie"`
	Theater   struct {
		ID     uint   `json:"id"`
		Name   string `json:"name"`
		Screen string `json:"screen"`
	} `json:"theater"`
}

// ReservedSeatResponse represents a reserved seat in a response
type ReservedSeatResponse struct {
	ID     uint   `json:"id"`
	SeatID uint   `json:"seat_id"`
	Row    string `json:"row"`
	Number int    `json:"number"`
}

// ToResponse converts a Reservation to ReservationResponse
func (r *Reservation) ToResponse(includeRelations bool) ReservationResponse {
	response := ReservationResponse{
		ID:         r.ID,
		UserID:     r.UserID,
		ShowtimeID: r.ShowtimeID,
		TotalPrice: r.TotalAmount,
		Status:     r.Status,
		CreatedAt:  r.BookingTime,
	}

	if includeRelations {
		// Include showtime info
		if r.Showtime.ID != 0 {
			response.Showtime = ShowtimeSimple{
				ID:        r.Showtime.ID,
				StartTime: r.Showtime.StartTime,
				EndTime:   r.Showtime.EndTime,
				Price:     r.Showtime.Price,
			}

			// Include movie info
			if r.Showtime.Movie.ID != 0 {
				response.Showtime.Movie = MovieSimple{
					ID:        r.Showtime.Movie.ID,
					Title:     r.Showtime.Movie.Title,
					PosterURL: r.Showtime.Movie.PosterURL,
				}
			}

			// Include theater and screen info
			if r.Showtime.Screen.ID != 0 {
				response.Showtime.Theater.Screen = r.Showtime.Screen.Name

				if r.Showtime.Screen.Theater.ID != 0 {
					response.Showtime.Theater.ID = r.Showtime.Screen.Theater.ID
					response.Showtime.Theater.Name = r.Showtime.Screen.Theater.Name
				}
			}
		}

		// Include reserved seats
		if len(r.ReservedSeats) > 0 {
			reservedSeats := make([]ReservedSeatResponse, 0, len(r.ReservedSeats))
			for _, rs := range r.ReservedSeats {
				seat := ReservedSeatResponse{
					ID:     rs.ID,
					SeatID: rs.SeatID,
				}

				if rs.Seat.ID != 0 {
					seat.Row = rs.Seat.Row
					seat.Number = rs.Seat.Number
				}

				reservedSeats = append(reservedSeats, seat)
			}
			response.ReservedSeats = reservedSeats
		}
	}

	return response
}

// AvailableSeat represents an available seat response
type AvailableSeat struct {
	ID     uint   `json:"id"`
	Row    string `json:"row"`
	Number int    `json:"number"`
	Status string `json:"status"` // "available" or "reserved"
}
