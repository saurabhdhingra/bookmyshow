package models

import (
	"time"

	"gorm.io/gorm"
)

// Showtime represents a scheduled movie showtime
type Showtime struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	MovieID   uint           `json:"movie_id" gorm:"not null"`
	ScreenID  uint           `json:"screen_id" gorm:"not null"`
	StartTime time.Time      `json:"start_time" gorm:"not null"`
	EndTime   time.Time      `json:"end_time" gorm:"not null"`
	Price     float64        `json:"price" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Movie        Movie         `json:"movie,omitempty" gorm:"foreignKey:MovieID"`
	Screen       Screen        `json:"screen,omitempty" gorm:"foreignKey:ScreenID"`
	Reservations []Reservation `json:"-" gorm:"foreignKey:ShowtimeID"`
}

// ShowtimeRequest represents showtime creation/update request
type ShowtimeRequest struct {
	MovieID   uint      `json:"movie_id" binding:"required"`
	ScreenID  uint      `json:"screen_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	EndTime   time.Time `json:"end_time" binding:"required"`
	Price     float64   `json:"price" binding:"required,min=0"`
}

// ShowtimeResponse represents a showtime response with related entities
type ShowtimeResponse struct {
	ID        uint          `json:"id"`
	MovieID   uint          `json:"movie_id"`
	ScreenID  uint          `json:"screen_id"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Price     float64       `json:"price"`
	Movie     MovieSimple   `json:"movie,omitempty"`
	Screen    ScreenSimple  `json:"screen,omitempty"`
	Theater   TheaterSimple `json:"theater,omitempty"`
	CreatedAt time.Time     `json:"created_at"`
}

// MovieSimple represents a simplified movie response
type MovieSimple struct {
	ID          uint          `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	PosterURL   string        `json:"poster_url"`
	Duration    int           `json:"duration"`
	Genres      []GenreSimple `json:"genres,omitempty"`
}

// ScreenSimple represents a simplified screen response
type ScreenSimple struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// TheaterSimple represents a simplified theater response
type TheaterSimple struct {
	ID      uint   `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

// ToResponse converts a Showtime to ShowtimeResponse
func (s *Showtime) ToResponse(includeRelations bool) ShowtimeResponse {
	response := ShowtimeResponse{
		ID:        s.ID,
		MovieID:   s.MovieID,
		ScreenID:  s.ScreenID,
		StartTime: s.StartTime,
		EndTime:   s.EndTime,
		Price:     s.Price,
		CreatedAt: s.CreatedAt,
	}
	
	if includeRelations {
		if s.Movie.ID != 0 {
			genres := make([]GenreSimple, 0, len(s.Movie.Genres))
			for _, g := range s.Movie.Genres {
				genres = append(genres, GenreSimple{
					ID:   g.ID,
					Name: g.Name,
				})
			}
			
			response.Movie = MovieSimple{
				ID:          s.Movie.ID,
				Title:       s.Movie.Title,
				Description: s.Movie.Description,
				PosterURL:   s.Movie.PosterURL,
				Duration:    s.Movie.Duration,
				Genres:      genres,
			}
		}
		
		if s.Screen.ID != 0 {
			response.Screen = ScreenSimple{
				ID:   s.Screen.ID,
				Name: s.Screen.Name,
			}
			
			if s.Screen.Theater.ID != 0 {
				response.Theater = TheaterSimple{
					ID:      s.Screen.Theater.ID,
					Name:    s.Screen.Theater.Name,
					Address: s.Screen.Theater.Address,
				}
			}
		}
	}
	
	return response
} 