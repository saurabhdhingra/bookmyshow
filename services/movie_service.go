package services

import (
	"errors"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// MovieService handles movie-related operations
type MovieService struct {
	db *gorm.DB
}

// NewMovieService creates a new movie service
func NewMovieService(db *gorm.DB) *MovieService {
	return &MovieService{
		db: db,
	}
}

// CreateMovie creates a new movie
func (s *MovieService) CreateMovie(req models.MovieRequest) (*models.Movie, error) {
	// Begin transaction
	tx := s.db.Begin()

	// Create movie
	movie := models.Movie{
		Title:       req.Title,
		Description: req.Description,
		PosterURL:   req.PosterURL,
		Duration:    req.Duration,
	}

	if err := tx.Create(&movie).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Check if all genres exist
	var count int64
	tx.Model(&models.Genre{}).Where("id IN ?", req.GenreIDs).Count(&count)
	if int(count) != len(req.GenreIDs) {
		tx.Rollback()
		return nil, errors.New("one or more genres not found")
	}

	// Add genres to movie
	for _, genreID := range req.GenreIDs {
		if err := tx.Exec("INSERT INTO movie_genres (movie_id, genre_id) VALUES (?, ?)", movie.ID, genreID).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load genres for the movie
	if err := s.db.Preload("Genres").First(&movie, movie.ID).Error; err != nil {
		return nil, err
	}

	return &movie, nil
}

// UpdateMovie updates an existing movie
func (s *MovieService) UpdateMovie(id uint, req models.MovieRequest) (*models.Movie, error) {
	// Begin transaction
	tx := s.db.Begin()

	// Check if movie exists
	var movie models.Movie
	if err := tx.First(&movie, id).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("movie not found")
		}
		return nil, err
	}

	// Update movie fields
	movie.Title = req.Title
	movie.Description = req.Description
	movie.PosterURL = req.PosterURL
	movie.Duration = req.Duration

	if err := tx.Save(&movie).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Check if all genres exist
	var count int64
	tx.Model(&models.Genre{}).Where("id IN ?", req.GenreIDs).Count(&count)
	if int(count) != len(req.GenreIDs) {
		tx.Rollback()
		return nil, errors.New("one or more genres not found")
	}

	// Remove existing genres
	if err := tx.Exec("DELETE FROM movie_genres WHERE movie_id = ?", movie.ID).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// Add new genres
	for _, genreID := range req.GenreIDs {
		if err := tx.Exec("INSERT INTO movie_genres (movie_id, genre_id) VALUES (?, ?)", movie.ID, genreID).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Load genres for the movie
	if err := s.db.Preload("Genres").First(&movie, movie.ID).Error; err != nil {
		return nil, err
	}

	return &movie, nil
}

// DeleteMovie soft-deletes a movie
func (s *MovieService) DeleteMovie(id uint) error {
	result := s.db.Delete(&models.Movie{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("movie not found")
	}

	return nil
}

// GetMovie retrieves a movie by ID
func (s *MovieService) GetMovie(id uint) (*models.Movie, error) {
	var movie models.Movie
	if err := s.db.Preload("Genres").First(&movie, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("movie not found")
		}
		return nil, err
	}

	return &movie, nil
}

// GetMovies retrieves all movies with optional filtering
func (s *MovieService) GetMovies(genreID *uint) ([]models.Movie, error) {
	var movies []models.Movie
	query := s.db.Preload("Genres")

	if genreID != nil && *genreID > 0 {
		query = query.Joins("JOIN movie_genres ON movies.id = movie_genres.movie_id").
			Where("movie_genres.genre_id = ?", *genreID).
			Group("movies.id")
	}

	if err := query.Find(&movies).Error; err != nil {
		return nil, err
	}

	return movies, nil
}

// CreateGenre creates a new genre
func (s *MovieService) CreateGenre(name string) (*models.Genre, error) {
	// Check if genre already exists
	var count int64
	s.db.Model(&models.Genre{}).Where("name = ?", name).Count(&count)
	if count > 0 {
		return nil, errors.New("genre already exists")
	}

	genre := models.Genre{
		Name: name,
	}

	if err := s.db.Create(&genre).Error; err != nil {
		return nil, err
	}

	return &genre, nil
}

// GetGenres retrieves all genres
func (s *MovieService) GetGenres() ([]models.Genre, error) {
	var genres []models.Genre
	if err := s.db.Find(&genres).Error; err != nil {
		return nil, err
	}

	return genres, nil
}

// GetMovieCount returns the total number of movies.
func (s *MovieService) GetMovieCount() (int64, error) {
	var count int64
	err := s.db.Model(&models.Movie{}).Count(&count).Error
	return count, err
}
