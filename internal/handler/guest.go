package handler

import (
	"errors"
	"net/http"

	"hotel-api/internal/model"
	"hotel-api/internal/service"

	"github.com/gin-gonic/gin"
)

type GuestHandler struct {
	svc *service.GuestService
}

func NewGuestHandler(svc *service.GuestService) *GuestHandler {
	return &GuestHandler{svc: svc}
}

// CreateGuest godoc
// @Summary Create a new guest
// @Description Register a new guest profile
// @Tags guests
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param guest body model.CreateGuestRequest true "Guest details"
// @Success 201 {object} model.GuestResponse
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/guests [post]
func (h *GuestHandler) CreateGuest(c *gin.Context) {
	var req model.CreateGuestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	guest, err := h.svc.CreateGuest(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, guest.ToResponse())
}

// GetGuest godoc
// @Summary Get guest by ID
// @Description Get guest profile information
// @Tags guests
// @Security ApiKeyAuth
// @Param id path string true "Guest ID"
// @Produce json
// @Success 200 {object} model.GuestResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/guests/{id} [get]
func (h *GuestHandler) GetGuest(c *gin.Context) {
	id := c.Param("id")

	guest, err := h.svc.GetGuest(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "guest not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, guest.ToResponse())
}

// GetGuestBookings godoc
// @Summary Get guest booking history
// @Description Get all bookings for a specific guest
// @Tags guests
// @Security ApiKeyAuth
// @Param id path string true "Guest ID"
// @Produce json
// @Success 200 {array} model.BookingResponse
// @Failure 404 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /v1/guests/{id}/bookings [get]
func (h *GuestHandler) GetGuestBookings(c *gin.Context) {
	guestID := c.Param("id")

	bookings, err := h.svc.GetGuestBookings(c.Request.Context(), guestID)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "guest not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]model.BookingResponse, len(bookings))
	for i, b := range bookings {
		responses[i] = b.ToResponse()
	}
	c.JSON(http.StatusOK, responses)
}
