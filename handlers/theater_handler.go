package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/bookmyshow/models"
	"github.com/yourusername/bookmyshow/services"
)

// TheaterHandler handles theater-related requests
type TheaterHandler struct {
	theaterService *services.TheaterService
}

// NewTheaterHandler creates a new theater handler
func NewTheaterHandler(theaterService *services.TheaterService) *TheaterHandler {
	return &TheaterHandler{
		theaterService: theaterService,
	}
}

// CreateTheater creates a new theater
func (h *TheaterHandler) CreateTheater(c *gin.Context) {
	var req models.TheaterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	theater, err := h.theaterService.CreateTheater(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "theater created successfully",
		"theater": theater.ToResponse(false),
	})
}

// UpdateTheater updates an existing theater
func (h *TheaterHandler) UpdateTheater(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid theater ID"})
		return
	}

	var req models.TheaterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	theater, err := h.theaterService.UpdateTheater(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "theater updated successfully",
		"theater": theater.ToResponse(false),
	})
}

// DeleteTheater deletes a theater
func (h *TheaterHandler) DeleteTheater(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid theater ID"})
		return
	}

	if err := h.theaterService.DeleteTheater(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "theater deleted successfully",
	})
}

// GetTheater retrieves a theater by ID
func (h *TheaterHandler) GetTheater(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid theater ID"})
		return
	}

	includeScreens := c.Query("include_screens") == "true"

	theater, err := h.theaterService.GetTheater(uint(id), includeScreens)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"theater": theater.ToResponse(includeScreens),
	})
}

// GetTheaters retrieves all theaters
func (h *TheaterHandler) GetTheaters(c *gin.Context) {
	includeScreens := c.Query("include_screens") == "true"

	theaters, err := h.theaterService.GetTheaters(includeScreens)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	theaterResponses := make([]models.TheaterResponse, 0, len(theaters))
	for _, theater := range theaters {
		theaterResponses = append(theaterResponses, theater.ToResponse(includeScreens))
	}

	c.JSON(http.StatusOK, gin.H{
		"theaters": theaterResponses,
	})
}

// CreateScreen creates a new screen
func (h *TheaterHandler) CreateScreen(c *gin.Context) {
	var req models.ScreenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	screen, err := h.theaterService.CreateScreen(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "screen created successfully",
		"screen":  screen.ToResponse(false),
	})
}

// UpdateScreen updates an existing screen
func (h *TheaterHandler) UpdateScreen(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid screen ID"})
		return
	}

	var req models.ScreenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	screen, err := h.theaterService.UpdateScreen(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "screen updated successfully",
		"screen":  screen.ToResponse(false),
	})
}

// DeleteScreen deletes a screen
func (h *TheaterHandler) DeleteScreen(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid screen ID"})
		return
	}

	if err := h.theaterService.DeleteScreen(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "screen deleted successfully",
	})
}

// GetScreen retrieves a screen by ID
func (h *TheaterHandler) GetScreen(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid screen ID"})
		return
	}

	includeSeats := c.Query("include_seats") == "true"

	screen, err := h.theaterService.GetScreen(uint(id), includeSeats)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"screen": screen.ToResponse(includeSeats),
	})
}

// GetScreens retrieves all screens for a theater
func (h *TheaterHandler) GetScreens(c *gin.Context) {
	theaterIDStr := c.Param("id")
	theaterID, err := strconv.ParseUint(theaterIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid theater ID"})
		return
	}

	includeSeats := c.Query("include_seats") == "true"

	screens, err := h.theaterService.GetScreens(uint(theaterID), includeSeats)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	screenResponses := make([]models.ScreenResponse, 0, len(screens))
	for _, screen := range screens {
		screenResponses = append(screenResponses, screen.ToResponse(includeSeats))
	}

	c.JSON(http.StatusOK, gin.H{
		"screens": screenResponses,
	})
}

// CreateSeat creates a new seat
func (h *TheaterHandler) CreateSeat(c *gin.Context) {
	var req models.SeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	seat, err := h.theaterService.CreateSeat(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "seat created successfully",
		"seat": models.SeatSimple{
			ID:     seat.ID,
			Row:    seat.Row,
			Number: seat.Number,
		},
	})
}

// CreateSeats creates multiple seats in a screen
func (h *TheaterHandler) CreateSeats(c *gin.Context) {
	screenIDStr := c.Param("id")
	screenID, err := strconv.ParseUint(screenIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid screen ID"})
		return
	}

	var req struct {
		Rows        []string `json:"rows" binding:"required"`
		SeatsPerRow int      `json:"seats_per_row" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.theaterService.CreateSeats(uint(screenID), req.Rows, req.SeatsPerRow); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "seats created successfully",
	})
}

// DeleteSeat deletes a seat
func (h *TheaterHandler) DeleteSeat(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid seat ID"})
		return
	}

	if err := h.theaterService.DeleteSeat(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "seat deleted successfully",
	})
}

// GetSeats retrieves all seats for a screen
func (h *TheaterHandler) GetSeats(c *gin.Context) {
	screenIDStr := c.Param("id")
	screenID, err := strconv.ParseUint(screenIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid screen ID"})
		return
	}

	seats, err := h.theaterService.GetSeats(uint(screenID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert to response format
	seatResponses := make([]models.SeatSimple, 0, len(seats))
	for _, seat := range seats {
		seatResponses = append(seatResponses, models.SeatSimple{
			ID:     seat.ID,
			Row:    seat.Row,
			Number: seat.Number,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"seats": seatResponses,
	})
} 