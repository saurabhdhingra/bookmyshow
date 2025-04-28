package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/models"
	"github.com/yourusername/bookmyshow/services"
)

// ShowtimeHandler handles showtime-related requests
type ShowtimeHandler struct {
	showtimeService *services.ShowtimeService
}

// NewShowtimeHandler creates a new showtime handler
func NewShowtimeHandler(showtimeService *services.ShowtimeService) *ShowtimeHandler {
	return &ShowtimeHandler{
		showtimeService: showtimeService,
	}
}

// CreateShowtime creates a new showtime
func (h *ShowtimeHandler) CreateShowtime(c *gin.Context) {
	var req models.ShowtimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	showtime, err := h.showtimeService.CreateShowtime(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "showtime created successfully",
		"showtime": showtime.ToResponse(true),
	})
}

// UpdateShowtime updates an existing showtime
func (h *ShowtimeHandler) UpdateShowtime(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid showtime ID"})
		return
	}

	var req models.ShowtimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	showtime, err := h.showtimeService.UpdateShowtime(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "showtime updated successfully",
		"showtime": showtime.ToResponse(true),
	})
}

// DeleteShowtime deletes a showtime
func (h *ShowtimeHandler) DeleteShowtime(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid showtime ID"})
		return
	}

	if err := h.showtimeService.DeleteShowtime(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "showtime deleted successfully",
	})
}

// GetShowtime retrieves a showtime by ID
func (h *ShowtimeHandler) GetShowtime(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid showtime ID"})
		return
	}

	showtime, err := h.showtimeService.GetShowtime(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"showtime": showtime.ToResponse(true),
	})
}

// GetShowtimes retrieves showtimes with optional filtering
func (h *ShowtimeHandler) GetShowtimes(c *gin.Context) {
	// Parse date filter
	var date time.Time
	if dateStr := c.Query("date"); dateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
			return
		}
		date = parsedDate
	}

	// Parse movie ID filter
	var movieID *uint
	if movieIDStr := c.Query("movie_id"); movieIDStr != "" {
		id, err := strconv.ParseUint(movieIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid movie ID"})
			return
		}
		movieIDValue := uint(id)
		movieID = &movieIDValue
	}

	// Parse theater ID filter
	var theaterID *uint
	if theaterIDStr := c.Query("theater_id"); theaterIDStr != "" {
		id, err := strconv.ParseUint(theaterIDStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid theater ID"})
			return
		}
		theaterIDValue := uint(id)
		theaterID = &theaterIDValue
	}

	showtimes, err := h.showtimeService.GetShowtimes(date, movieID, theaterID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	showtimeResponses := make([]models.ShowtimeResponse, 0, len(showtimes))
	for _, showtime := range showtimes {
		showtimeResponses = append(showtimeResponses, showtime.ToResponse(true))
	}

	c.JSON(http.StatusOK, gin.H{
		"showtimes": showtimeResponses,
	})
} 