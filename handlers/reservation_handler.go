package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/middleware"
	"github.com/yourusername/bookmyshow/models"
	"github.com/yourusername/bookmyshow/services"
)

// ReservationHandler handles reservation-related requests
type ReservationHandler struct {
	reservationService *services.ReservationService
}

// NewReservationHandler creates a new reservation handler
func NewReservationHandler(reservationService *services.ReservationService) *ReservationHandler {
	return &ReservationHandler{
		reservationService: reservationService,
	}
}

// CreateReservation creates a new reservation
func (h *ReservationHandler) CreateReservation(c *gin.Context) {
	// Get authenticated user ID
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req models.ReservationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reservation, err := h.reservationService.CreateReservation(userID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "reservation created successfully",
		"reservation": reservation.ToResponse(true),
	})
}

// CancelReservation cancels a reservation
func (h *ReservationHandler) CancelReservation(c *gin.Context) {
	// Get authenticated user ID
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Get reservation ID from path parameter
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation ID"})
		return
	}

	if err := h.reservationService.CancelReservation(userID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "reservation cancelled successfully",
	})
}

// GetReservation retrieves a reservation by ID
func (h *ReservationHandler) GetReservation(c *gin.Context) {
	// Get authenticated user ID
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Get reservation ID from path parameter
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reservation ID"})
		return
	}

	reservation, err := h.reservationService.GetReservation(userID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"reservation": reservation.ToResponse(true),
	})
}

// GetUserReservations retrieves all reservations for a user
func (h *ReservationHandler) GetUserReservations(c *gin.Context) {
	// Get authenticated user ID
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Check if we should only get upcoming reservations
	upcoming := c.Query("upcoming") == "true"

	reservations, err := h.reservationService.GetUserReservations(userID, upcoming)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	reservationResponses := make([]models.ReservationResponse, 0, len(reservations))
	for _, reservation := range reservations {
		reservationResponses = append(reservationResponses, reservation.ToResponse(true))
	}

	c.JSON(http.StatusOK, gin.H{
		"reservations": reservationResponses,
	})
}

// GetAvailableSeats retrieves available seats for a showtime
func (h *ReservationHandler) GetAvailableSeats(c *gin.Context) {
	// Get showtime ID from path parameter
	showtimeIDStr := c.Param("id")
	showtimeID, err := strconv.ParseUint(showtimeIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid showtime ID"})
		return
	}

	availableSeats, err := h.reservationService.GetAvailableSeats(uint(showtimeID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"seats": availableSeats,
	})
}
