package models

import (
	"time"

	"gorm.io/gorm"
)

// Theater represents a movie theater
type Theater struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	Address   string         `json:"address" gorm:"size:255;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Screens []Screen `json:"screens,omitempty" gorm:"foreignKey:TheaterID"`
}

// Screen represents a screen within a theater
type Screen struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:50;not null"`
	TheaterID uint           `json:"theater_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Theater   Theater    `json:"-" gorm:"foreignKey:TheaterID"`
	Seats     []Seat     `json:"seats,omitempty" gorm:"foreignKey:ScreenID"`
	Showtimes []Showtime `json:"showtimes,omitempty" gorm:"foreignKey:ScreenID"`
}

// Seat represents a seat in a screen
type Seat struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Row       string         `json:"row" gorm:"size:10;not null"` // e.g., A, B, C
	Number    int            `json:"number" gorm:"not null"`      // e.g., 1, 2, 3
	ScreenID  uint           `json:"screen_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Screen        Screen         `json:"-" gorm:"foreignKey:ScreenID"`
	ReservedSeats []ReservedSeat `json:"-" gorm:"foreignKey:SeatID"`
}

// TheaterRequest represents theater creation/update request
type TheaterRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address" binding:"required"`
}

// ScreenRequest represents screen creation/update request
type ScreenRequest struct {
	Name      string `json:"name" binding:"required"`
	TheaterID uint   `json:"theater_id" binding:"required"`
}

// SeatRequest represents seat creation/update request
type SeatRequest struct {
	Row      string `json:"row" binding:"required"`
	Number   int    `json:"number" binding:"required,min=1"`
	ScreenID uint   `json:"screen_id" binding:"required"`
}

// TheaterResponse represents a theater response with screens
type TheaterResponse struct {
	ID        uint             `json:"id"`
	Name      string           `json:"name"`
	Address   string           `json:"address"`
	Screens   []ScreenResponse `json:"screens,omitempty"`
	CreatedAt time.Time        `json:"created_at"`
}

// ScreenResponse represents a screen response with seats
type ScreenResponse struct {
	ID        uint          `json:"id"`
	Name      string        `json:"name"`
	TheaterID uint          `json:"theater_id"`
	Seats     []SeatSimple  `json:"seats,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
}

// SeatSimple represents a simplified seat response
type SeatSimple struct {
	ID     uint   `json:"id"`
	Row    string `json:"row"`
	Number int    `json:"number"`
}

// ToResponse converts a Theater to TheaterResponse
func (t *Theater) ToResponse(includeScreens bool) TheaterResponse {
	response := TheaterResponse{
		ID:        t.ID,
		Name:      t.Name,
		Address:   t.Address,
		CreatedAt: t.CreatedAt,
	}
	
	if includeScreens && len(t.Screens) > 0 {
		screens := make([]ScreenResponse, 0, len(t.Screens))
		for _, s := range t.Screens {
			screens = append(screens, s.ToResponse(false))
		}
		response.Screens = screens
	}
	
	return response
}

// ToResponse converts a Screen to ScreenResponse
func (s *Screen) ToResponse(includeSeats bool) ScreenResponse {
	response := ScreenResponse{
		ID:        s.ID,
		Name:      s.Name,
		TheaterID: s.TheaterID,
		CreatedAt: s.CreatedAt,
	}
	
	if includeSeats && len(s.Seats) > 0 {
		seats := make([]SeatSimple, 0, len(s.Seats))
		for _, seat := range s.Seats {
			seats = append(seats, SeatSimple{
				ID:     seat.ID,
				Row:    seat.Row,
				Number: seat.Number,
			})
		}
		response.Seats = seats
	}
	
	return response
} 