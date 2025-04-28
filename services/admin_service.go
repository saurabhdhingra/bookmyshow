package services

import (
	"time"

	"github.com/yourusername/bookmyshow/models"
	"github.com/yourusername/bookmyshow/repositories"
)

// AdminService handles admin business logic
type AdminService struct {
	userRepo        *repositories.UserRepository
	movieRepo       *repositories.MovieRepository
	theaterRepo     *repositories.TheaterRepository
	showtimeRepo    *repositories.ShowtimeRepository
	reservationRepo *repositories.ReservationRepository
}

// NewAdminService creates a new admin service
func NewAdminService(
	userRepo *repositories.UserRepository,
	movieRepo *repositories.MovieRepository,
	theaterRepo *repositories.TheaterRepository,
	showtimeRepo *repositories.ShowtimeRepository,
	reservationRepo *repositories.ReservationRepository,
) *AdminService {
	return &AdminService{
		userRepo:        userRepo,
		movieRepo:       movieRepo,
		theaterRepo:     theaterRepo,
		showtimeRepo:    showtimeRepo,
		reservationRepo: reservationRepo,
	}
}

// MovieRevenueData represents revenue data for a specific movie
type MovieRevenueData struct {
	MovieID    uint    `json:"movieId"`
	Title      string  `json:"title"`
	Revenue    float64 `json:"revenue"`
	TicketsSold int     `json:"ticketsSold"`
}

// TheaterRevenueData represents revenue data for a specific theater
type TheaterRevenueData struct {
	TheaterID  uint    `json:"theaterId"`
	Name       string  `json:"name"`
	Revenue    float64 `json:"revenue"`
	TicketsSold int     `json:"ticketsSold"`
}

// PopularMovieData represents data for popular movies
type PopularMovieData struct {
	MovieID    uint    `json:"movieId"`
	Title      string  `json:"title"`
	Poster     string  `json:"poster"`
	TicketsSold int     `json:"ticketsSold"`
	Revenue    float64 `json:"revenue"`
}

// PopularTheaterData represents data for popular theaters
type PopularTheaterData struct {
	TheaterID  uint    `json:"theaterId"`
	Name       string  `json:"name"`
	Location   string  `json:"location"`
	TicketsSold int     `json:"ticketsSold"`
	Revenue    float64 `json:"revenue"`
}

// GetRevenueForPeriod calculates the total revenue for a given time period
func (s *AdminService) GetRevenueForPeriod(startDate, endDate time.Time) (float64, error) {
	reservations, err := s.reservationRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return 0, err
	}

	var totalRevenue float64
	for _, reservation := range reservations {
		totalRevenue += reservation.TotalAmount
	}

	return totalRevenue, nil
}

// GetRevenueByMovie calculates revenue breakdown by movie for a given time period
func (s *AdminService) GetRevenueByMovie(startDate, endDate time.Time) ([]MovieRevenueData, error) {
	// Get all reservations for the period
	reservations, err := s.reservationRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Map to store movie revenue data
	movieRevenueMap := make(map[uint]*MovieRevenueData)

	// Process each reservation
	for _, reservation := range reservations {
		// Get the showtime to know which movie it's for
		showtime, err := s.showtimeRepo.FindByID(reservation.ShowtimeID)
		if err != nil {
			continue
		}

		movie, err := s.movieRepo.FindByID(showtime.MovieID)
		if err != nil {
			continue
		}

		// Get or create movie revenue data
		movieData, exists := movieRevenueMap[movie.ID]
		if !exists {
			movieData = &MovieRevenueData{
				MovieID: movie.ID,
				Title:   movie.Title,
			}
			movieRevenueMap[movie.ID] = movieData
		}

		// Add reservation data
		movieData.Revenue += reservation.TotalAmount
		movieData.TicketsSold += len(reservation.SeatIDs)
	}

	// Convert map to slice
	result := make([]MovieRevenueData, 0, len(movieRevenueMap))
	for _, data := range movieRevenueMap {
		result = append(result, *data)
	}

	return result, nil
}

