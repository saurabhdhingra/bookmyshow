package models

import (
	"time"

	"gorm.io/gorm"
)

// Movie represents a movie in the system
type Movie struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Title       string         `json:"title" gorm:"size:255;not null"`
	Description string         `json:"description" gorm:"type:text"`
	PosterURL   string         `json:"poster_url" gorm:"size:255"`
	Duration    int            `json:"duration" gorm:"not null"` // Duration in minutes
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Genres    []Genre     `json:"genres" gorm:"many2many:movie_genres;"`
	Showtimes []Showtime  `json:"showtimes,omitempty" gorm:"foreignKey:MovieID"`
}

// Genre represents a movie genre
type Genre struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:50;uniqueIndex;not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Relationships
	Movies []Movie `json:"-" gorm:"many2many:movie_genres;"`
}

// MovieRequest represents movie creation/update request
type MovieRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	PosterURL   string `json:"poster_url"`
	Duration    int    `json:"duration" binding:"required,min=1"`
	GenreIDs    []uint `json:"genre_ids" binding:"required"`
}

// MovieResponse represents a movie response with its genres
type MovieResponse struct {
	ID          uint          `json:"id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	PosterURL   string        `json:"poster_url"`
	Duration    int           `json:"duration"`
	Genres      []GenreSimple `json:"genres"`
	CreatedAt   time.Time     `json:"created_at"`
}

// GenreSimple represents a simplified genre response
type GenreSimple struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// ToResponse converts a Movie to MovieResponse
func (m *Movie) ToResponse() MovieResponse {
	genres := make([]GenreSimple, 0, len(m.Genres))
	for _, g := range m.Genres {
		genres = append(genres, GenreSimple{
			ID:   g.ID,
			Name: g.Name,
		})
	}
	
	return MovieResponse{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		PosterURL:   m.PosterURL,
		Duration:    m.Duration,
		Genres:      genres,
		CreatedAt:   m.CreatedAt,
	}
} 