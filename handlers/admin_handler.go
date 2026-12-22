package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/middleware"
	"github.com/yourusername/bookmyshow/models"
	"github.com/yourusername/bookmyshow/services"
)

// AdminHandler handles admin-specific requests
type AdminHandler struct {
	movieService       *services.MovieService
	theaterService     *services.TheaterService
	showtimeService    *services.ShowtimeService
	reservationService *services.ReservationService
	authService        *services.AuthService
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(
	movieService *services.MovieService,
	theaterService *services.TheaterService,
	showtimeService *services.ShowtimeService,
	reservationService *services.ReservationService,
	authService *services.AuthService,
) *AdminHandler {
	return &AdminHandler{
		movieService:       movieService,
		theaterService:     theaterService,
		showtimeService:    showtimeService,
		reservationService: reservationService,
		authService:        authService,
	}
}

// GetDashboardStats retrieves statistics for the admin dashboard
func (h *AdminHandler) GetDashboardStats(c *gin.Context) {
	// Ensure the user is an admin
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user details"})
		return
	}

	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. Admin privileges required"})
		return
	}

	// Get counts of various entities
	userCount, err := h.authService.GetUserCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user statistics"})
		return
	}

	movieCount, err := h.movieService.GetMovieCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movie statistics"})
		return
	}

	theaterCount, err := h.theaterService.GetTheaterCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch theater statistics"})
		return
	}

	reservationCount, err := h.reservationService.GetReservationCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reservation statistics"})
		return
	}

	// Calculate revenue for the current month
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	revenue, err := h.reservationService.GetRevenueForPeriod(startOfMonth, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate revenue"})
		return
	}

	// Return the dashboard stats
	c.JSON(http.StatusOK, gin.H{
		"userCount":        userCount,
		"movieCount":       movieCount,
		"theaterCount":     theaterCount,
		"reservationCount": reservationCount,
		"monthlyRevenue":   revenue,
	})
}

// GetRevenueReport retrieves a revenue report for a specific period
func (h *AdminHandler) GetRevenueReport(c *gin.Context) {
	// Ensure the user is an admin
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user details"})
		return
	}

	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. Admin privileges required"})
		return
	}

	// Parse the start and end dates from the query
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	var startDate, endDate time.Time

	if startDateStr != "" {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start date format. Use YYYY-MM-DD"})
			return
		}
	} else {
		// Default to 30 days ago
		startDate = time.Now().AddDate(0, 0, -30)
	}

	if endDateStr != "" {
		endDate, err = time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end date format. Use YYYY-MM-DD"})
			return
		}
	} else {
		// Default to today
		endDate = time.Now()
	}

	// Include the entire end date
	endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 0, endDate.Location())

	// Get the revenue for the period
	revenue, err := h.reservationService.GetRevenueForPeriod(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate revenue"})
		return
	}

	// Get the revenue breakdown by movie
	movieRevenue, err := h.reservationService.GetRevenueByMovie(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate movie revenue"})
		return
	}

	// Get the revenue breakdown by theater
	theaterRevenue, err := h.reservationService.GetRevenueByTheater(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate theater revenue"})
		return
	}

	// Return the revenue report
	c.JSON(http.StatusOK, gin.H{
		"startDate":      startDate.Format("2006-01-02"),
		"endDate":        endDate.Format("2006-01-02"),
		"totalRevenue":   revenue,
		"movieRevenue":   movieRevenue,
		"theaterRevenue": theaterRevenue,
	})
}

// GetPopularMovies retrieves the most popular movies based on reservations
func (h *AdminHandler) GetPopularMovies(c *gin.Context) {
	// Ensure the user is an admin
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user details"})
		return
	}

	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. Admin privileges required"})
		return
	}

	// Parse the limit from the query
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	// Get the popular movies
	popularMovies, err := h.reservationService.GetPopularMovies(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch popular movies"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"popularMovies": popularMovies,
	})
}

// GetPopularTheaters retrieves the most popular theaters based on reservations
func (h *AdminHandler) GetPopularTheaters(c *gin.Context) {
	// Ensure the user is an admin
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user details"})
		return
	}

	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. Admin privileges required"})
		return
	}

	// Parse the limit from the query
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	// Get the popular theaters
	popularTheaters, err := h.reservationService.GetPopularTheaters(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch popular theaters"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"popularTheaters": popularTheaters,
	})
}

// GetAllReservations retrieves all reservations (admin only)
func (h *AdminHandler) GetAllReservations(c *gin.Context) {
	// Ensure the user is an admin
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve user details"})
		return
	}

	if user.Role != models.RoleAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. Admin privileges required"})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	// Ensure page and pageSize are valid
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Get all reservations with pagination
	reservations, total, err := h.reservationService.GetAllReservations(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reservations"})
		return
	}

	// Convert to response format
	reservationResponses := make([]models.ReservationResponse, 0, len(reservations))
	for _, reservation := range reservations {
		reservationResponses = append(reservationResponses, reservation.ToResponse(false))
	}

	c.JSON(http.StatusOK, gin.H{
		"reservations": reservationResponses,
		"pagination": gin.H{
			"page":      page,
			"pageSize":  pageSize,
			"totalPage": (total + pageSize - 1) / pageSize,
			"total":     total,
		},
	})
}