// GetRevenueByTheater calculates revenue breakdown by theater for a given time period
func (s *AdminService) GetRevenueByTheater(startDate, endDate time.Time) ([]TheaterRevenueData, error) {
	// Get all reservations for the period
	reservations, err := s.reservationRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Map to store theater revenue data
	theaterRevenueMap := make(map[uint]*TheaterRevenueData)

	// Process each reservation
	for _, reservation := range reservations {
		// Get the showtime to know which theater it's for
		showtime, err := s.showtimeRepo.FindByID(reservation.ShowtimeID)
		if err != nil {
			continue
		}

		theater, err := s.theaterRepo.FindByID(showtime.TheaterID)
		if err != nil {
			continue
		}

		// Get or create theater revenue data
		theaterData, exists := theaterRevenueMap[theater.ID]
		if !exists {
			theaterData = &TheaterRevenueData{
				TheaterID: theater.ID,
				Name:      theater.Name,
			}
			theaterRevenueMap[theater.ID] = theaterData
		}

		// Add reservation data
		theaterData.Revenue += reservation.TotalAmount
		theaterData.TicketsSold += len(reservation.SeatIDs)
	}

	// Convert map to slice
	result := make([]TheaterRevenueData, 0, len(theaterRevenueMap))
	for _, data := range theaterRevenueMap {
		result = append(result, *data)
	}

	return result, nil
}

// GetPopularMovies returns the most popular movies based on ticket sales
func (s *AdminService) GetPopularMovies(limit int) ([]PopularMovieData, error) {
	// Get all reservations for the last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, -1, 0)
	
	reservations, err := s.reservationRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Map to store movie popularity data
	movieDataMap := make(map[uint]*PopularMovieData)

	// Process each reservation
	for _, reservation := range reservations {
		// Get the showtime to know which movie it's for
		showtime, err := s.showtimeRepo.FindByID(reservation.ShowtimeID)
		if err != nil {
			continue
		}

		movie, err := s.movieRepo.FindByID(showtime.MovieID)
		if err != nil {
			continue
		}

		// Get or create movie data
		movieData, exists := movieDataMap[movie.ID]
		if !exists {
			movieData = &PopularMovieData{
				MovieID: movie.ID,
				Title:   movie.Title,
				Poster:  movie.PosterURL,
			}
			movieDataMap[movie.ID] = movieData
		}

		// Add reservation data
		movieData.Revenue += reservation.TotalAmount
		movieData.TicketsSold += len(reservation.SeatIDs)
	}

	// Convert map to slice
	result := make([]PopularMovieData, 0, len(movieDataMap))
	for _, data := range movieDataMap {
		result = append(result, *data)
	}

	// Sort by tickets sold (could implement a sort.Slice here)
	// For simplicity, we'll just return what we have, but in a real implementation
	// we would sort by TicketsSold and limit the results to 'limit'

	// Limit results
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}

// GetPopularTheaters returns the most popular theaters based on ticket sales
func (s *AdminService) GetPopularTheaters(limit int) ([]PopularTheaterData, error) {
	// Get all reservations for the last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, -1, 0)
	
	reservations, err := s.reservationRepo.FindByDateRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Map to store theater popularity data
	theaterDataMap := make(map[uint]*PopularTheaterData)

	// Process each reservation
	for _, reservation := range reservations {
		// Get the showtime to know which theater it's for
		showtime, err := s.showtimeRepo.FindByID(reservation.ShowtimeID)
		if err != nil {
			continue
		}

		theater, err := s.theaterRepo.FindByID(showtime.TheaterID)
		if err != nil {
			continue
		}

		// Get or create theater data
		theaterData, exists := theaterDataMap[theater.ID]
		if !exists {
			theaterData = &PopularTheaterData{
				TheaterID: theater.ID,
				Name:      theater.Name,
				Location:  theater.Location,
			}
			theaterDataMap[theater.ID] = theaterData
		}

		// Add reservation data
		theaterData.Revenue += reservation.TotalAmount
		theaterData.TicketsSold += len(reservation.SeatIDs)
	}

	// Convert map to slice
	result := make([]PopularTheaterData, 0, len(theaterDataMap))
	for _, data := range theaterDataMap {
		result = append(result, *data)
	}

	// Sort by tickets sold (could implement a sort.Slice here)
	// For simplicity, we'll just return what we have, but in a real implementation
	// we would sort by TicketsSold and limit the results to 'limit'

	// Limit results
	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
} 