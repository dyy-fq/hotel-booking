package handler

import (
	"errors"
	"net/http"

	"hotel-api/internal/model"
	"hotel-api/internal/service"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	svc *service.BookingService
}

func NewBookingHandler(svc *service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

// CreateBooking godoc
// @Summary Create a new booking
// @Description Create a hotel room booking
// @Tags bookings
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param booking body model.CreateBookingRequest true "Booking details"
// @Success 201 {object} model.BookingResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /v1/bookings [post]
func (h *BookingHandler) CreateBooking(c *gin.Context) {
	var req model.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	booking, err := h.svc.CreateBooking(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, booking.ToResponse())
}

// GetBooking godoc
// @Summary Get booking by ID
// @Description Get detailed information about a specific booking
// @Tags bookings
// @Security ApiKeyAuth
// @Param id path string true "Booking ID"
// @Produce json
// @Success 200 {object} model.BookingResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/bookings/{id} [get]
func (h *BookingHandler) GetBooking(c *gin.Context) {
	id := c.Param("id")

	booking, err := h.svc.GetBooking(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking.ToResponse())
}

// GetBookingByConfirmation godoc
// @Summary Get booking by confirmation number
// @Description Look up a booking using its confirmation number
// @Tags bookings
// @Security ApiKeyAuth
// @Param no path string true "Confirmation number"
// @Produce json
// @Success 200 {object} model.BookingResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/bookings/confirm/{no} [get]
func (h *BookingHandler) GetBookingByConfirmation(c *gin.Context) {
	confirmNo := c.Param("no")

	booking, err := h.svc.GetBookingByConfirmation(c.Request.Context(), confirmNo)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking.ToResponse())
}

// CancelBooking godoc
// @Summary Cancel a booking
// @Description Cancel an existing booking and restore room availability
// @Tags bookings
// @Security ApiKeyAuth
// @Param id path string true "Booking ID"
// @Produce json
// @Success 200 {object} model.BookingResponse
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/bookings/{id} [delete]
func (h *BookingHandler) CancelBooking(c *gin.Context) {
	id := c.Param("id")

	booking, err := h.svc.CancelBooking(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "booking not found"})
			return
		}
		if errors.Is(err, service.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": "booking cannot be cancelled in its current status"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, booking.ToResponse())
}
